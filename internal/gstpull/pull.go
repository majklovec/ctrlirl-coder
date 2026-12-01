// Package gstpull drains the pipeline's terminal `appsink` and hands the
// encoded bytes to a Go send callback. This is the Go port of the original
// ctrlirl_coder/belacoder appsink data path: a dedicated goroutine pulls with
// `gst_app_sink_pull_sample` and sends the bytes over SRT — replacing the C
// main-loop callback `new_buf_cb`. The terminal mpegtsmux emits one 188-byte
// TS packet per buffer (thousands per second), so the drain collects a whole
// batch of them per cgo call (see Run).
//
// Why the pull model: `gst_app_sink_pull_sample` is an application-thread API
// designed to be called from the app, so all of it runs on an ordinary Go
// goroutine — no cgo callback ever executes on GStreamer's streaming
// pthread. The terminal appsink synchronizes buffer timestamps to the
// pipeline clock so VOD sources (HLS EXT-X-ENDLIST, local files) are
// consumed at real time instead of draining at network speed and
// hitting EOS. The terminal appsink runs with drop=false, so the clock-paced
// drain backpressures the streaming thread and throttles the VOD source to
// real time (the source is VOD-pausable: the "live" GST_CONTEXT is scoped
// to the audio-tail branch head (liveadder), never the source branch — a
// live demux would deadlock on that backpressure at the segment boundary).
// Live sources follow the same pipeline clock without a byte-rate clamp.
//
// The puller is also the appsink *stats* surface consumed by the adaptive
// bitrate controller: pulled frame count, pulled-bytes throughput, last
// frame age, and frame-production liveness (stall detection, the original
// `frame_liveness` module) plus caps framerate and last buffer PTS.
package gstpull

import (
	"context"
	"runtime"
	"sync/atomic"
	"time"

	"ctrlirl-coder/internal/gstutil"

	"github.com/go-gst/go-gst/pkg/gst"
)

// startup is the monotonic base for the millisecond clock (the original's
// getms() seeds frame_liveness from "now" at init; anchoring to process start
// keeps the arithmetic overflow-free on a long-lived encoder).
var startup = time.Now()

// DefaultStallMS is the frame-production stall threshold: no pulled frame for
// this long means the pipeline is zombie-encoding (capture stall, encoder
// hang). Mirrors FRAME_LIVENESS_DEFAULT_STALL_MS of the original. 3 s
// comfortably exceeds one frame interval at any sane framerate yet reacts
// well inside a typical supervisor window.
const DefaultStallMS = 3000

// Send is the callback the data path calls for each drained batch: whole
// buffers, in order (a run of TS packets; a buffer larger than the batch
// size arrives alone). Return an error (e.g. srt.ErrNotConnected) to drop
// the batch and keep draining.
//
// b is reused for the next batch: the callee must consume it synchronously
// (the SRT send does — srt_sendmsg2 copies into the SRT send buffer inside
// the C call) and must never retain it after returning.
type Send func(b []byte) (int, error)

// Puller drives the pull→send data path on one terminal appsink element.
// The pipeline owns the element; the Puller holds a reference until Detach.
type Puller struct {
	el gst.Element

	// Frame-production liveness (the original frame_liveness state): the
	// last-frame baseline is seeded at Attach so the interval from startup
	// to the first frame is bounded by the same threshold as a mid-stream
	// stall.
	lastFrame atomic.Int64  // monotonic ms of the last pulled frame (0 = none)
	stallMS   atomic.Uint64 // liveness threshold in ms (0 → DefaultStallMS)

	frames     atomic.Uint64 // cumulative pulled buffers
	bytesTotal atomic.Uint64 // cumulative pulled bytes
	sent       atomic.Uint64 // cumulative successfully-sent bytes
	dropped    atomic.Uint64 // batches dropped: send failure

	// Throughput: the window state (winStartMS/winBytes) is plain state
	// owned by the Run goroutine; only the published rate is atomic.
	throughputKB atomic.Uint64 // kbit/s of pulled (encoded) bytes

	frNum   atomic.Int32 // caps framerate numerator (0 = unknown)
	frDen   atomic.Int32
	lastPTS atomic.Uint64 // last buffer PTS (ns, 0 if unset)

}

