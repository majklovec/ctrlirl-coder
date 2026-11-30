// Package config loads the TOML configuration file: the original ctrlirl_coder
// schema (general / srt / adaptive / aimd) plus the [overlay], [pipeline] and
// [scene] tables added for the multi-layer compositor.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/BurntSushi/toml"
)

// Config is the full application configuration. Sub-structs map to TOML
// tables by their `toml:"..."` tag; key names match the original
// ctrlirl_coder.conf schema so values carry over directly (only the format
// changes).
type Config struct {
	// Sink selects the output path: "srt" (direct SRT socket) or "srtla"
	// (SRT Link Aggregation over multiple uplinks). Defaults to "srt".
	Sink     string         `toml:"sink" json:"sink"`
	General  GeneralParams  `toml:"general" json:"general"`
	SRT      SRTParams      `toml:"srt" json:"srt"`
	SRTLA    SRTLAParams    `toml:"srtla" json:"srtla"`
	Adaptive AdaptiveParams `toml:"adaptive" json:"adaptive"`
	Aimd     AimdParams     `toml:"aimd" json:"aimd"`
	Overlay  Overlay        `toml:"overlay" json:"overlay"`
	Pipeline Pipeline       `toml:"pipeline" json:"pipeline"`
	Scene    Scene          `toml:"scene" json:"scene"`
	Control  Control        `toml:"control" json:"control"`
}

// Sink selectors.
const (
	SinkSRT   = "srt"
	SinkSRTLA = "srtla"
)

// GeneralParams mirrors the [general] table.
type GeneralParams struct {
	MinBitrateKbps int    `toml:"min_bitrate" json:"min_bitrate"`
	MaxBitrateKbps int    `toml:"max_bitrate" json:"max_bitrate"`
	Balancer       string `toml:"balancer" json:"balancer"`
	// FrameStallMS is the frame-production stall threshold (ms): no frame
	// pulled from the appsink for this long flags the pipeline as
	// zombie-encoding and the adaptive balancer drops to the minimum bitrate
	// (the original frame_liveness watchdog gate). 0 → 3000 ms default.
	FrameStallMS int `toml:"frame_stall_ms" json:"frame_stall_ms"`
}

// SRTParams mirrors the [srt] table. URI is the authoritative SRT destination:
// the pipeline template carries no SRT sink (it ends in a terminal appsink),
// so the process owns the socket and this field says where to send.
type SRTParams struct {
	LatencyMs  int    `toml:"latency" json:"latency"`
	URI        string `toml:"uri" json:"uri"`
	StreamID   string `toml:"streamid" json:"streamid"`
	Passphrase string `toml:"passphrase" json:"passphrase"`
	// MaxBandwidthKbps, when > 0, caps the SRT send rate in kbit/s (converted
	// to the bytes/s SRTO_MAXBW takes).
	MaxBandwidthKbps int `toml:"max_bandwidth_kbps" json:"max_bandwidth_kbps"`
}

// AdaptiveParams mirrors the [adaptive] table (steps in Kbps, intervals ms).
type AdaptiveParams struct {
	IncrStep     int `toml:"incr_step" json:"incr_step"`
	DecrStep     int `toml:"decr_step" json:"decr_step"`
	IncrInterval int `toml:"incr_interval" json:"incr_interval"`
	DecrInterval int `toml:"decr_interval" json:"decr_interval"`
}

// AimdParams mirrors the [aimd] table (step in Kbps, mult unitless).
type AimdParams struct {
	IncrStep     int     `toml:"incr_step" json:"incr_step"`
	DecrMult     float64 `toml:"decr_mult" json:"decr_mult"`
	IncrInterval int     `toml:"incr_interval" json:"incr_interval"`
	DecrInterval int     `toml:"decr_interval" json:"decr_interval"`
}

// Overlay configures the on-screen stats text (updated at ~1 Hz).
type Overlay struct {
	Enabled    bool   `toml:"enabled" json:"enabled"`
	Format     string `toml:"format" json:"format"`
	IntervalMS int    `toml:"interval_ms" json:"interval_ms"`
}

// Pipeline points at a .pipeline template file (single-layer, original-style).
type Pipeline struct {
	Template string `toml:"template" json:"template"`
}

// Scene points at a JSON scene descriptor (multi-layer compositor).
type Scene struct {
	ConfigPath string `toml:"config_path" json:"config_path"`
}

