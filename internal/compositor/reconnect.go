// Source reconnection: live device sources (v4l2src, alsasrc, ...) die when
// the device is unplugged — a single bus ERROR, then the source never
// produces a buffer again and the pipeline wedges (appsink stall). When the
// device comes back there is no GStreamer-side recovery; the element must be
// rebuilt. This file detects the bus error on a source it can rebuild and
// hot-swaps a fresh element of the same factory in place (same name, same
// properties, relinked to the same peer) on the command goroutine, with an
// exponential backoff while the device stays absent.
//
// Only a fixed set of element factories participates — the ones whose
// failure mode is "device disappeared" and whose replacement is a plain
// gst_element_factory_make + property copy (see reconnectableFactories).
// Everything else (decodebin, VOD sources, the appsink) keeps the log-only
// behavior of the bus drain.
package compositor

import (
	"errors"
	"log/slog"
	"time"

	"github.com/go-gst/go-glib/pkg/gobject/v2"
	"github.com/go-gst/go-gst/pkg/gst"

	"ctrlirl-coder/internal/gstutil"
)

// errRebuildFailed reports that the replacement element could not be
// created, added, or linked.
var errRebuildFailed = errors.New("compositor: source rebuild failed")

// reconnectableFactories are the source element factories that get rebuilt
// in place after a bus ERROR. All of them are plain GstBaseSrc/GstPushSrc
// device sources with a static "src" pad and a single string "device"
// property (v4l2audiosrc included: it takes a V4L2 loopback device and a
// capture device, both under "device").
var reconnectableFactories = map[string]bool{
	"v4l2src":      true,
	"v4l2audiosrc": true,
	"alsasrc":      true,
	"pulsesrc":     true,
}

// Backoff schedule for a source whose rebuild keeps failing (device still
// absent): 1 s → 2 s → ... capped at 30 s. The first rebuild after a fresh
// disconnect always waits minDelay (a rebuild with the device gone fails
// within milliseconds, so the loop must not spin at full speed).
const (
	srcReconnectMinDelay = time.Second
	srcReconnectMaxDelay = 30 * time.Second
)

// sourceRetry is one element's reconnect state. Touched by the bus-drain
// goroutine (scheduling) and the timer goroutines (running a swap on the
// command line) — guarded by srcRetryMu.
type sourceRetry struct {
	delay time.Duration
	next  time.Time // earliest time the next rebuild may run
}

// onSourceError is called by the bus drain for every bus message from a
// reconnectable source. It is a scheduling decision only (no GStreamer
// state): debounce the burst of errors a dying source emits, then run the
// rebuild on the command goroutine after the backoff.
func (cp *CompositorPipeline) onSourceError(obj gst.Object) {
	if obj == nil || cp.stopping.Load() {
		return
	}
	el := gst.UnsafeElementFromGlibNone(gst.UnsafeObjectToGlibNone(obj))
	if el == nil {
		return
	}
	factory := ""
	if f := el.GetFactory(); f != nil {
		factory = f.GetName()
	}
	if !reconnectableFactories[factory] {
		return
	}
	name := el.GetName()
	now := time.Now()
	cp.srcRetryMu.Lock()
	st := cp.srcRetry[name]
	if st == nil {
		st = &sourceRetry{delay: srcReconnectMinDelay}
		cp.srcRetry[name] = st
	} else if now.After(st.next.Add(srcReconnectMaxDelay)) {
		// A long quiet stretch: the device was back and working. The next
		// episode starts at the base delay, not the stuck cap.
		st.delay = srcReconnectMinDelay
	}
	if !now.After(st.next) {
		cp.srcRetryMu.Unlock()
		return // an earlier error already scheduled the rebuild
	}
	wait := st.delay
	st.next = now.Add(wait)
	st.delay = min(wait*2, srcReconnectMaxDelay)
	cp.srcRetryMu.Unlock()
	slog.Warn("source: scheduling rebuild (device loss or source error)",
		"element", name, "factory", factory, "in", wait.String())
	time.AfterFunc(wait, func() { cp.rebuildSource(el, factory) })
}

