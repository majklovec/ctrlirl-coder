#!/usr/bin/env bash
# Diagnose the v4l2src "not-negotiated" fault with and without the
# textoverlay in the graph, straight through gst-launch (no Go binary).
#
# Usage: scripts/diag-overlay-caps.sh [device]     (default /dev/usb_capture)
# Run on the board with the streamer STOPPED (the camera must be free).
set -u
DEV="${1:-/dev/usb_capture}"
TAIL='! mpph265enc zero-copy-pkt=0 qp-max=51 gop=120 name=venc_bps ! h265parse config-interval=-1 ! queue max-size-time=10000000000 max-size-buffers=1000 max-size-bytes=41943040 ! mpegtsmux name=mux ! fakesink'

echo "=== 1. device state ==="
ls -la "$DEV" 2>&1
v4l2-ctl -d "$DEV" --info 2>&1 | head -25
echo "--- MJPG formats the driver offers ---"
v4l2-ctl -d "$DEV" --list-formats-ext 2>&1 | grep -B1 -A4 -i "mjpeg" | head -40

echo
echo "=== 2. USB/UVC kernel state (recent) ==="
dmesg 2>/dev/null | grep -iE "usb|uvc" | tail -30 || echo "(dmesg not readable)"

echo
echo "=== 3. CPU load (while idling) ==="
cat /proc/loadavg

echo
echo "=== 4. pipeline WITHOUT textoverlay (10 s) ==="
timeout 10 gst-launch-1.0 -q v4l2src device="$DEV" ! image/jpeg \
  ! identity name=v_delay signal-handoffs=TRUE ! mppjpegdec ! queue $TAIL \
  2>&1 | grep -viE "^\s*$" | head -15
rc=$?
echo "gst-launch exit: $rc   (124 = survived the full 10 s)"

echo
echo "=== 5. pipeline WITH textoverlay (10 s) ==="
timeout 10 gst-launch-1.0 -q v4l2src device="$DEV" ! image/jpeg \
  ! identity name=v_delay signal-handoffs=TRUE ! mppjpegdec \
  ! textoverlay text='diag' valignment=top halignment=right font-desc="Monospace, 5" name=overlay ! queue \
  $TAIL 2>&1 | grep -viE "^\s*$" | head -15
rc=$?
echo "gst-launch exit: $rc   (124 = survived the full 10 s)"

echo
echo "=== 6. negotiated caps probe, WITH textoverlay (first 3 buffers) ==="
# -v prints every pad's negotiated caps; this shows exactly where the
# chain breaks (or that it does not).
timeout 8 gst-launch-1.0 -v v4l2src device="$DEV" num-buffers=3 ! image/jpeg \
  ! identity name=v_delay signal-handoffs=TRUE ! mppjpegdec \
  ! textoverlay text='diag' name=overlay ! mpph265enc zero-copy-pkt=0 qp-max=51 gop=120 \
  ! h265parse ! mpegtsmux ! fakesink 2>&1 \
  | grep -E "Setting|caps =|not-negotiated|Cannot" | head -40

echo
echo "Done. Send this whole output back."