// Control configures the shared HTTP API server: one listener carrying
// the JSON-RPC 2.0 control API (POST /rpc) and the /metrics endpoint
// (GET /metrics, Prometheus text exposition format).
type Control struct {
	// Addr is the listen address (e.g. "127.0.0.1:8899"). Empty: the API
	// server is disabled. A --api-addr flag overrides it.
	Addr string `toml:"addr" json:"addr"`
}

// Load reads and validates the TOML file at path. Invalid values fail fast
// with a descriptive error.
func Load(path string) (*Config, error) {
	cfg := &Config{}
	if _, err := toml.DecodeFile(path, cfg); err != nil {
		return nil, fmt.Errorf("config: load %s: %w", path, err)
	}
	cfg.applyDefaults()

	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (c *Config) applyDefaults() {
	if c.Sink == "" {
		c.Sink = SinkSRT
	}
	if c.General.Balancer == "" {
		c.General.Balancer = "adaptive"
	}
	if c.SRT.LatencyMs <= 0 {
		c.SRT.LatencyMs = 2000
	}
	if c.SRTLA.ReceiverPort <= 0 {
		c.SRTLA.ReceiverPort = 5000
	}
	if c.SRTLA.Mode == "" {
		c.SRTLA.Mode = "enhanced"
	}
	if c.SRTLA.ConnTimeoutMs <= 0 {
		c.SRTLA.ConnTimeoutMs = 5000
	}
	if c.General.MinBitrateKbps <= 0 {
		c.General.MinBitrateKbps = 500
	}
	if c.General.MaxBitrateKbps <= 0 {
		c.General.MaxBitrateKbps = 6000
	}
	if c.General.FrameStallMS <= 0 {
		c.General.FrameStallMS = 3000
	}
	if c.Overlay.IntervalMS <= 0 {
		c.Overlay.IntervalMS = 1000
	}
	if c.Overlay.Format == "" {
		c.Overlay.Format = DefaultOverlayFormat
	}
}

// DefaultOverlayFormat matches the original overlay_ui.c layout:
//
//	b: <set_kbps>/<throughput_mbps> rtt: <rtt>/<min>/<max> bs: <bs>/<t1>/<t2>/<t3>
const DefaultOverlayFormat = "  b: %5d/%5.0f rtt: %3d/%3d/%3d bs: %3d/%3d/%3d/%3d"

// Validate enforces sane cross-field invariants and fails fast.
func (c *Config) Validate() error {
	if c.General.MinBitrateKbps <= 0 {
		return fmt.Errorf("config: min_bitrate must be > 0 (got %d)", c.General.MinBitrateKbps)
	}
	if c.General.MaxBitrateKbps < c.General.MinBitrateKbps {
		return fmt.Errorf("config: max_bitrate (%d) must be >= min_bitrate (%d)",
			c.General.MaxBitrateKbps, c.General.MinBitrateKbps)
	}
	switch c.General.Balancer {
	case "adaptive", "fixed", "aimd":
	default:
		return fmt.Errorf("config: unknown balancer %q (want adaptive|fixed|aimd)", c.General.Balancer)
	}
	switch c.Sink {
	case SinkSRT, SinkSRTLA:
	default:
		return fmt.Errorf("config: unknown sink %q (want srt|srtla)", c.Sink)
	}
	if c.Aimd.DecrMult < 0 || c.Aimd.DecrMult >= 1 {
		return fmt.Errorf("config: aimd.decr_mult must be in [0,1) (got %v)", c.Aimd.DecrMult)
	}
	if c.Sink == SinkSRTLA {
		if c.SRTLA.ReceiverHost == "" {
			return fmt.Errorf("config: srtla.receiver_host is required when sink = %q", SinkSRTLA)
		}
		if len(c.SRTLA.UplinkIPs) == 0 {
			return fmt.Errorf("config: srtla.uplink_ips must not be empty when sink = %q", SinkSRTLA)
		}
	}
	return nil
}

// Normalize fills in the same defaults Load does (in place), so a config
// built by a patch — not only one read from a file — is complete before
// validation.
func (c *Config) Normalize() { c.applyDefaults() }

// MinBitratebps returns the configured minimum in bits/second.
func (c *Config) MinBitratebps() int { return c.General.MinBitrateKbps * 1000 }

// MaxBitratebps returns the configured maximum in bits/second.
func (c *Config) MaxBitratebps() int { return c.General.MaxBitrateKbps * 1000 }

// Clone returns an independent copy (nested slices copied too; Config has no
// maps). Safe to pass around without aliasing the live settings.
func (c *Config) Clone() *Config {
	if c == nil {
		return nil
	}
	nc := *c
	nc.SRTLA.UplinkIPs = slices.Clone(c.SRTLA.UplinkIPs)
	return &nc
}

// Patch copies only the present pointer fields of p into the receiver —
// omitted fields keep their current value (the `layer.set` semantics, at
// config scope). A present non-nil field overwrites wholesale.
func (c *Config) Patch(p *Patch) {
	if p.Sink != nil {
		c.Sink = *p.Sink
	}
	if g := p.General; g.present() {
		if g.MinBitrateKbps != nil {
			c.General.MinBitrateKbps = *g.MinBitrateKbps
		}
		if g.MaxBitrateKbps != nil {
			c.General.MaxBitrateKbps = *g.MaxBitrateKbps
		}
		if g.Balancer != nil {
			c.General.Balancer = *g.Balancer
		}
		if g.FrameStallMS != nil {
			c.General.FrameStallMS = *g.FrameStallMS
		}
	}
	s := p.SRT
	if s.LatencyMs != nil {
		c.SRT.LatencyMs = *s.LatencyMs
	}
	if s.URI != nil {
		c.SRT.URI = *s.URI
	}
	if s.StreamID != nil {
		c.SRT.StreamID = *s.StreamID
	}
	if s.Passphrase != nil {
		c.SRT.Passphrase = *s.Passphrase
	}
	if s.MaxBandwidthKbps != nil {
		c.SRT.MaxBandwidthKbps = *s.MaxBandwidthKbps
	}
	la := p.SRTLA
	if la.ReceiverHost != nil {
		c.SRTLA.ReceiverHost = *la.ReceiverHost
	}
	if la.ReceiverPort != nil {
		c.SRTLA.ReceiverPort = *la.ReceiverPort
	}
	if la.UplinkIPs != nil {
		c.SRTLA.UplinkIPs = la.UplinkIPs
	}
	if la.Mode != nil {
		c.SRTLA.Mode = *la.Mode
	}
	if la.ConnTimeoutMs != nil {
		c.SRTLA.ConnTimeoutMs = *la.ConnTimeoutMs
	}
	aa := p.Adaptive
	if aa.IncrStep != nil {
		c.Adaptive.IncrStep = *aa.IncrStep
	}
	if aa.DecrStep != nil {
		c.Adaptive.DecrStep = *aa.DecrStep
	}
	if aa.IncrInterval != nil {
		c.Adaptive.IncrInterval = *aa.IncrInterval
	}
	if aa.DecrInterval != nil {
		c.Adaptive.DecrInterval = *aa.DecrInterval
	}
	am := p.Aimd
	if am.IncrStep != nil {
		c.Aimd.IncrStep = *am.IncrStep
	}
	if am.DecrMult != nil {
		c.Aimd.DecrMult = *am.DecrMult
	}
	if am.IncrInterval != nil {
		c.Aimd.IncrInterval = *am.IncrInterval
	}
	if am.DecrInterval != nil {
		c.Aimd.DecrInterval = *am.DecrInterval
	}
	ov := p.Overlay
	if ov.Enabled != nil {
		c.Overlay.Enabled = *ov.Enabled
	}
	if ov.Format != nil {
		c.Overlay.Format = *ov.Format
	}
	if ov.IntervalMS != nil {
		c.Overlay.IntervalMS = *ov.IntervalMS
	}
	if p.Pipeline.Template != nil {
		c.Pipeline.Template = *p.Pipeline.Template
	}
	if p.Scene.ConfigPath != nil {
		c.Scene.ConfigPath = *p.Scene.ConfigPath
	}
	if p.Control.Addr != nil {
		c.Control.Addr = *p.Control.Addr
	}
}

// RestartKeys lists the dotted paths inside p that only take effect on a
// process restart: the srt/session socket cannot be reconfigured in place
// (and the sink kind, pipeline template, scene file and API address are
// process-bootstrap choices). Everything else is applied live.
func RestartKeys(p *Patch) []string {
	var out []string
	if p.Sink != nil {
		out = append(out, "sink")
	}
	if p.SRT.LatencyMs != nil || p.SRT.URI != nil || p.SRT.StreamID != nil ||
		p.SRT.Passphrase != nil || p.SRT.MaxBandwidthKbps != nil {
		out = append(out, "srt")
	}
	if p.Pipeline.Template != nil {
		out = append(out, "pipeline.template")
	}
	if p.Scene.ConfigPath != nil {
		out = append(out, "scene.config_path")
	}
	if p.Control.Addr != nil {
		out = append(out, "control.addr")
	}
	return out
}

// Save marshals the config to TOML at path, replacing the file. The
// on-disk table/key layout matches original ctrlirl_coder.conf, so values
// carry over to a process restart (and are re-read by the next SIGHUP
// reload).
func (c *Config) Save(path string) error {
	data, err := toml.Marshal(c)
	if err != nil {
		return fmt.Errorf("config: marshal: %w", err)
	}
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("config: mkdir %s: %w", dir, err)
		}
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("config: write %s: %w", path, err)
	}
	return nil
}

