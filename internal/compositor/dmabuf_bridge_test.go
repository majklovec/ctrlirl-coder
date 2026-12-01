package compositor

import (
	"testing"

	"github.com/go-gst/go-gst/pkg/gst"
)

func TestBridgeInsertedAfterMatchingUpstreamElement(t *testing.T) {
	cp, err := New("videotestsrc name=dec num-buffers=5 ! queue ! identity ! " +
		"textoverlay name=overlay text=x ! fakesink")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(func() { _ = cp.Stop() })

	dec := cp.pipeline.As().GetByName("dec")
	if isDMABufDecoder(dec) {
		t.Fatal("videotestsrc classified as DMABuf decoder")
	}
	if peer := dec.GetStaticPad("src").GetPeer().GetParentElement(); factoryName(peer) != "queue" {
		t.Fatalf("bridge inserted for non-DMABuf source: peer=%s", factoryName(peer))
	}

	isDec := func(el gst.Element) bool { return el.GetName() == "dec" }
	cp.bridgeBefore(cp.overlayEl, "video_sink", "videoconvert", "video/x-raw", isDec)

	conv := dec.GetStaticPad("src").GetPeer().GetParentElement()
	if factoryName(conv) != "videoconvert" {
		t.Fatalf("decoder peer = %s, want videoconvert", factoryName(conv))
	}
	filt := conv.GetStaticPad("src").GetPeer().GetParentElement()
	if factoryName(filt) != "capsfilter" {
		t.Fatalf("bridge peer = %s, want capsfilter", factoryName(filt))
	}
	if next := filt.GetStaticPad("src").GetPeer().GetParentElement(); factoryName(next) != "queue" {
		t.Fatalf("capsfilter peer = %s, want queue", factoryName(next))
	}
	if again := findBridgeDecoder(cp.overlayEl, "video_sink", "videoconvert", isDec); again != nil {
		t.Fatal("walk passed through existing bridge; would double-insert")
	}

	if err := cp.Start(); err != nil {
		t.Fatalf("Start with bridge: %v", err)
	}
}

func TestBridgeWalkStopsAtNonLinearElement(t *testing.T) {
	cp, err := New("videotestsrc name=dec ! tee name=t ! queue ! " +
		"textoverlay name=overlay text=x ! fakesink t. ! queue ! fakesink")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(func() { _ = cp.Stop() })
	isDec := func(el gst.Element) bool { return el.GetName() == "dec" }
	if got := findBridgeDecoder(cp.overlayEl, "video_sink", "videoconvert", isDec); got != nil {
		t.Fatalf("walk crossed tee to %s", got.GetName())
	}
}
