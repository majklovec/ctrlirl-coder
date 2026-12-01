package main

import (
	"path/filepath"
	"slices"
	"testing"

	"ctrlirl-coder/internal/config"
)

func TestAudioOnlyPipelineContract(t *testing.T) {
	audio := "audiotestsrc ! voaacenc ! aacparse ! mpegtsmux ! appsink name=appsink"
	missing, _ := pipelineContract(audio, false)
	if !slices.Equal(missing, []string{"encoder"}) {
		t.Fatalf("managed pipeline missing = %v, want [encoder]", missing)
	}
	missing, _ = pipelineContract(audio, true)
	if len(missing) != 0 {
		t.Fatalf("unmanaged pipeline rejected: %v", missing)
	}
	missing, _ = pipelineContract("audiotestsrc ! fakesink", true)
	if !slices.Equal(missing, []string{"bytetap"}) {
		t.Fatalf("unmanaged pipeline missing = %v, want [bytetap]", missing)
	}
}

func TestAppFlags(t *testing.T) {
	o, err := parseFlags([]string{"--av-delay-ms", "-2000", "--unmanaged-bitrate"})
	if err != nil || o.avDelayMS != -2000 || !o.unmanaged {
		t.Fatalf("parseFlags = %+v, %v", o, err)
	}
	if _, err := parseFlags([]string{"--av-delay-ms", "2001"}); err == nil {
		t.Fatal("out-of-range delay accepted")
	}
	o, err = parseFlags([]string{"--version"})
	if err != nil || !o.showVersion {
		t.Fatalf("parseFlags(--version) = %+v, %v", o, err)
	}
}

// TestAppSetPersists drives the ConfigBackend impl end to end: a live key
// updates the in-memory config and is written to disk; an invalid patch is
// rejected before touching either.
func TestAppSetPersists(t *testing.T) {
	base := &config.Config{}
	base.Normalize()
	a := &app{}
	a.cfg.Store(base)
	a.opts = &options{configPath: filepath.Join(t.TempDir(), "out.toml")}

	max := 4200
	restart, err := a.Set(&config.Patch{General: config.GeneralPatch{MaxBitrateKbps: &max}})
	if err != nil {
		t.Fatalf("Set: %v", err)
	}
	if len(restart) != 0 {
		t.Errorf("live-only set restart = %v, want none", restart)
	}
	if got := a.cfg.Load().General.MaxBitrateKbps; got != 4200 {
		t.Errorf("in-memory max = %d, want 4200", got)
	}
	rl, err := config.Load(a.opts.configPath)
	if err != nil {
		t.Fatalf("Load(persisted): %v", err)
	}
	if rl.General.MaxBitrateKbps != 4200 {
		t.Errorf("persisted max = %d, want 4200", rl.General.MaxBitrateKbps)
	}

	// min > max is rejected and changes nothing.
	hi, lo := 9000, 100
	if _, err := a.Set(&config.Patch{General: config.GeneralPatch{MinBitrateKbps: &hi, MaxBitrateKbps: &lo}}); err == nil {
		t.Fatal("invalid set accepted")
	}
	if got := a.cfg.Load().General.MaxBitrateKbps; got != 4200 {
		t.Errorf("invalid set changed in-memory max to %d", got)
	}
}