// Patch is the partial config a `config.set` call carries: a field that is
// nil is omitted (kept), a present field overwrites.
type Patch struct {
	Sink     *string       `json:"sink"`
	General  GeneralPatch  `json:"general"`
	SRT      SRTPatch      `json:"srt"`
	SRTLA    SRTLAPatch    `json:"srtla"`
	Adaptive AdaptivePatch `json:"adaptive"`
	Aimd     AimdPatch     `json:"aimd"`
	Overlay  OverlayPatch  `json:"overlay"`
	Pipeline PipelinePatch `json:"pipeline"`
	Scene    ScenePatch    `json:"scene"`
	Control  ControlPatch  `json:"control"`
}

// GeneralPatch is the [general] table of a config.set call.
type GeneralPatch struct {
	MinBitrateKbps *int    `json:"min_bitrate"`
	MaxBitrateKbps *int    `json:"max_bitrate"`
	Balancer       *string `json:"balancer"`
	FrameStallMS   *int    `json:"frame_stall_ms"`
}

// present reports whether any field of the patch is set.
func (g GeneralPatch) present() bool {
	return g.MinBitrateKbps != nil || g.MaxBitrateKbps != nil ||
		g.Balancer != nil || g.FrameStallMS != nil
}

// SRTPatch is the [srt] table of a config.set call.
type SRTPatch struct {
	LatencyMs        *int    `json:"latency"`
	URI              *string `json:"uri"`
	StreamID         *string `json:"streamid"`
	Passphrase       *string `json:"passphrase"`
	MaxBandwidthKbps *int    `json:"max_bandwidth_kbps"`
}

