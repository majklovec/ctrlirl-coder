package balancers

import (
	"testing"

	"ctrlirl-coder/internal/sinks"
)

func TestAdaptiveLocalhostRecoversAfterLossBurst(t *testing.T) {
	p := Params{
		MinBitrate: 300_000, MaxBitrate: 3_000_000,
		SRTLatencyMs: 2000, SRTPktSize: 1316,
	}
	a := NewAdaptive(p)
	current := p.MaxBitrate
	s := sinks.Stats{RTT: 0.068, SendBufferBytes: 1360, SendRateMbps: 3.24}
	for tick := 1; tick <= 60; tick++ {
		s.TimestampMs = uint64(tick * 500)
		s.PacketsSentTotal += 160
		current = a.Next(current, s, p)
	}
	// Replay the user's isolated SRTLA loss/retransmit burst, then a fully
	// drained send buffer and unchanged cumulative loss counters.
	s.PktSndLossTotal = 281
	s.PktRetransTotal = 281
	s.TimestampMs += 500
	s.PacketsSentTotal += 600
	current = a.Next(current, s, p)
	if current >= p.MaxBitrate {
		t.Fatal("loss burst must reduce bitrate")
	}
	for tick := 0; tick < 240; tick++ {
		s.TimestampMs += 500
		s.PacketsSentTotal += 160
		current = a.Next(current, s, p)
		if current == p.MinBitrate {
			t.Fatalf("isolated loss burst collapsed healthy localhost link to %d bps at recovery tick %d", current, tick)
		}
	}
	if current != p.MaxBitrate {
		t.Fatalf("healthy localhost link failed to recover: got %d bps, want %d", current, p.MaxBitrate)
	}
}

func TestAdaptiveCapturedSRTLALossBurst(t *testing.T) {
	p := Params{
		MinBitrate: 300_000, MaxBitrate: 3_000_000,
		SRTLatencyMs: 2000, SRTPktSize: 1316,
	}
	a := NewAdaptive(p)
	s := sinks.Stats{RTT: 0.068, SendBufferBytes: 1360, SendRateMbps: 3.24}
	current := p.MaxBitrate
	for tick := 0; tick < 100; tick++ {
		s.TimestampMs += 500
		current = a.Next(current, s, p)
	}
	samples := []struct {
		rtt     float64
		buffer  int
		retrans int64
	}{
		{0.068, 25602, 0},
		{0.068, 121361, 0},
		{0.076, 80077, 281},
		{0.098, 48932, 281},
		{0.093, 30134, 281},
		{0.085, 18741, 281},
		{0.078, 11861, 281},
		{0.062, 7715, 281},
		{0.083, 5182, 281},
		{0.068, 3679, 281},
		{0.083, 2730, 281},
		{0.082, 2206, 281},
		{0.086, 1813, 281},
		{0.084, 1609, 281},
		{0.060, 1465, 281},
		{0.080, 1409, 281},
		{0.086, 1354, 281},
		{0.067, 1322, 281},
		{0.081, 1277, 281},
		{0.066, 1277, 281},
		{0.088, 1273, 281},
		{0.071, 1274, 281},
		{0.079, 1272, 281},
		{0.100, 1282, 281},
		{0.107, 1271, 281},
		{0.097, 1295, 281},
		{0.069, 1279, 281},
		{0.075, 1275, 281},
		{0.056, 1267, 281},
		{0.087, 1265, 281},
		{0.091, 1257, 281},
		{0.072, 1266, 281},
		{0.087, 1243, 281},
		{0.070, 1232, 281},
		{0.088, 1217, 281},
		{0.076, 1231, 281},
		{0.068, 1236, 281},
	}
	for tick, sample := range samples {
		s.TimestampMs += 500
		s.RTT = sample.rtt
		s.SendBufferBytes = sample.buffer
		s.PktRetransTotal = sample.retrans
		s.PktSndLossTotal = sample.retrans
		current = a.Next(current, s, p)
		if current < 2_600_000 {
			t.Fatalf("captured loss burst caused repeated decreases at tick %d: got %d bps", tick, current)
		}
	}
}

func TestAdaptiveSubMillisecondRTTRecovery(t *testing.T) {
	p := Params{
		MinBitrate: 300_000, MaxBitrate: 1_000_000,
		SRTLatencyMs: 2000, SRTPktSize: 1316,
	}
	a := NewAdaptive(p)
	s := sinks.Stats{RTT: 0.068, SendBufferBytes: 1360, SendRateMbps: 3.24}
	current := p.MaxBitrate
	for tick := 0; tick < 60; tick++ {
		s.TimestampMs += 500
		current = a.Next(current, s, p)
	}
	p.MaxBitrate = 3_000_000
	for tick := 0; tick < 120; tick++ {
		s.TimestampMs += 500
		current = a.Next(current, s, p)
	}
	if current != p.MaxBitrate {
		t.Fatalf("stable 0.068 ms RTT failed to increase bitrate: got %d, want %d", current, p.MaxBitrate)
	}
}

func TestAdaptiveSustainedCongestion(t *testing.T) {
	for _, cause := range []string{"loss", "retransmission", "rtt", "buffer"} {
		t.Run(cause, func(t *testing.T) {
			p := Params{
				MinBitrate: 300_000, MaxBitrate: 3_000_000,
				SRTLatencyMs: 2000, SRTPktSize: 1316,
			}
			a := NewAdaptive(p)
			s := sinks.Stats{RTT: 0.068, SendBufferBytes: 1360, SendRateMbps: 3.24}
			current := a.Next(p.MaxBitrate, s, p)
			for tick := 0; tick < 20; tick++ {
				s.TimestampMs += 500
				switch cause {
				case "loss":
					s.PktSndLossTotal += 10
				case "retransmission":
					s.PktRetransTotal += 10
				case "rtt":
					s.RTT = 800
				case "buffer":
					s.SendBufferBytes = 1_000_000
				}
				current = a.Next(current, s, p)
			}
			if current != p.MinBitrate {
				t.Fatalf("sustained %s failed to reduce to minimum: got %d, want %d", cause, current, p.MinBitrate)
			}
		})
	}
}
