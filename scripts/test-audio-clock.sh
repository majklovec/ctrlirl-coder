#!/usr/bin/env bash
# End-to-end audio continuity and delivery-clock regression.
# SINK=srtla additionally requires srtla_rec; UPLINK_IP selects its source IP.
set -euo pipefail
cd "$(dirname "$0")/.."

SINK="${SINK:-srt}"
PORT="${PORT:-19350}"
SRTLA_PORT="${SRTLA_PORT:-19351}"
UPLINK_IP="${UPLINK_IP:-127.0.0.1}"
IS_LIVE="${IS_LIVE:-false}"
BINARY="${BINARY:-./bin/ctrlirl-coder-linux-amd64}"
WORK="$(mktemp -d)"
pids=()
cleanup() {
    for pid in "${pids[@]}"; do kill "$pid" 2>/dev/null || true; done
    if [[ "${KEEP_TMP:-0}" = 1 ]]; then
        echo "Logs/capture: $WORK"
    else
        rm -rf "$WORK"
    fi
}
trap cleanup EXIT
fail() { echo "FAIL: $*" >&2; exit 1; }
for tool in gst-launch-1.0 ffprobe ffmpeg; do
    command -v "$tool" >/dev/null || fail "$tool missing"
done
[[ "$SINK" = srt || "$SINK" = srtla ]] || fail "SINK must be srt or srtla"
[[ "$IS_LIVE" = true || "$IS_LIVE" = false ]] || fail "IS_LIVE must be true or false"
[[ -x "$BINARY" ]] || fail "Build first: make dist-amd64"

cat >"$WORK/config.toml" <<EOF
sink = "$SINK"
[general]
min_bitrate = 300
max_bitrate = 5000
balancer = "fixed"
[srt]
uri = "srt://127.0.0.1:$PORT"
latency = 2000
[srtla]
receiver_host = "127.0.0.1"
receiver_port = $SRTLA_PORT
uplink_ips = ["$UPLINK_IP"]
mode = "enhanced"
[overlay]
enabled = false
EOF
cat >"$WORK/audio.pipeline" <<EOF
videotestsrc is-live=$IS_LIVE pattern=smpte ! video/x-raw,width=1920,height=1080,framerate=30/1 ! videoconvert ! queue ! videoconvert ! video/x-raw,format=I420 ! x264enc speed-preset=superfast tune=zerolatency bitrate=6000 key-int-max=60 name=venc_kbps ! h264parse config-interval=1 ! mux.
audiotestsrc is-live=$IS_LIVE wave=sine freq=440 ! audio/x-raw,rate=48000,channels=2 ! audioconvert ! voaacenc bitrate=128000 ! aacparse ! mux.
mpegtsmux name=mux ! appsink name=appsink
EOF
gst-launch-1.0 -q srtsrc "uri=srt://127.0.0.1:$PORT?mode=listener" \
    ! filesink "location=$WORK/audio.ts" >"$WORK/listener.log" 2>&1 &
listener=$!
pids+=("$listener")
sleep 0.5
kill -0 "$listener" || fail "SRT listener exited"
ss -uln | grep -q ":$PORT " || fail "SRT listener not bound"
if [[ "$SINK" = srtla ]]; then
    command -v srtla_rec >/dev/null || fail "srtla_rec missing"
    srtla_rec --srtla_port "$SRTLA_PORT" --srt_hostname 127.0.0.1 \
        --srt_port "$PORT" --log_level info >"$WORK/receiver.log" 2>&1 &
    pids+=("$!")
    sleep 0.5
    kill -0 "${pids[1]}" || fail "SRTLA receiver exited"
    ss -uln | grep -q ":$SRTLA_PORT " || fail "SRTLA receiver not bound"
fi
timeout --signal=INT --kill-after=5 25 "$BINARY" --config "$WORK/config.toml" \
    --pipeline "$WORK/audio.pipeline" >"$WORK/coder.log" 2>&1 &
coder=$!
pids+=("$coder")
sample() {
    ffprobe -v quiet -select_streams a:0 -show_packets \
        -show_entries packet=pts_time -of csv=p=0 "$WORK/audio.ts" \
        | awk -F, '$1 ~ /^[0-9]+[.][0-9]+$/ {last=$1} END {if (last == "") exit 1; print last}'
}
sleep 10
early="$(sample)" || fail "No audio at first sample"
early_wall="$(date +%s.%N)"
sleep 10
late="$(sample)" || fail "No audio at second sample"
late_wall="$(date +%s.%N)"
set +e
wait "$coder"
rc=$?
set -e
[[ "$rc" = 124 || "$rc" = 0 ]] || fail "Coder exit $rc; see $WORK/coder.log (KEEP_TMP=1)"
kill -INT "$listener" 2>/dev/null || true
wait "$listener" || true
awk -v a="$early" -v b="$late" -v x="$early_wall" -v y="$late_wall" 'BEGIN {
    drift=(y-x)-(b-a)
    printf "media=%.3fs wall=%.3fs drift=%.3fs\n", b-a, y-x, drift
    if (drift < -0.3 || drift > 0.3) exit 1
}' || fail "Audio delivery clock drifts >300ms over 10s"
ffprobe -v quiet -select_streams a:0 -show_packets \
    -show_entries packet=pts_time,duration_time -of csv=p=0 "$WORK/audio.ts" \
    | awk -F, '$1 ~ /^[0-9]+[.][0-9]+$/ {
        if (n && ($1-prev-duration > 0.002 || $1 < prev)) bad=1
        prev=$1; duration=$2; n++
    } END {if (n < 200 || bad) exit 1}' || fail "Audio timestamp discontinuity"
ffmpeg -v info -i "$WORK/audio.ts" -map 0:a:0 \
    -af atrim=start=0.1,silencedetect=noise=-40dB:d=0.01 -f null - >"$WORK/decode.log" 2>&1 \
    || fail "Audio decode failed"
! grep -q silence_start "$WORK/decode.log" || fail "Audio silence >=10ms"
echo "PASS: $SINK live=$IS_LIVE audio continuous, clock within 300ms"