// rebuildSource runs the in-place swap of one dead source element. The GStreamer
// work goes through the command goroutine like every other pipeline mutation.
func (cp *CompositorPipeline) rebuildSource(oldEl gst.Element, factory string) {
	if cp.stopping.Load() {
		return
	}
	err := cp.do(func() error { return cp.rebuildSourceNow(oldEl, factory) })
	if err != nil {
		slog.Error("source: rebuild failed", "element", oldEl.GetName(), "factory", factory, "err", err)
	} else {
		slog.Info("source: rebuilt", "element", oldEl.GetName(), "factory", factory)
	}
}

// rebuildSourceNow performs the swap. Must run on the command goroutine.
// On any failure the pipeline is left in a defined state: either unchanged
// (the old element survives) or degraded (the old element is gone and the
// chain is broken, which only happens if GStreamer itself fails a basic
// call). The next backoff tick (a fresh bus error from the replacement,
// when the device is back) re-enters this path.
func (cp *CompositorPipeline) rebuildSourceNow(oldEl gst.Element, factory string) error {
	bin := cp.pipeline.As()
	name := oldEl.GetName()
	// The element may have been replaced already (a duplicate bus error for
	// the same dying source) or torn down with its layer. The pointer
	// compare against what the bin actually holds is the guard.
	if cur := bin.GetByName(name); cur == nil || gstutil.Ptr(cur) != gstutil.Ptr(oldEl) {
		return nil
	}
	srcPad := oldEl.GetStaticPad("src")
	if srcPad == nil {
		return nil // not a static-src source; nothing safe to rebuild
	}
	peer := srcPad.GetPeer()
	if peer == nil {
		return nil // already unlinked (layer teardown in flight)
	}
	// Build the replacement first, inheriting the old element's properties.
	// Creating it under the real name while the old one is still in the bin
	// is legal — the name is only checked against the container at Add time.
	f := gst.ElementFactoryFind(factory)
	if f == nil {
		return nil
	}
	newEl := f.Create(name)
	if newEl == nil {
		return errRebuildFailed
	}
	// The varargs string setter is fine for this build (only int/enum
	// GValues are dropped, per gstutil.SetNumericProperty's contract), so
	// copy the plain "device" property explicitly and the rest numerically.
	if gstutil.HasProperty(newEl, "device") {
		if dev, ok := oldEl.ObjectProperty("device").(string); ok && dev != "" {
			newEl.SetObjectProperty("device", dev)
		}
	}
	if n, err := gstutil.CopyProperties(oldEl, newEl); err != nil {
		slog.Warn("source: property copy", "element", name, "copied", n)
	}
	// Swap. The sink pad can only carry one link, so the old element comes
	// out before the replacement can link in. NULL first: a source that
	// just errored is usually already dead, and a clean NULL makes
	// gst_bin_remove safe.
	_ = gstutil.SetStateSafe(oldEl, gst.StateNull)
	srcPad.Unlink(peer)
	bin.Remove(oldEl)
	rollbackOld := func() {
		// A half-finished swap must not leave a broken chain: put the old
		// element back (with a dead device it re-raises its bus error,
		// which re-enters the backoff cycle).
		bin.Add(oldEl)
		srcPad.Link(peer)
		oldEl.SyncStateWithParent()
	}
	if !bin.Add(newEl) {
		gobject.UnsafeObjectUnref(newEl)
		rollbackOld()
		return errRebuildFailed
	}
	// Link AFTER bin.Add (GStreamer 1.28 breaks pre-insertion links).
	if newPad := newEl.GetStaticPad("src"); newPad == nil || newPad.Link(peer) != gst.PadLinkOK {
		bin.Remove(newEl)
		gobject.UnsafeObjectUnref(newEl)
		rollbackOld()
		return errRebuildFailed
	}
	// Replace references in any attached layer's chain so a later
	// teardown closes the element that is actually in the pipeline.
	for _, h := range cp.layers {
		h.replaceElement(oldEl, newEl)
	}
	// Bring the replacement to the pipeline's state like attachChain does.
	newEl.SyncStateWithParent()
	slog.Info("source: device source rebuilt in place", "element", name, "factory", factory)
	return nil
}

// replaceElement swaps one element for its replacement in this layer's
// element lists. Must run on the command goroutine.
func (h *layerHandle) replaceElement(oldEl, newEl gst.Element) {
	repl := func(list []gst.Element) {
		for i, e := range list {
			if gstutil.Ptr(e) == gstutil.Ptr(oldEl) {
				list[i] = newEl
			}
		}
	}
	repl(h.chain)
	repl(h.audioChain)
}
