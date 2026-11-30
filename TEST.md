# Live OBS/SRTLA visual test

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