// framerateTriesMax bounds the caps-framerate probes: a mpegts terminal
// (the normal case) reports no framerate fraction, so the probe would
// repeat on every batch for the whole stream. Try a few batches (caps are
// negotiated early), then give up.
const framerateTriesMax = 10

// Attach prepares the puller on the terminal appsink element. Call before the
// pipeline is set to PLAYING. stallMS selects the liveness threshold (0 →
// DefaultStallMS).
func Attach(el gst.Element, stallMS uint64) *Puller {
	if stallMS == 0 {
		stallMS = DefaultStallMS
	}
	p := &Puller{el: el}
	p.stallMS.Store(stallMS)
	p.lastFrame.Store(int64(nowMS())) // ADR-0005: bound the time-to-first-frame too
	return p
}

// SetStallMS updates the frame-production liveness threshold at runtime
// (a SIGHUP / config.set change to general.frame_stall_ms). 0 → DefaultStallMS.
// Thread-safe; the stall check reads the value per call.
func (p *Puller) SetStallMS(ms uint64) {
	if ms == 0 {
		ms = DefaultStallMS
	}
	p.stallMS.Store(ms)
}

// srtBatchSize is the most payload one send carries: 25 full SRT live
// packets (1316 bytes = 7 TS packets each) ≈ 44 ms of a 6 Mbit/s stream. The
// send path (sinks/srt) splits a batch into 1316-byte packets inside a single
// cgo crossing, so a full batch costs one send call however many packets it
// holds, and a batch lost to a dead link only costs tens of ms of content.
const srtBatchSize = 25 * 1316

// A batch is shipped as soon as the appsink runs dry, not only when it is
// full: holding bytes back until 32 kB have accumulated delayed a 500 kbit/s
// stream by half a second (and stamped half a second of content with one SRT
// send time).
//
// drainLinger is how long the appsink must stay empty before the batch goes
// out. The muxer hands over each video frame as a quick burst of 188-byte
// buffers; the linger keeps the drain from outrunning that burst and
// shipping it as a stream of undersized SRT packets.
//
// drainMaxHold bounds how long the first buffer of a batch can wait when
// buffers keep trickling in faster than the linger.
const (
	drainLinger  = 2 * time.Millisecond
	drainMaxHold = 20 * time.Millisecond
)

// Run drains the appsink into send until the pipeline reaches EOS or NULL,
// or ctx is cancelled (idle pulls check cancellation at least every 100 ms).
//
// One cgo call per batch: the C drain waits up to 100 ms for the first buffer, then
// collects what follows (see drainLinger / drainMaxHold) into a reused Go
// buffer — no per-buffer crossing, no allocation. The appsink's sync=true
// paces timestamps to the pipeline clock, independent of encoded byte rate.
func (p *Puller) Run(ctx context.Context, send Send) {
	p.run(ctx, send, false)
}

// RunUntilCancelled keeps draining across EOS and pipeline state resets.
// The runtime uses this mode so capture recovery never loses its send loop.
func (p *Puller) RunUntilCancelled(ctx context.Context, send Send) {
	p.run(ctx, send, true)
}

