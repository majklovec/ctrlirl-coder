package compositor

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// HDMI-audio presence gate (the belabox rk3588-monitor-hdmi-audio idea).
//
// The RK3588 hdmirx driver exposes /sys/.../hdmirx/hdmirx/audio_present:
// it flips to 0 when the HDMI source stops sending embedded audio (unplug,
// source format change, silent-mode source) and back to 1 when audio
// resumes. An alsasrc on hw:CARD=rockchiphdmiin cannot work while it reads
// 0 — restarting the whole graph in that window only burns attempts and
// restarts against a card that has nothing to capture. The recovery loop
// consults the node and holds the pending restart until audio returns
// (edge: 0 → 1 resumes recovery immediately, at the next poll tick), so an
// unplug/replug settles into one clean NULL → PLAYING when the signal is
// back instead of retrying through the dead window.
//
// The node is the RK3588 vendor-BSP layout; when it is absent (other
// SoCs, dev machines, containers) the gate is disabled and recovery behaves
// exactly as before.

// hdmiAudioPresentGlob locates the audio_present attribute. The platform
// device base (fdee0000.hdmirx-controller) varies per SoC, hence the glob.
const hdmiAudioPresentGlob = "/sys/devices/platform/*hdmirx*/hdmirx/hdmirx/audio_present"

// hdmiAudioGatePoll is how often a held restart re-reads the node.
const hdmiAudioGatePoll = 2 * sourceRetryInterval

// hdmiAudioPresent read function (1 = audio present, second value = node
// usable). Replaceable in tests; the production reader is sysfsReadAudioPresent.
var hdmiAudioPresent = sysfsReadAudioPresent

// audioGate holds alsasrc recovery while the HDMI source has no audio.
// One per recoverSources run; single-goroutine state, no locking needed.
type audioGate struct {
	held bool
	log  *slog.Logger
}

// blocks reports whether the recovery attempt must wait: only alsasrc
// failures are gated (v4l2src device errors are unrelated to HDMI audio),
// and only when the sysfs node reads 0. Read errors disable the gate.
func (g *audioGate) blocks(factory, elementName string) bool {
	if factory != "alsasrc" {
		return false
	}
	present, ok := hdmiAudioPresent()
	if !ok {
		return false
	}
	switch {
	case !present && !g.held:
		g.held = true
		g.log.Warn("source: HDMI audio absent; holding alsasrc restart until it returns",
			"element", elementName, "node", hdmiAudioPresentGlob)
	case present && g.held:
		g.held = false
		g.log.Info("source: HDMI audio returned; resuming alsasrc restart",
			"element", elementName)
	}
	return g.held
}

// wait returns how long to sleep before re-evaluating the gate, or 0 when
// the restart may run now.
func (g *audioGate) wait() time.Duration {
	if g.held {
		return hdmiAudioGatePoll
	}
	return 0
}

// sysfsReadAudioPresent reads the first node matching hdmiAudioPresentGlob.
// ok=false when the node does not exist or cannot be read (gate disabled).
func sysfsReadAudioPresent() (present, ok bool) {
	return readAudioPresentFile(hdmiAudioPresentGlob)
}

// readAudioPresentFile reads the first file matching glob; ok=false when no
// file matches or any read fails. Exposed via glob parameter so tests can
// target a temp file.
func readAudioPresentFile(glob string) (present, ok bool) {
	matches, err := filepath.Glob(glob)
	if err != nil || len(matches) == 0 {
		return false, false
	}
	for _, m := range matches {
		data, err := os.ReadFile(m)
		if err != nil {
			continue
		}
		return strings.TrimSpace(string(data)) == "1", true
	}
	return false, false
}
