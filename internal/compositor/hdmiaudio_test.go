package compositor

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
)

// withAudioPresent swaps the audio_present reader for the duration of a test.
func withAudioPresent(t *testing.T, f func() (bool, bool)) {
	t.Helper()
	old := hdmiAudioPresent
	hdmiAudioPresent = f
	t.Cleanup(func() { hdmiAudioPresent = old })
}

func discardLog() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

// The gate only holds alsasrc: v4l2src device loss must restart even while
// the sysfs node reads 0 (video may outlive audio).
func TestAudioGateIgnoresVideoSources(t *testing.T) {
	withAudioPresent(t, func() (bool, bool) { return false, true })
	gate := &audioGate{log: discardLog()}
	if gate.blocks("v4l2src", "v4l2src0") {
		t.Fatal("v4l2src must not be gated by HDMI audio presence")
	}
	if !gate.blocks("alsasrc", "alsasrc0") {
		t.Fatal("alsasrc must be held while audio_present reads 0")
	}
	if gate.wait() <= 0 {
		t.Fatal("held gate must request a re-poll delay")
	}
}

// No sysfs node (other boards, dev machines): the gate stays out of the way.
func TestAudioGateDisabledWithoutNode(t *testing.T) {
	withAudioPresent(t, func() (bool, bool) { return false, false })
	gate := &audioGate{log: discardLog()}
	if gate.blocks("alsasrc", "alsasrc0") {
		t.Fatal("gate must be inactive when the sysfs node is unavailable")
	}
	if gate.wait() != 0 {
		t.Fatal("inactive gate must not add delay")
	}
}

// 0 → 1 transition resumes the held restart.
func TestAudioGateResumesWhenAudioReturns(t *testing.T) {
	present := false
	withAudioPresent(t, func() (bool, bool) { return present, true })
	gate := &audioGate{log: discardLog()}

	if !gate.blocks("alsasrc", "alsasrc0") {
		t.Fatal("expected hold while absent")
	}
	present = true
	if gate.blocks("alsasrc", "alsasrc0") {
		t.Fatal("expected resume once audio_present reads 1")
	}
	if gate.wait() != 0 {
		t.Fatal("resumed gate must not add delay")
	}
}

// readAudioPresentFile parses the node value and tolerates missing files.
func TestReadAudioPresentFile(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "audio_present")
	if p, ok := readAudioPresentFile(missing); ok || p {
		t.Fatal("missing file: ok must be false")
	}

	path := filepath.Join(t.TempDir(), "audio_present")
	tests := []struct {
		value  string
		want   bool
		wantOK bool
	}{
		{"1\n", true, true},
		{"0", false, true},
		{"garbage", false, true},
	}
	for _, c := range tests {
		if err := os.WriteFile(path, []byte(c.value), 0o644); err != nil {
			t.Fatal(err)
		}
		if p, ok := readAudioPresentFile(path); ok != c.wantOK || p != c.want {
			t.Errorf("value %q: got (%v, %v), want (%v, %v)", c.value, p, ok, c.want, c.wantOK)
		}
	}
}
