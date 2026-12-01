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

// Restart the existing graph, not just its source: downstream queues, encoders
// and muxers can retain EOS/failed state and timestamps after a capture error.
// NULL also closes the old device handles; READY alone does not reopen V4L2.
//
// Backoff: a *hard* restart failure (the NULL→PLAYING transition itself
// errors, e.g. the device cannot be opened) retries at the base interval —
// a missing device must re-open the instant it reappears (unplug/plug
// recovery). A *soft* failure — the transition succeeds but the same source
// re-fails within softRedownWindow — means the device was not repaired
// (typical UVC: the driver/udev needs a second to rescan after a data stream
// error, and every open in the meantime re-fails). Soft failures back off
// exponentially (250 ms, 500 ms, … 30 s) so the device gets time to settle
// instead of being hammered in a ~1 s livelock; the counter resets once a
// restart stays clean for the full window.
func (cp *CompositorPipeline) recoverSources(ctx context.Context, log *slog.Logger) {
	timer := time.NewTimer(time.Hour)
	timer.Stop()
	defer timer.Stop()
	var (
		pending     gst.Element
		lastAttempt time.Time
		restarts    time.Time // last restart that reached PLAYING
		softFails   int       // consecutive restarts the source outlived < softRedownWindow
		backoff     time.Duration
	)
	for {
		select {
		case <-ctx.Done():
			return
		case source := <-cp.sourceErrors:
			if pending == nil {
				pending = source
				wait := sourceRetryInterval
				if softFails > 0 {
					// The previous restart did not stick: this new error is
					// its re-down. Bump the backoff for the next attempt.
					if time.Since(restarts) < softRedownWindow {
						softFails++
						backoff = softBackoff(softFails)
						log.Warn("source: pipeline restarted but the failure recurred; backing off",
							"element", source.GetName(),
							"consecutive_failures", softFails,
							"next_retry_ms", max(sourceRetryInterval, backoff).Milliseconds())
					} else {
						// Ran clean for a full window: the earlier restart
						// fixed it; this is a fresh incident.
						softFails = 0
						backoff = 0
					}
					wait = max(sourceRetryInterval, backoff)
				}
				timer.Reset(max(0, time.Until(lastAttempt.Add(wait))))
				log.Warn("source: capture failed; restarting pipeline", "element", source.GetName())
			}
		case <-timer.C:
			if pending == nil {
				continue
			}
			lastAttempt = time.Now()
			source := pending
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
				restarts = time.Now()
			}
			pending = nil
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