func (p *Puller) run(ctx context.Context, send Send, restartable bool) {
	el := p.el
	if el == nil {
		return
	}
	// The loop works on the element's raw pointer: keep the Go reference
	// (and with it the element) alive until the loop is done, whatever
	// Detach does meanwhile.
	defer runtime.KeepAlive(el)
	d := newDrainer(gstutil.Ptr(el))
	defer d.close()

	var (
		buf      = make([]byte, srtBatchSize)
		winStart = int64(nowMS())
		winBytes uint64
		frTries  int
	)
	for ctx.Err() == nil {
		b := d.drain(buf, drainLinger, drainMaxHold)
		if b.eos {
			if !restartable {
				return
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(10 * time.Millisecond):
				continue
			}
		}
		if b.bytes == 0 && b.need == 0 {
			continue // A timed pull found no frame; do not refresh liveness.
		}
		if b.need > 0 {
			// One buffer larger than the batch (a raw-video terminal):
			// make room for it; it is still parked in the drainer.
			buf = make([]byte, b.need)
			continue
		}

		now := int64(nowMS())
		size := uint64(b.bytes)

		// Liveness + stats: a few relaxed atomic stores per batch.
		p.frames.Add(uint64(b.buffers))
		p.bytesTotal.Add(size)
		p.lastFrame.Store(now)
		if b.hasPTS {
			p.lastPTS.Store(b.pts)
		}
		winBytes += size
		if now-winStart >= 500 {
			p.throughputKB.Store(winBytes * 8 / uint64(now-winStart)) // rolling ~500 ms window
			winBytes = 0
			winStart = now
		}
		if p.frNum.Load() == 0 && frTries < framerateTriesMax {
			frTries++
			num, den := framerate(el)
			p.frNum.Store(int32(num))
			p.frDen.Store(int32(den))
		}

		if _, err := send(buf[:b.bytes]); err != nil {
			p.dropped.Add(1)
		} else {
			p.sent.Add(size)
		}
	}
}

// Stalled reports whether frame production has stopped for >= the threshold
// (the original frame_liveness_advancing_at, inverted). A puller that has
// never produced a frame is stalled after the grace window — the startup
// baseline (Attach) is what bounds that.
func (p *Puller) Stalled() bool {
	last := p.lastFrame.Load()
	if last == 0 {
		return false
	}
	now := int64(nowMS())
	return now-last >= int64(p.stallMS.Load())
}

// Frames is the cumulative number of buffers pulled from the appsink.
func (p *Puller) Frames() uint64 { return p.frames.Load() }

// BytesPulled is the cumulative number of pulled bytes.
func (p *Puller) BytesPulled() uint64 { return p.bytesTotal.Load() }

// BytesSent is the cumulative number of bytes handed to a successful send.
func (p *Puller) BytesSent() uint64 { return p.sent.Load() }

// Dropped is the number of batches dropped on a send failure (link down /
// send budget exhausted).
func (p *Puller) Dropped() uint64 { return p.dropped.Load() }

// ThroughputKbps is the recent pulled (encoded output) rate in kbit/s.
func (p *Puller) ThroughputKbps() uint64 { return p.throughputKB.Load() }

// Framerate returns the appsink caps framerate as frames/sec. Returns 0 when
// the caps carry no framerate fraction (e.g. a multiplexed video/mpegts
// terminal — the original read the framerate pre-mux; a raw h264 terminal
// reports it).
func (p *Puller) Framerate() float64 {
	num := int(p.frNum.Load())
	den := int(p.frDen.Load())
	if num == 0 || den == 0 {
		return 0
	}
	return float64(num) / float64(den)
}

// LastPTS is the presentation timestamp (ns) of the last pulled buffer that
// carried one; 0 if none did or the timestamp is zero.
func (p *Puller) LastPTS() uint64 { return p.lastPTS.Load() }

// LastFrameAge is the time since the last pulled frame (0 if none yet). The
// startup baseline makes a never-producing pipeline report the full grace
// window as its age.
func (p *Puller) LastFrameAge() time.Duration {
	last := p.lastFrame.Load()
	if last == 0 {
		return 0
	}
	return time.Duration(int64(nowMS())-last) * time.Millisecond
}

// Detach drops the Puller's reference to the appsink. Call it after the
// pipeline has been stopped (the ordered teardown in run_gst.go); a Run that
// is still finishing keeps its own reference.
func (p *Puller) Detach() { p.el = nil }

// nowMS is the monotonic millisecond clock (the original's getms()).
func nowMS() uint64 {
	return uint64(time.Since(startup) / time.Millisecond)
}
