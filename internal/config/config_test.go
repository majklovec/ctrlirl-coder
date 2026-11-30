package config

import (
	"os"
	"path/filepath"
	"testing"
)

func writeTemp(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "test.toml")
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

const sample = `
[general]
min_bitrate = 500
max_bitrate = 6000
balancer = "adaptive"

[srt]
latency = 2500
uri = "srt://10.0.0.1:9000"
streamid = "live1"
passphrase = "secret"

[adaptive]
incr_step = 30
decr_step = 100
incr_interval = 500
decr_interval = 200

[aimd]
incr_step = 50
decr_mult = 0.75
incr_interval = 500
decr_interval = 200

[overlay]
enabled = true
interval_ms = 500

[pipeline]
template = "pipeline/example-full.pipeline"

[scene]
config_path = "pipeline/example-scene.json"
`

func TestLoad(t *testing.T) {
	c, err := Load(writeTemp(t, sample))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if c.General.MinBitrateKbps != 500 || c.General.MaxBitrateKbps != 6000 {
		t.Errorf("bitrates = %d/%d, want 500/6000", c.General.MinBitrateKbps, c.General.MaxBitrateKbps)
	}
	if c.General.Balancer != "adaptive" {
		t.Errorf("balancer = %q", c.General.Balancer)
	}
	if c.SRT.LatencyMs != 2500 {
		t.Errorf("latency = %d, want 2500", c.SRT.LatencyMs)
	}
	if c.SRT.URI != "srt://10.0.0.1:9000" || c.SRT.StreamID != "live1" || c.SRT.Passphrase != "secret" {
		t.Errorf("srt section not parsed: %+v", c.SRT)
	}
	if c.Overlay.IntervalMS != 500 || !c.Overlay.Enabled {
		t.Errorf("overlay = %+v", c.Overlay)
	}
	if c.Overlay.Format == "" {
		t.Errorf("overlay format default not applied")
	}
	if c.Scene.ConfigPath != "pipeline/example-scene.json" {
		t.Errorf("scene = %+v", c.Scene)
	}
	p := c.BalancerParams(2500, 1316)
	if p.MinBitrate != 500000 || p.MaxBitrate != 6000000 {
		t.Errorf("BalancerParams bps = %d/%d", p.MinBitrate, p.MaxBitrate)
	}
	if p.AdaptiveIncrStep != 30000 || p.AimdDecrMult != 0.75 {
		t.Errorf("tuning not converted: %+v", p)
	}
}

func TestDefaults(t *testing.T) {
	c, err := Load(writeTemp(t, "[general]\n"))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if c.General.Balancer != "adaptive" {
		t.Errorf("default balancer = %q", c.General.Balancer)
	}
	if c.SRT.LatencyMs != 2000 {
		t.Errorf("default latency = %d", c.SRT.LatencyMs)
	}
	if c.General.MinBitrateKbps != 500 || c.General.MaxBitrateKbps != 6000 {
		t.Errorf("default bitrates = %d/%d", c.General.MinBitrateKbps, c.General.MaxBitrateKbps)
	}
	if c.Overlay.IntervalMS != 1000 {
		t.Errorf("default overlay interval = %d", c.Overlay.IntervalMS)
	}
}

func TestValidateErrors(t *testing.T) {
	cases := map[string]string{
		"max<min":  "[general]\nmin_bitrate = 6000\nmax_bitrate = 500\n",
		"bad algo": "[general]\nbalancer = \"bogus\"\n",
		"bad mult": "[general]\n\n[aimd]\ndecr_mult = 1.5\n",
	}
	for name, body := range cases {
		if _, err := Load(writeTemp(t, body)); err == nil {
			t.Errorf("%s: expected validation error, got nil", name)
		}
	}
}

func TestLoadMissingFile(t *testing.T) {
	if _, err := Load("/nonexistent/nope.toml"); err == nil {
		t.Fatalf("expected error for missing file")
	}
}

func TestPatch(t *testing.T) {
	base := &Config{}
	base.Normalize()
	before := base.General.MinBitrateKbps
	if before != 500 {
		t.Fatalf("default min = %d, want 500", before)
	}

	max := 4000
	bal := "aimd"
	lat := 3500
	ovOn := true
	ip := "203.0.113.9"
	base.Patch(&Patch{
		General:  GeneralPatch{MaxBitrateKbps: &max, Balancer: &bal},
		SRT:      SRTPatch{LatencyMs: &lat},
		SRTLA:    SRTLAPatch{UplinkIPs: []string{ip}},
		Overlay:  OverlayPatch{Enabled: &ovOn},
		Aimd:     AimdPatch{DecrMult: ptr(0.5)},
	})

	// Patched fields changed...
	if base.General.MaxBitrateKbps != 4000 {
		t.Errorf("max = %d, want 4000", base.General.MaxBitrateKbps)
	}
	if base.General.Balancer != "aimd" {
		t.Errorf("balancer = %q, want aimd", base.General.Balancer)
	}
	if base.SRT.LatencyMs != 3500 {
		t.Errorf("latency = %d, want 3500", base.SRT.LatencyMs)
	}
	if len(base.SRTLA.UplinkIPs) != 1 || base.SRTLA.UplinkIPs[0] != ip {
		t.Errorf("uplinks = %v", base.SRTLA.UplinkIPs)
	}
	if !base.Overlay.Enabled {
		t.Errorf("overlay not enabled")
	}
	if base.Aimd.DecrMult != 0.5 {
		t.Errorf("decr_mult = %v, want 0.5", base.Aimd.DecrMult)
	}
	// ...unpatched fields kept their previous value.
	if base.General.MinBitrateKbps != 500 {
		t.Errorf("min must be unchanged, got %d", base.General.MinBitrateKbps)
	}
	if base.Overlay.IntervalMS != 1000 {
		t.Errorf("overlay interval must be unchanged, got %d", base.Overlay.IntervalMS)
	}
}