// SRTLAPatch is the [srtla] table of a config.set call.
type SRTLAPatch struct {
	ReceiverHost  *string  `json:"receiver_host"`
	ReceiverPort  *int     `json:"receiver_port"`
	UplinkIPs     []string `json:"uplink_ips"`
	Mode          *string  `json:"mode"`
	ConnTimeoutMs *int     `json:"conn_timeout_ms"`
}

// AdaptivePatch is the [adaptive] table of a config.set call.
type AdaptivePatch struct {
	IncrStep     *int `json:"incr_step"`
	DecrStep     *int `json:"decr_step"`
	IncrInterval *int `json:"incr_interval"`
	DecrInterval *int `json:"decr_interval"`
}

// AimdPatch is the [aimd] table of a config.set call.
type AimdPatch struct {
	IncrStep     *int     `json:"incr_step"`
	DecrMult     *float64 `json:"decr_mult"`
	IncrInterval *int     `json:"incr_interval"`
	DecrInterval *int     `json:"decr_interval"`
}

// OverlayPatch is the [overlay] table of a config.set call.
type OverlayPatch struct {
	Enabled    *bool   `json:"enabled"`
	Format     *string `json:"format"`
	IntervalMS *int    `json:"interval_ms"`
}

// PipelinePatch is the [pipeline] table of a config.set call.
type PipelinePatch struct {
	Template *string `json:"template"`
}

// ScenePatch is the [scene] table of a config.set call.
type ScenePatch struct {
	ConfigPath *string `json:"config_path"`
}

// ControlPatch is the [control] table of a config.set call.
type ControlPatch struct {
	Addr *string `json:"addr"`
}
