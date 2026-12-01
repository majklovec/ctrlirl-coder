# Live OBS/SRTLA visual test

## Capture-device reconnect regression

Portable tests inject a real streaming error after initial encoded output and
require encoding to resume within one second. They also exercise repeated
V4L2 device-open failures and appsink EOS/reset/cancellation:

```sh
go test ./internal/compositor -run '^TestSource' -count=1 -v
go test ./internal/gstpull -run '^TestContinuousPull' -count=1 -v
```

The opt-in integration test needs `v4l2loopback`, `v4l2-ctl`, FFmpeg/FFprobe
and GStreamer JPEG/HEVC plugins. Create a **dedicated, unused** loopback
device; do not point this test at a real camera or another application's
virtual camera. Module loading requires root:

```sh
sudo modprobe v4l2loopback devices=1 video_nr=63 \
  card_label=ctrlirl-reconnect exclusive_caps=0
CTRLIRL_TEST_V4L2_DEVICE=/dev/video63 \
  go test ./internal/compositor -run '^TestV4L2Reconnect$' -count=1 -v
```

Choose another unused number if `/dev/video63` exists. If the module is already
loaded, its load-time parameters do not create an additional device: use the
system's v4l2loopback tooling to allocate a separate device instead.

The test starts its own MJPEG feeder and uses a temporary `usb_capture`
symlink, leaving `/dev/usb_capture` untouched. Since v4l2loopback cannot be
physically removed while open, disconnect simulation removes that symlink,
stops capture and posts a GStreamer resource-read error from the V4L2 source.
Subsequent retries exercise real V4L2 open failures until the symlink returns.
Each of three cycles requires fresh TS output within one second of device
return and at least five decoded HEVC frames. Feeder and temporary files are
cleaned automatically; remove the dedicated loopback device afterward using
the system's tooling (unload the module only if nothing else uses it).

Default mode explicitly uses `jpegdec`/`x265enc` on non-Rockchip hosts.
To require the reported hardware pipeline on a Rockchip machine:

```sh
CTRLIRL_TEST_V4L2_DEVICE=/dev/video63 CTRLIRL_TEST_V4L2_MPP=1 \
  go test ./internal/compositor -run '^TestV4L2Reconnect$' -count=1 -v
```

MPP mode uses `image/jpeg ! identity name=v_delay signal-handoffs=TRUE !
mppjpegdec ! queue ! mpph265enc zero-copy-pkt=0 qp-max=51 gop=120
name=venc_bps ! h265parse config-interval=-1` followed by the reported
10-second/1000-buffer/40-MiB queue, mux and appsink. It fails rather than
substituting codecs if MPP plugins/hardware are missing. Loopback simulation
does not certify physical USB hotplug or Rockchip drivers on an x86 host.

## Audio clock regression

```sh
make test-audio-clock
SINK=srtla UPLINK_IP=127.0.0.1 make test-audio-clock
IS_LIVE=true make test-audio-clock
```

Requires GStreamer tools and FFmpeg; SRTLA mode also requires `srtla_rec`.
The 25-second test streams 1080p30 SMPTE video plus a 440 Hz AAC tone at a
5000 kbit/s video target. It checks audio timestamp continuity, no decoded
silence of 10 ms or longer (excluding the first 100 ms of AAC priming), and
media-clock drift within 300 ms over a 10-second steady-state window.
`KEEP_TMP=1` retains logs and the TS capture.
The Go `TestMuxClockPacing` test also checks finite live/non-live sources,
an encoder bitrate change, and forced clock synchronization when the
template requests `appsink sync=false`.

## Interactive visual test

The interactive test starts two switchable scenes and streams them to an OBS
SRTLA input:

- Scene `a`: solid red `video` layer with 440 Hz sine audio.
- Scene `b`: solid blue `video` layer with 660 Hz sine audio.
- Both scenes add a movable browser layer and a transparent `testcode` overlay
  with UTC timestamp, frame counter, 1 Hz blink marker, and QR payload.

Start an OBS SRTLA input listening on `127.0.0.1:5000`, then run:

```sh
bun scripts/test-obs-interactive-srtla.ts
```

Press Space to switch scenes, arrow keys to move browser layer, PgUp/PgDn to
rotate it, `r` to reset, and `q` to stop. Scan the lower-right QR code to read
`CTRLIRL|<UTC timestamp>|f=<frame number>`.

The source URI format `testsrc://red?freq=440` or
`testsrc://blue?freq=660` is test-harness-only. QR encoder and overlay tests:

```sh
go test ./internal/layer/testcode ./internal/layer/video
```