func TestSaveAndReload(t *testing.T) {
	c := &Config{}
	c.Normalize()
	c.General.MaxBitrateKbps = 7500
	c.SRT.URI = "srt://10.0.0.9:9000"
	c.Overlay.Enabled = true
	c.SRTLA.UplinkIPs = []string{"1.1.1.1", "2.2.2.2"}

	path := filepath.Join(t.TempDir(), "nested", "out.toml")
	if err := c.Save(path); err != nil {
		t.Fatalf("Save: %v", err)
	}

	rl, err := Load(path)
	if err != nil {
		t.Fatalf("Load(Save): %v", err)
	}
	if rl.General.MaxBitrateKbps != 7500 {
		t.Errorf("round-trip max = %d, want 7500", rl.General.MaxBitrateKbps)
	}
	if rl.SRT.URI != "srt://10.0.0.9:9000" {
		t.Errorf("round-trip uri = %q", rl.SRT.URI)
	}
	if !rl.Overlay.Enabled {
		t.Errorf("round-trip overlay enabled lost")
	}
	if len(rl.SRTLA.UplinkIPs) != 2 || rl.SRTLA.UplinkIPs[1] != "2.2.2.2" {
		t.Errorf("round-trip uplinks = %v", rl.SRTLA.UplinkIPs)
	}
}

func TestRestartKeys(t *testing.T) {
	// Only the runtime-unsafe surface is reported; live keys are not.
	keys := RestartKeys(&Patch{
		Sink:          ptr("srt"),
		SRT:           SRTPatch{LatencyMs: ptr(1)},
		Pipeline:      PipelinePatch{Template: ptr("p")},
		Scene:         ScenePatch{ConfigPath: ptr("s")},
		Control:       ControlPatch{Addr: ptr("0.0.0.0:1")},
		General:       GeneralPatch{MaxBitrateKbps: ptr(9)},
		Overlay:       OverlayPatch{Enabled: ptr(true)},
		SRTLA:         SRTLAPatch{ReceiverHost: ptr("h")},
	})
	want := []string{"sink", "srt", "pipeline.template", "scene.config_path", "control.addr"}
	if len(keys) != len(want) {
		t.Fatalf("restart keys = %v, want %v", keys, want)
	}
	for i := range want {
		if keys[i] != want[i] {
			t.Errorf("restart keys[%d] = %q, want %q", i, keys[i], want[i])
		}
	}
	// A pure live patch reports no restart keys.
	if got := RestartKeys(&Patch{General: GeneralPatch{MaxBitrateKbps: ptr(9)}}); len(got) != 0 {
		t.Errorf("live-only patch reported restart keys %v", got)
	}
}

func TestCloneIsIndependent(t *testing.T) {
	c := &Config{}
	c.Normalize()
	c.SRTLA.UplinkIPs = []string{"1.1.1.1"}
	d := c.Clone()
	d.SRTLA.UplinkIPs[0] = "9.9.9.9"
	d.General.MinBitrateKbps = 1
	if c.SRTLA.UplinkIPs[0] != "1.1.1.1" {
		t.Errorf("clone aliased the uplink slice: %v", c.SRTLA.UplinkIPs)
	}
	if c.General.MinBitrateKbps != 500 {
		t.Errorf("clone aliased general: %d", c.General.MinBitrateKbps)
	}
}

func ptr[T any](v T) *T { return &v }

func TestSRTLAResolved(t *testing.T) {
	body := `sink = "srtla"
[general]
[srtla]
receiver_host = "srtla.example.com"
uplink_ips = ["192.168.1.10", "10.0.0.5"]
mode = "classic"
`
	c, err := Load(writeTemp(t, body))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if c.Sink != "srtla" {
		t.Errorf("sink = %q, want srtla", c.Sink)
	}
	s := c.SRTLA
	if s.ReceiverPort != 5000 {
		t.Errorf("default receiver_port = %d", s.ReceiverPort)
	}
	if s.ConnTimeoutMs != 5000 {
		t.Errorf("default conn_timeout_ms = %d", s.ConnTimeoutMs)
	}
	if len(s.UplinkIPs) != 2 || s.UplinkIPs[1] != "10.0.0.5" {
		t.Errorf("uplink_ips = %v", s.UplinkIPs)
	}
	cfg := s.ToSRTLAConfig()
	if cfg.Mode != "classic" {
		t.Errorf("mode = %q, want classic", cfg.Mode)
	}
	if cfg.ReceiverHost != "srtla.example.com" {
		t.Errorf("receiver_host = %q", cfg.ReceiverHost)
	}
}

func TestSRTLAValidate(t *testing.T) {
	cases := map[string]string{
		"no host": `
sink = "srtla"
[general]
[srtla]
uplink_ips = ["1.2.3.4"]
`,
		"no uplinks": `
sink = "srtla"
[general]
[srtla]
receiver_host = "h"
`,
		"bad sink": `
sink = "hls"
[general]
`,
	}
	for name, body := range cases {
		if _, err := Load(writeTemp(t, body)); err == nil {
			t.Errorf("%s: expected validation error, got nil", name)
		}
	}
	// Direct SRT (default sink) with no srtla fields is fine.
	if _, err := Load(writeTemp(t, "[general]\n")); err != nil {
		t.Errorf("default sink should not require srtla fields: %v", err)
	}
	if _, err := Load(writeTemp(t, "sink = \"srt\"\n[general]\n")); err != nil {
		t.Errorf("sink=srt should not require srtla fields: %v", err)
	}
}
