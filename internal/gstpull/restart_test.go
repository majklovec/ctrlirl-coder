package gstpull

import (
	"context"
	"testing"
	"time"

	"github.com/go-gst/go-glib/pkg/gobject/v2"
	"github.com/go-gst/go-gst/pkg/gst"

	"ctrlirl-coder/internal/gstutil"
)

func TestContinuousPullSurvivesReset(t *testing.T) {
	pipeline, err := gstutil.FromLaunch("videotestsrc is-live=true num-buffers=3 ! " +
		"video/x-raw,width=64,height=64 ! appsink name=appsink")
	if err != nil {
		t.Fatal(err)
	}
	p := Attach(pipeline.As().GetByName("appsink"), 0)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		p.RunUntilCancelled(ctx, func(b []byte) (int, error) { return len(b), nil })
	}()
	defer func() {
		cancel()
		_ = pipeline.SetState(gst.StateNull)
		<-done
		p.Detach()
		gobject.UnsafeObjectUnref(pipeline.As())
	}()
	for cycle := uint64(1); cycle <= 3; cycle++ {
		if err := pipeline.SetState(gst.StatePlaying); err != nil {
			t.Fatal(err)
		}
		deadline := time.Now().Add(time.Second)
		for p.Frames() < cycle*3 && time.Now().Before(deadline) {
			time.Sleep(5 * time.Millisecond)
		}
		if p.Frames() != cycle*3 {
			t.Fatalf("cycle %d: frames=%d, want %d", cycle, p.Frames(), cycle*3)
		}
		if err := pipeline.SetState(gst.StateNull); err != nil {
			t.Fatal(err)
		}
	}
}

func TestContinuousPullCancellationWhileIdle(t *testing.T) {
	pipeline, err := gstutil.FromLaunch("appsrc is-live=true format=time ! appsink name=appsink")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = pipeline.SetState(gst.StateNull)
		gobject.UnsafeObjectUnref(pipeline.As())
	}()
	p := Attach(pipeline.As().GetByName("appsink"), 100)
	defer p.Detach()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{})
	go func() {
		defer close(done)
		p.RunUntilCancelled(ctx, func(b []byte) (int, error) {
			return len(b), nil
		})
	}()
	if err := pipeline.SetState(gst.StatePlaying); err != nil {
		t.Fatal(err)
	}
	time.Sleep(220 * time.Millisecond)
	if !p.Stalled() || p.Frames() != 0 {
		t.Error("idle pull refreshed liveness without receiving a frame")
	}
	cancel()
	select {
	case <-done:
	case <-time.After(300 * time.Millisecond):
		t.Fatal("cancellation stuck waiting for idle appsink")
	}
}
