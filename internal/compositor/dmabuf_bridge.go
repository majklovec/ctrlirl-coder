package compositor

import (
	"fmt"
	"log/slog"
	"os"
	"strings"

	"github.com/go-gst/go-gst/pkg/gst"

	"ctrlirl-coder/internal/gstutil"
)

// Rockchip MPP decoders (mppjpegdec, mppvideodec) always push
// video/x-raw(memory:DMABuf), ignoring sysmem-only downstream caps, and
// textoverlay cannot accept DMABuf: the pipeline fails with not-negotiated
// on every start. Rather than requiring every pipeline definition to carry a
// conversion step, the coder splices a hardware RGA copy into the system
// memory right after such a decoder when the overlay sits downstream of it.
const (
	dmabufBridgeFactory = "rgavideoconvert"
	dmabufBridgeCaps    = "video/x-raw"
	// bridgeMaxHops bounds the upstream walk from the overlay.
	bridgeMaxHops = 16
)

// noDMABufBridge disables the automatic bridge (CTRLIRL_NO_DMABUF_BRIDGE).
var noDMABufBridge = os.Getenv("CTRLIRL_NO_DMABUF_BRIDGE") != ""

// isDMABufDecoder reports whether el is a decoder whose src pad template
// advertises DMABuf memory.
func isDMABufDecoder(el gst.Element) bool {
	f := el.GetFactory()
	if f == nil || !strings.Contains(f.GetMetadata("klass"), "Decoder") {
		return false
	}
	src := el.GetStaticPad("src")
	if src == nil {
		return false
	}
	caps := src.GetPadTemplateCaps()
	return caps != nil && strings.Contains(caps.String(), "memory:DMABuf")
}

func factoryName(el gst.Element) string {
	if f := el.GetFactory(); f != nil {
		return f.GetName()
	}
	return ""
}

// findBridgeDecoder walks upstream from target's "video_sink" pad through
// linear (static sink + src pad) elements and returns the first element for
// which match holds. It returns nil when the walk leaves the linear chain,
// hits an existing bridge element, or exceeds bridgeMaxHops.
func findBridgeDecoder(target gst.Element, sinkPad string, bridge string, match func(gst.Element) bool) gst.Element {
	pad := target.GetStaticPad(sinkPad)
	for hop := 0; pad != nil && hop < bridgeMaxHops; hop++ {
		peer := pad.GetPeer()
		if peer == nil {
			return nil
		}
		el := peer.GetParentElement()
		if el == nil {
			return nil
		}
		if match(el) {
			return el
		}
		if factoryName(el) == bridge || el.GetStaticPad("src") == nil {
			return nil
		}
		pad = el.GetStaticPad("sink")
	}
	return nil
}

// insertAfter splices `factory ! caps` between el's src pad and its peer.
// Pads are linked after the elements are added to bin (rule 5). On failure
// the original link is restored.
func insertAfter(bin gst.Bin, el gst.Element, factory, caps string) error {
	src := el.GetStaticPad("src")
	if src == nil {
		return fmt.Errorf("%s has no src pad", el.GetName())
	}
	peer := src.GetPeer()
	if peer == nil {
		return fmt.Errorf("%s src pad is not linked", el.GetName())
	}
	conv := gst.ElementFactoryMake(factory, "")
	if conv == nil {
		return fmt.Errorf("element %q not available", factory)
	}
	filt := gst.ElementFactoryMake("capsfilter", "")
	if filt == nil {
		return fmt.Errorf("element capsfilter not available")
	}
	filt.SetObjectProperty("caps", gst.CapsFromString(caps))

	if !bin.Add(conv) {
		return fmt.Errorf("add %s failed", factory)
	}
	if !bin.Add(filt) {
		bin.Remove(conv)
		return fmt.Errorf("add capsfilter failed")
	}
	src.Unlink(peer)
	fail := func(what string) error {
		src.Unlink(conv.GetStaticPad("sink"))
		conv.Unlink(filt)
		filt.GetStaticPad("src").Unlink(peer)
		bin.Remove(conv)
		bin.Remove(filt)
		src.Link(peer)
		return fmt.Errorf("link %s failed", what)
	}
	if r := src.Link(conv.GetStaticPad("sink")); r != gst.PadLinkOK {
		return fail(fmt.Sprintf("%s -> %s (%v)", el.GetName(), factory, r))
	}
	if !conv.Link(filt) {
		return fail(factory + " -> capsfilter")
	}
	if r := filt.GetStaticPad("src").Link(peer); r != gst.PadLinkOK {
		return fail(fmt.Sprintf("capsfilter -> downstream (%v)", r))
	}
	return nil
}

// bridgeOverlayDMABuf inserts the DMABuf → system-memory bridge in front of
// the textoverlay when a DMABuf-only decoder feeds it. Runs from New while
// the pipeline is still NULL; the inserted elements persist across the
// recovery NULL → PLAYING restarts. Absence of the bridge element is a
// warning only (non-Rockchip hosts never match).
func (cp *CompositorPipeline) bridgeOverlayDMABuf() {
	if cp.overlayEl == nil || noDMABufBridge || !gstutil.IsFactoryType(cp.overlayEl, "textoverlay") {
		return
	}
	cp.bridgeBefore(cp.overlayEl, "video_sink", dmabufBridgeFactory, dmabufBridgeCaps, isDMABufDecoder)
}

func (cp *CompositorPipeline) bridgeBefore(target gst.Element, sinkPad, factory, caps string, match func(gst.Element) bool) {
	dec := findBridgeDecoder(target, sinkPad, factory, match)
	if dec == nil {
		return
	}
	if gst.ElementFactoryFind(factory) == nil {
		slog.Warn("pipeline: DMABuf decoder feeds overlay but bridge element is missing; negotiation will likely fail",
			"decoder", dec.GetName(), "bridge", factory)
		return
	}
	if err := insertAfter(cp.pipeline.As(), dec, factory, caps); err != nil {
		slog.Warn("pipeline: DMABuf bridge insertion failed", "decoder", dec.GetName(), "err", err)
		return
	}
	slog.Info("pipeline: inserted DMABuf bridge before overlay", "decoder", dec.GetName(), "bridge", factory, "caps", caps)
}
