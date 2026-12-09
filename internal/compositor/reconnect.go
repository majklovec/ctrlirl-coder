package compositor

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/go-gst/go-gst/pkg/gst"

	"ctrlirl-coder/internal/gstutil"
)

var reconnectableFactories = map[string]bool{
	"v4l2src":  true,
	"alsasrc":  true,
	"pulsesrc": true,
}

// sourceRetryInterval is the base retry delay between recovery attempts.
const sourceRetryInterval = 250 * time.Millisecond

// softRedownWindow is how long a successful restart must stay clean before it
// counts as a fix. A source that re-fails within this window was not repaired
// (UVC rescan / driver / udev settle), so the next attempt backs off
// exponentially instead of re-hammering the dying device.
const softRedownWindow = 5 * time.Second

// softBackoffMax caps the exponential soft-failure backoff.
const softBackoffMax = 30 * time.Second

func (cp *CompositorPipeline) onSourceError(obj gst.Object) {
	el, ok := obj.(gst.Element)
	if !ok || cp.stopping.Load() {
		return
	}
	factory := el.GetFactory()
	if factory == nil || !reconnectableFactories[factory.GetName()] {
		return
	}
	select {
	case cp.sourceErrors <- el:
	default: // One pending error is enough: recovery restarts all branches.
	}
}

// recovState tracks restart attempts and rapid streaming failures.
type recovState struct {
	pending     gst.Element
	lastAttempt time.Time
	restarts    time.Time // last restart that reached PLAYING
	softFails   int       // consecutive restarts the source outlived < softRedownWindow
	backoff     time.Duration
}

// onRedown advances the soft-failure backoff after a restart that did not
// stick and returns the delay before the next attempt.
func (s *recovState) onRedown(log *slog.Logger, name string) time.Duration {
	if time.Since(s.restarts) >= softRedownWindow {
		// Ran clean for a full window: the earlier restart fixed it; this is
		// a fresh incident.
		s.softFails, s.backoff = 0, 0
		return sourceRetryInterval
	}
	s.softFails++
	s.backoff = softBackoff(s.softFails)
	log.Warn("source: pipeline restarted but the failure recurred; backing off",
		"element", name,
		"consecutive_failures", s.softFails,
		"next_retry_ms", max(sourceRetryInterval, s.backoff).Milliseconds())
	return max(sourceRetryInterval, s.backoff)
}

// Restart the whole graph: downstream elements can retain failed state and
// timestamps, and NULL closes device handles. Hard state-change failures retry
// at the base interval; successful transitions followed by streaming errors
// back off until a restart stays clean for softRedownWindow.
func (cp *CompositorPipeline) recoverSources(ctx context.Context, log *slog.Logger) {
	var rc recovState
	gate := &audioGate{log: log}
	timer := time.NewTimer(time.Hour)
	timer.Stop()
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case source := <-cp.sourceErrors:
			if rc.pending == nil {
				rc.pending = source
				wait := rc.onRedown(log, source.GetName())
				timer.Reset(max(0, time.Until(rc.lastAttempt.Add(wait))))
				if factory := source.GetFactory(); factory != nil &&
					gate.blocks(factory.GetName(), source.GetName()) {
					timer.Reset(gate.wait())
					continue
				}
				log.Warn("source: capture failed; restarting pipeline", "element", source.GetName())
			}
		case <-timer.C:
			if rc.pending == nil {
				continue
			}
			factory := rc.pending.GetFactory()
			if factory != nil && gate.blocks(factory.GetName(), rc.pending.GetName()) {
				timer.Reset(gate.wait())
				continue
			}
			rc.lastAttempt = time.Now()
			source := rc.pending
			restarted := false
			err := cp.doCtx(ctx, func() error {
				if ctx.Err() != nil || cp.stopping.Load() {
					return ErrStopped
				}
				current := cp.pipeline.As().GetByName(source.GetName())
				if current == nil || gstutil.Ptr(current) != gstutil.Ptr(source) {
					return nil // Its scene layer was removed while waiting.
				}
				if cp.suspended.Load() > 0 {
					return errors.New("source recovery deferred during scene mutation")
				}
				if err := cp.pipeline.SetState(gst.StateNull); err != nil {
					return err
				}
				if err := cp.pipeline.SetState(gst.StatePlaying); err != nil {
					return err
				}
				restarted = true
				return nil
			})
			if errors.Is(err, ErrStopped) || ctx.Err() != nil {
				return
			}
			if err != nil {
				log.Warn("source: pipeline restart failed; retrying",
					"element", source.GetName(), "retry_ms", sourceRetryInterval.Milliseconds(), "err", err)
				timer.Reset(sourceRetryInterval)
				continue
			}
			if restarted {
				log.Info("source: pipeline restart requested", "element", source.GetName())
				rc.restarts = time.Now()
			}
			rc.pending = nil
		}
	}
}

// softBackoff is the delay after the nth consecutive soft restart failure:
// 500 ms, 1 s, 2 s, … capped at softBackoffMax.
func softBackoff(n int) time.Duration {
	d := 2 * sourceRetryInterval
	for i := 1; i < n; i++ {
		d *= 2
		if d >= softBackoffMax {
			return softBackoffMax
		}
	}
	if d > softBackoffMax {
		d = softBackoffMax
	}
	return d
}
