package compositor

import (
	"testing"
	"time"

	"ctrlirl-coder/internal/gstutil"
)

// reconnectPipeline is the smallest possible source → sink pipeline: a
// v4l2src with a (nonexistent, in CI) capture device feeds a fakesink. The
// device is never opened — the pipeline stays in the NULL state — so the
// rebuild logic can be exercised without any hardware.
const reconnectPipeline = "v4l2src name=vsrc0 device=/dev/video99 ! fakesink"

// TestSourceRebuildNow swaps a dead source in place: fresh element, same
// name, inherited `device` property, relinked to the same peer.
func TestSourceRebuildNow(t *testing.T) {
	cp, err := New(reconnectPipeline)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(func() { _ = cp.Stop() })

	oldEl := cp.pipeline.As().GetByName("vsrc0")
	if oldEl == nil {
		t.Fatal("vsrc0 not in the pipeline")
	}
	oldPtr := gstutil.Ptr(oldEl)

	if err := cp.rebuildSourceNow(oldEl, "v4l2src"); err != nil {
		t.Fatalf("rebuildSourceNow: %v", err)
	}

	bin := cp.pipeline.As()
	newEl := bin.GetByName("vsrc0")
	if newEl == nil {
		t.Fatal("replacement vsrc0 not in the pipeline")
	}
	if gstutil.Ptr(newEl) == oldPtr {
		t.Fatal("rebuild did not replace the element")
	}
	if dev, _ := newEl.ObjectProperty("device").(string); dev != "/dev/video99" {
		t.Fatalf("device property not inherited, got %q", dev)
	}
	pad := newEl.GetStaticPad("src")
	if pad == nil || pad.GetPeer() == nil {
		t.Fatal("replacement src pad is not linked to the old peer")
	}
}

// TestSourceRebuildNowNoop is the duplicate-error guard: a second rebuild
// for the already-replaced element must be a no-op, not a double swap.
func TestSourceRebuildNowNoop(t *testing.T) {
	cp, err := New(reconnectPipeline)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(func() { _ = cp.Stop() })

	oldEl := cp.pipeline.As().GetByName("vsrc0")
	if err := cp.rebuildSourceNow(oldEl, "v4l2src"); err != nil {
		t.Fatalf("first rebuild: %v", err)
	}
	first := cp.pipeline.As().GetByName("vsrc0")
	if err := cp.rebuildSourceNow(oldEl, "v4l2src"); err != nil {
		t.Fatalf("stale rebuild: %v", err)
	}
	if got := cp.pipeline.As().GetByName("vsrc0"); gstutil.Ptr(got) != gstutil.Ptr(first) {
		t.Fatal("stale rebuild replaced the healthy element")
	}
}

// TestOnSourceError schedules the rebuild through the backoff path (the
// bus-drain entry point) and lets the 1 s timer do the swap.
func TestOnSourceError(t *testing.T) {
	cp, err := New(reconnectPipeline)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(func() { _ = cp.Stop() })

	oldEl := cp.pipeline.As().GetByName("vsrc0")
	oldPtr := gstutil.Ptr(oldEl)
	cp.onSourceError(oldEl)

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if el := cp.pipeline.As().GetByName("vsrc0"); gstutil.Ptr(el) != oldPtr {
			return // rebuilt
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("rebuild did not happen within 5 s")
}
