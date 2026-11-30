package compositor

import (
	"context"
	"fmt"
	"testing"
	"time"

	"ctrlirl-coder/internal/gstpull"
)

func TestMuxClockPacing(t *testing.T) {
	for _, live := range []bool{false, true} {
		t.Run(fmt.Sprintf("live=%t", live), func(t *testing.T) {
			cp, err := New(fmt.Sprintf(
				"videotestsrc is-live=%t num-buffers=90 pattern=smpte "+
					"! video/x-raw,width=1920,height=1080,framerate=30/1 "+
					"! videoconvert ! video/x-raw,format=I420 "+
					"! x264enc tune=zerolatency speed-preset=superfast bitrate=5000 name=venc_kbps "+
					"! h264parse ! mpegtsmux name=mux ! appsink name=appsink sync=false "+
					"audiotestsrc is-live=%t num-buffers=141 "+
					"! audio/x-raw,rate=48000,channels=2 "+
					"! audioconvert ! voaacenc bitrate=128000 ! aacparse ! mux.", live, live))
			if err != nil {
				t.Fatal(err)
			}
			p := gstpull.Attach(cp.TapElement(), 0)
			ctx, cancel := context.WithCancel(context.Background())
			done := make(chan struct{})
			started := make(chan struct{})
			t.Cleanup(func() {
				cancel()
				if err := cp.Stop(); err != nil {
					t.Errorf("stop: %v", err)
				}
				<-done
				p.Detach()
			})
			var first, last time.Time
			var firstPTS, lastPTS uint64
			go func() {
				defer close(done)
				<-started
				p.Run(ctx, func(b []byte) (int, error) {
					last = time.Now()
					lastPTS = p.LastPTS()
					if first.IsZero() {
						first, firstPTS = last, lastPTS
					}
					return len(b), nil
				})
			}()
			err = cp.Start()
			close(started)
			if err != nil {
				t.Fatal(err)
			}
			// A bitrate change must not retime already queued mux buffers.
			time.Sleep(time.Second)
			if err := cp.SetBitrate(500_000); err != nil {
				t.Fatal(err)
			}
			select {
			case <-done:
			case <-time.After(10 * time.Second):
				t.Fatal("clock-paced pipeline did not reach EOS")
			}
			if lastPTS < firstPTS || lastPTS-firstPTS < uint64(2800*time.Millisecond) {
				t.Fatalf("media timestamps: first=%d last=%d, want >=2.8s", firstPTS, lastPTS)
			}
			media := time.Duration(lastPTS - firstPTS)
			wall := last.Sub(first)
			drift := wall - media
			if drift < -200*time.Millisecond || drift > 200*time.Millisecond {
				t.Fatalf("media=%v wall=%v drift=%v, want within 200ms", media, wall, drift)
			}
			if p.Dropped() != 0 || p.BytesSent() != p.BytesPulled() {
				t.Fatalf("lost mux bytes: dropped=%d sent=%d pulled=%d",
					p.Dropped(), p.BytesSent(), p.BytesPulled())
			}
		})
	}
}
