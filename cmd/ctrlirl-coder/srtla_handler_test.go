package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"ctrlirl-coder/internal/sinks/srtla"
)

func TestSRTLAHandlerServesSnapshot(t *testing.T) {
	h := srtlaHandler(func() (srtla.Detailed, bool) {
		return srtla.Detailed{
			Mode:    srtla.ModeEnhanced,
			Uplinks: []srtla.UplinkStat{{ID: 1, IP: "10.0.0.2", Established: true, BitrateBps: 1500}},
		}, true
	})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/srtla", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("Content-Type = %q", ct)
	}
	var got srtla.Detailed
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("body %q: %v", rec.Body.String(), err)
	}
	if got.Mode != srtla.ModeEnhanced || len(got.Uplinks) != 1 || got.Uplinks[0].IP != "10.0.0.2" || got.Uplinks[0].BitrateBps != 1500 {
		t.Fatalf("snapshot = %+v", got)
	}
}

func TestSRTLAHandlerWithoutSRTLASink(t *testing.T) {
	h := srtlaHandler(func() (srtla.Detailed, bool) { return srtla.Detailed{}, false })
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/srtla", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
}

func TestSRTLAHandlerRejectsPost(t *testing.T) {
	h := srtlaHandler(func() (srtla.Detailed, bool) { return srtla.Detailed{}, true })
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/srtla", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", rec.Code)
	}
}
