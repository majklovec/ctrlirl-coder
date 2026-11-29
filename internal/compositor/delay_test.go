package compositor

import (
	"context"
	"testing"
	"time"

	"ctrlirl-coder/internal/gstpull"
)

func TestAVDelayShiftsBufferTimestamp(t *testing.T) {
	for _, tt := range []struct {
		name   string
		source string
		delay  int
		want   time.Duration
	}{
		{"audio", "audiotestsrc num-buffers=1 ! identity name=a_delay", 125, 125 * time.Millisecond},
		{"video", "videotestsrc num-buffers=1 ! identity name=v_delay", -250, 250 * time.Millisecond},
		{"zero", "audiotestsrc num-buffers=1 ! identity name=a_delay", 0, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cp, err := New(tt.source + " ! appsink name=appsink")
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = cp.Stop() })
			if err := cp.SetAVDelay(tt.delay); err != nil {
				t.Fatal(err)
			}
			puller := gstpull.Attach(cp.TapElement(), 1000)
			if err := cp.Start(); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			puller.Run(ctx, func(b []byte) (int, error) { return len(b), nil })
			if got := puller.Frames(); got != 1 {
				t.Fatalf("frames = %d, want 1", got)
			}
			if got := time.Duration(puller.LastPTS()); got != tt.want {
				t.Fatalf("PTS = %v, want %v", got, tt.want)
			}
		})
	}
}
