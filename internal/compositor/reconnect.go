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

const sourceRetryInterval = 250 * time.Millisecond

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
func (cp *CompositorPipeline) recoverSources(ctx context.Context, log *slog.Logger) {
	timer := time.NewTimer(time.Hour)
	timer.Stop()
	defer timer.Stop()
	var pending gst.Element
	var lastAttempt time.Time
	for {
		select {
		case <-ctx.Done():
			return
		case source := <-cp.sourceErrors:
			if pending == nil {
				pending = source
				timer.Reset(max(0, time.Until(lastAttempt.Add(sourceRetryInterval))))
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
			}
			pending = nil
		}
	}
}
