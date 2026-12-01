package compositor

import (
	"bytes"
	"context"
	"log/slog"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-gst/go-gst/pkg/gst"

	"ctrlirl-coder/internal/gstpull"
	"ctrlirl-coder/internal/gstutil"
)

type recoveryLogs struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (l *recoveryLogs) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.buf.Write(p)
}

func (l *recoveryLogs) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.buf.String()
}

func waitRecovery(t *testing.T, timeout time.Duration, condition func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if condition() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("source recovery condition not met before deadline")
}

// softBackoff: first soft failure waits 500 ms (one extra base interval over
// the default 250 ms), then doubles, capped at softBackoffMax.
func TestSoftBackoffGrowsAndCaps(t *testing.T) {
	if got := softBackoff(1); got != 500*time.Millisecond {
		t.Errorf("softBackoff(1) = %v, want 500ms", got)
	}
	if got := softBackoff(2); got != time.Second {
		t.Errorf("softBackoff(2) = %v, want 1s", got)
	}
	if got := softBackoff(3); got != 2*time.Second {
		t.Errorf("softBackoff(3) = %v, want 2s", got)
	}
	for n := 10; n <= 100; n++ {
		if got := softBackoff(n); got != softBackoffMax {
			t.Fatalf("softBackoff(%d) = %v, want cap %v", n, got, softBackoffMax)
		}
	}
}

func TestSourceRecoveryResumesEncoding(t *testing.T) {
	reconnectableFactories["videotestsrc"] = true
	defer delete(reconnectableFactories, "videotestsrc")
	cp, err := New("videotestsrc name=camera is-live=true ! " +
		"video/x-raw,width=64,height=64,framerate=30/1 ! identity name=disconnect error-after=10 ! " +
		"x264enc name=venc_kbps tune=zerolatency ! h264parse ! mpegtsmux name=mux ! appsink name=appsink")
	if err != nil {
		t.Fatal(err)
	}
	logs := &recoveryLogs{}
	cp.SetBusLog(slog.New(slog.NewTextHandler(logs, nil)))
	ctx, cancel := context.WithCancel(context.Background())
	puller := gstpull.Attach(cp.TapElement(), 0)
	done := make(chan struct{})
	t.Cleanup(func() {
		cancel()
		_ = cp.Stop()
		<-done
		puller.Detach()
	})
	if err := cp.Start(); err != nil {
		close(done)
		t.Fatal(err)
	}
	var batches atomic.Int64
	go func() {
		defer close(done)
		puller.RunUntilCancelled(ctx, func(b []byte) (int, error) {
			batches.Add(1)
			return len(b), nil
		})
	}()
	waitRecovery(t, 2*time.Second, func() bool {
		return strings.Contains(logs.String(), "capture failed")
	})
	if batches.Load() == 0 {
		t.Fatal("source failed without initial encoded output")
	}
	// Replug: remove the injected streaming fault, then require fresh encoded
	// output rather than merely a successful GStreamer state-change call.
	if err := cp.do(func() error {
		return gstutil.SetNumericProperty(cp.pipeline.As().GetByName("disconnect"), "error-after", -1)
	}); err != nil {
		t.Fatal(err)
	}
	before := batches.Load()
	start := time.Now()
	waitRecovery(t, time.Second, func() bool { return batches.Load() > before+3 })
	t.Logf("encoded output resumed in %s", time.Since(start))
}

func TestSourceRetriesWhileDeviceAbsent(t *testing.T) {
	device := filepath.Join(t.TempDir(), "absent-camera")
	cp, err := New("v4l2src name=camera device=" + device + " ! fakesink")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cp.Stop() })
	logs := &recoveryLogs{}
	cp.busDrainStop = cp.startBusDrain(slog.New(slog.NewTextHandler(logs, nil)))
	cp.started.Store(true)
	// Exercise actual V4L2 device-open failures on the bus, not synthetic
	// retry callbacks. No camera exists yet, as during an unplug interval.
	err = cp.do(func() error { return cp.pipeline.SetState(gst.StatePlaying) })
	if err == nil {
		t.Fatal("missing camera unexpectedly opened")
	}
	waitRecovery(t, 2*time.Second, func() bool {
		return strings.Count(logs.String(), "pipeline restart failed") >= 3
	})
	if err := cp.Stop(); err != nil {
		t.Fatal(err)
	}
	before := logs.String()
	time.Sleep(2 * sourceRetryInterval)
	if logs.String() != before {
		t.Fatal("recovery continued after Stop")
	}
}

func TestSourceRecoveryIgnoresUnrelatedErrors(t *testing.T) {
	cp, err := New("videotestsrc name=camera ! fakesink")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cp.Stop() })
	cp.onSourceError(cp.pipeline.As().GetByName("camera"))
	select {
	case <-cp.sourceErrors:
		t.Fatal("non-device source scheduled recovery")
	default:
	}
}
