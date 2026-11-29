package main

import (
	"slices"
	"testing"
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
}
