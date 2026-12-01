package compositor

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-gst/go-gst/pkg/gst"

	"ctrlirl-coder/internal/gstpull"
	"ctrlirl-coder/internal/gstutil"
)

// Opt-in: use only a dedicated v4l2loopback device, never a user's camera.
func TestV4L2Reconnect(t *testing.T) {
	device := os.Getenv("CTRLIRL_TEST_V4L2_DEVICE")
	if device == "" {
		t.Skip("set CTRLIRL_TEST_V4L2_DEVICE to a dedicated v4l2loopback device")
	}
	info, err := exec.Command("v4l2-ctl", "-d", device, "--info").CombinedOutput()
	if err != nil || !bytes.Contains(info, []byte("v4l2 loopback")) {
		t.Fatalf("refusing non-loopback device %s: %v\n%s", device, err, info)
	}
	dir := t.TempDir()
	feedLog, err := os.Create(filepath.Join(dir, "feeder.log"))
	if err != nil {
		t.Fatal(err)
	}
	defer feedLog.Close()
	feeder := exec.Command("ffmpeg", "-nostdin", "-hide_banner", "-loglevel", "error",
		"-progress", "pipe:1", "-stats_period", "0.1",
		"-re", "-f", "lavfi", "-i", "testsrc2=size=320x240:rate=30",
		"-c:v", "mjpeg", "-threads", "1", "-f", "v4l2", device)
	feeder.Stderr = feedLog
	progress, err := feeder.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := feeder.Start(); err != nil {
		t.Fatal(err)
	}
	feedDone := make(chan struct{})
	var feedErr error
	ready := make(chan struct{})
	go func() {
		defer close(feedDone)
		scanner := bufio.NewScanner(progress)
		signalled := false
		for scanner.Scan() {
			if strings.HasPrefix(scanner.Text(), "frame=") && !signalled {
				signalled = true
				close(ready)
			}
		}
		feedErr = errors.Join(scanner.Err(), feeder.Wait())
	}()
	t.Cleanup(func() {
		_ = feeder.Process.Kill()
		<-feedDone
	})
	select {
	case <-ready:
	case <-feedDone:
		t.Fatalf("MJPEG feeder stopped before its first frame: %v", feedErr)
	case <-time.After(3 * time.Second):
		t.Fatal("MJPEG feeder did not produce its first frame")
	}
	if out, err := exec.Command("v4l2-ctl", "-d", device, "-c", "keep_format=1").CombinedOutput(); err != nil {
		t.Fatalf("lock fake camera format: %v\n%s", err, out)
	}
	t.Cleanup(func() {
		out, err := exec.Command("v4l2-ctl", "-d", device, "-c", "keep_format=0").CombinedOutput()
		if err != nil {
			t.Errorf("unlock fake camera format: %v\n%s", err, out)
		}
	})

	alias := filepath.Join(dir, "usb_capture")
	if err := os.Symlink(device, alias); err != nil {
		t.Fatal(err)
	}
	codec := "jpegdec ! queue ! videoconvert ! video/x-raw,format=I420 ! " +
		"x265enc name=venc_kbps tune=zerolatency speed-preset=ultrafast key-int-max=30 " +
		"option-string=pools=1:frame-threads=1"
	if os.Getenv("CTRLIRL_TEST_V4L2_MPP") == "1" {
		codec = "mppjpegdec ! queue ! mpph265enc zero-copy-pkt=0 qp-max=51 gop=120 name=venc_bps"
	} else {
		t.Log("software JPEG/HEVC mode; set CTRLIRL_TEST_V4L2_MPP=1 to require the exact MPP pipeline")
	}
	launch := "v4l2src name=camera device=" + alias + " ! image/jpeg ! " +
		"identity name=v_delay signal-handoffs=TRUE ! " + codec + " ! " +
		"h265parse config-interval=-1 ! queue max-size-time=10000000000 " +
		"max-size-buffers=1000 max-size-bytes=41943040 ! mux. " +
		"mpegtsmux name=mux ! appsink name=appsink"
	cp, err := New(launch)
	if err != nil {
		t.Fatal(err)
	}
	logs := &recoveryLogs{}
	t.Cleanup(func() {
		if t.Failed() {
			t.Logf("pipeline log:\n%s", logs.String())
			data, err := os.ReadFile(feedLog.Name())
			t.Logf("feeder log (%v):\n%s", err, data)
		}
	})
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
		t.Fatalf("start V4L2 pipeline: %v\n%s", err, logs.String())
	}
	var batches atomic.Int64
	var mu sync.Mutex
	var encoded bytes.Buffer
	go func() {
		defer close(done)
		puller.RunUntilCancelled(ctx, func(b []byte) (int, error) {
			mu.Lock()
			encoded.Write(b)
			mu.Unlock()
			batches.Add(1)
			return len(b), nil
		})
	}()
	waitRecovery(t, 3*time.Second, func() bool { return batches.Load() >= 10 })
	for cycle := 1; cycle <= 3; cycle++ {
		failures := strings.Count(logs.String(), "pipeline restart failed")
		if err := os.Remove(alias); err != nil {
			t.Fatal(err)
		}
		// v4l2loopback cannot be physically unplugged while open. Removing
		// the alias, stopping capture and posting its read error reproduces
		// USB error/open failure without force-unloading a live kernel module.
		if err := cp.do(func() error {
			source := cp.pipeline.As().GetByName("camera")
			if err := gstutil.SetStateSafe(source, gst.StateNull); err != nil {
				return err
			}
			source.MessageFull(gst.MessageError, gst.ResourceErrorQuark(), int32(gst.ResourceErrorRead),
				"Simulated USB camera disconnect", "v4l2loopback unplug simulation", "", "", 0)
			return nil
		}); err != nil {
			t.Fatal(err)
		}
		waitRecovery(t, 2*time.Second, func() bool {
			return strings.Count(logs.String(), "pipeline restart failed") >= failures+3
		})
		before := batches.Load()
		mu.Lock()
		encoded.Reset()
		mu.Unlock()
		start := time.Now()
		if err := os.Symlink(device, alias); err != nil {
			t.Fatal(err)
		}
		waitRecovery(t, time.Second, func() bool { return batches.Load() > before })
		t.Logf("cycle %d: fresh encoded TS within %s of device return", cycle, time.Since(start))
		waitRecovery(t, 2*time.Second, func() bool { return batches.Load() >= before+15 })
		mu.Lock()
		data := append([]byte(nil), encoded.Bytes()...)
		mu.Unlock()
		path := filepath.Join(dir, fmt.Sprintf("recovered-%d.ts", cycle))
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
		decoded, err := exec.Command("ffprobe", "-v", "error", "-select_streams", "v:0",
			"-count_frames", "-show_entries", "stream=codec_name,nb_read_frames",
			"-of", "csv=p=0", path).CombinedOutput()
		if err != nil {
			t.Fatalf("recovered stream does not decode as HEVC: %v\n%s\n%s", err, decoded, logs.String())
		}
		decodedStreams := 0
		for _, line := range strings.Split(strings.TrimSpace(string(decoded)), "\n") {
			if strings.TrimSpace(line) == "" {
				continue
			}
			fields := strings.Split(line, ",")
			if len(fields) != 2 || fields[0] != "hevc" {
				t.Fatalf("invalid recovered stream: %q", decoded)
			}
			frames, err := strconv.Atoi(fields[1])
			if err != nil || frames < 5 {
				t.Fatalf("recovered stream decoded fewer than 5 HEVC frames: %q", decoded)
			}
			decodedStreams++
		}
		if decodedStreams == 0 {
			t.Fatal("recovered stream has no decodable HEVC video")
		}
		t.Logf("cycle %d: decoded recovered stream: %s", cycle, bytes.TrimSpace(decoded))
	}
}
