#!/bin/sh
# KUAL starts this the same way it starts KOReader.
# The script is copied off /mnt/us, because that volume is noexec.
if [ "$(dirname "$0")" != "/var/tmp" ]; then
    cp -f "$0" /var/tmp/foundation-launch.sh 2>/dev/null
    chmod 777 /var/tmp/foundation-launch.sh 2>/dev/null
    exec /var/tmp/foundation-launch.sh "$@"
fi

ROOT=${FOUNDATION_ROOT:-/mnt/us/extensions/foundation_terminal}
mkdir -p "$ROOT/logs" "$ROOT/state" "$ROOT/backups"
LOG=$ROOT/logs/launch.log
echo "---- $(date 2>/dev/null) launch $* ----" >> "$LOG"

# Leave KUAL's process group before doing anything else. KUAL kills that
# group when it returns to the Home screen, and a stopped window manager
# then keeps the last status line on the panel forever.
if [ "$FOUNDATION_DETACHED" != "1" ] && [ "$FOUNDATION_TEST" != "1" ]; then
    echo "detaching from KUAL" >> "$LOG"
    export FOUNDATION_DETACHED=1
    trap '' HUP
    if command -v setsid >/dev/null 2>&1; then
        setsid "$0" "$@" </dev/null >>"$LOG" 2>&1 &
    else
        "$0" "$@" </dev/null >>"$LOG" 2>&1 &
    fi
    exit 0
fi
trap '' HUP

cp -f "$ROOT/bin/fbink" /var/tmp/fbink 2>>"$LOG"
cp -f "$ROOT/bin/fbink-legacy" /var/tmp/fbink-legacy 2>>"$LOG"
chmod 777 /var/tmp/fbink /var/tmp/fbink-legacy 2>/dev/null

FBINK=""
for candidate in /var/tmp/fbink /var/tmp/fbink-legacy /mnt/us/koreader/fbink /mnt/us/libkh/bin/fbink "$ROOT/bin/fbink" "$ROOT/bin/fbink-legacy"; do
    if [ -x "$candidate" ] && "$candidate" -h >/dev/null 2>&1; then
        FBINK=$candidate
        break
    fi
done
export FBINK
echo "fbink=$FBINK" >> "$LOG"

say() {
    if [ -n "$FBINK" ]; then
        "$FBINK" -qpm -y -5 "$1" >>"$LOG" 2>&1 && return
    fi
    for bin in /usr/sbin/eips /usr/bin/eips eips; do
        if [ -x "$bin" ] || command -v "$bin" >/dev/null 2>&1; then
            "$bin" 8 8 "FOUNDATION TERMINAL" >/dev/null 2>&1
            "$bin" 8 10 "$1" >/dev/null 2>&1
            return
        fi
    done
}

# Run a painter and give up if it sits there. A stuck refresh is what left
# the panel on DRAWING.
run_short() {
    bin=$1
    shift
    if [ -z "$bin" ]; then
        return 1
    fi
    if [ ! -x "$bin" ] && ! command -v "$bin" >/dev/null 2>&1; then
        return 1
    fi
    "$bin" "$@" >/dev/null 2>&1 &
    pid=$!
    n=0
    while [ "$n" -lt 16 ]; do
        if ! kill -0 "$pid" 2>/dev/null; then
            wait "$pid"
            return $?
        fi
        usleep 250000 2>/dev/null || sleep 1
        n=$((n + 1))
    done
    kill "$pid" 2>/dev/null
    wait "$pid" 2>/dev/null
    return 1
}

# Put a real page on the panel. FBInk first, then the Kindle's eips.
paint() {
    img=$1
    if [ ! -f "$img" ]; then
        return 1
    fi
    for bin in $FBINK /var/tmp/fbink /var/tmp/fbink-legacy /mnt/us/koreader/fbink /mnt/us/libkh/bin/fbink "$ROOT/bin/fbink" "$ROOT/bin/fbink-legacy"; do
        if [ -z "$bin" ]; then
            continue
        fi
        if run_short "$bin" -q -f -W GC16 -i "$img"; then
            echo "paint fbink -i $bin" >> "$LOG"
            return 0
        fi
        if run_short "$bin" -q -g "file=$img" -W GC16; then
            echo "paint fbink -g $bin" >> "$LOG"
            return 0
        fi
        if run_short "$bin" -q -i "$img"; then
            echo "paint fbink plain $bin" >> "$LOG"
            return 0
        fi
    done
    for bin in /usr/sbin/eips /usr/bin/eips eips; do
        if run_short "$bin" -g "$img"; then
            echo "paint eips -g $bin" >> "$LOG"
            return 0
        fi
        if run_short "$bin" -f -g "$img"; then
            echo "paint eips -f -g $bin" >> "$LOG"
            return 0
        fi
    done
    return 1
}

FROM_KUAL=no
if [ "$1" = "--kual" ]; then
    FROM_KUAL=yes
    shift
fi

# What we took down, so we can put the same things back.
PAUSED=0
VOLUMD=0
STOPPED_JOBS=""

load_kindle() {
    say "LOADING KINDLE"
    echo "loading kindle ui" >> "$LOG"
    if [ "$PAUSED" = "1" ]; then
        killall -CONT awesome >/dev/null 2>&1
        PAUSED=0
    fi
    if [ "$VOLUMD" = "1" ]; then
        killall -CONT volumd >/dev/null 2>&1
        VOLUMD=0
    fi
    for job in $STOPPED_JOBS; do
        start "$job" >/dev/null 2>&1
    done
    STOPPED_JOBS=""
    lipc-set-prop com.lab126.pillow disableEnablePillow enable >/dev/null 2>&1
    lipc-set-prop com.lab126.appmgrd start app://com.lab126.booklet.home >/dev/null 2>&1
    rm -f /var/tmp/foundation-terminal /var/tmp/foundation-launch.sh /var/tmp/fbink /var/tmp/fbink-legacy
}
trap load_kindle EXIT INT TERM

if [ "$FROM_KUAL" = "yes" ]; then
    # KOReader waits out the window manager's flash after KUAL closes.
    usleep 2500000 2>/dev/null || sleep 3
fi

# Unload the Kindle chrome. This is the same set KOReader takes down
# so its own screen can stay up, and so the Home screen can come back later.
say "UNLOADING"
echo "unloading kindle ui" >> "$LOG"
if [ "$FOUNDATION_TEST" != "1" ]; then
    lipc-set-prop com.lab126.pillow disableEnablePillow disable >/dev/null 2>&1
    if pidof awesome >/dev/null 2>&1; then
        killall -STOP awesome >/dev/null 2>&1
        PAUSED=1
    fi
    if [ -e /etc/init.d/volumd ] || [ -e /etc/upstart/volumd.conf ]; then
        killall -STOP volumd >/dev/null 2>&1
        VOLUMD=1
    fi
    JOBS="stored webreader kfxreader kfxview todo tmd rcm archive scanner otav3 otaupd"
    if [ -f /etc/upstart/statusbar.conf ]; then
        JOBS="$JOBS statusbar"
    fi
    for job in $JOBS; do
        if [ -f "/etc/upstart/$job.conf" ] || [ -x "/etc/init.d/$job" ]; then
            stop "$job" >/dev/null 2>&1
            STOPPED_JOBS="$STOPPED_JOBS $job"
        fi
    done
fi
echo "paused=$PAUSED volumd=$VOLUMD jobs=$STOPPED_JOBS" >> "$LOG"

if paint "$ROOT/bin/opening.png"; then
    echo "opening plate is up" >> "$LOG"
else
    say "OPENING"
fi

SRC=$ROOT/bin/foundation-terminal
if [ ! -f "$SRC" ]; then
    say "BINARY MISSING"
    echo "binary missing" >> "$LOG"
    sleep 8
    exit 1
fi
chmod 777 "$SRC" 2>/dev/null
# /mnt/us is noexec on current firmware. Copy only in that case.
BIN=$SRC
MOUNTS=${FOUNDATION_MOUNTS:-/proc/mounts}
if awk '$2=="/mnt/us" && $4 ~ /(^|,)noexec(,|$)/ { found=1 } END { exit !found }' "$MOUNTS"; then
    echo "user store is noexec, copying to tmpfs" >> "$LOG"
    say "COPYING"
    if cp -f "$SRC" /var/tmp/foundation-terminal >>"$LOG" 2>&1; then
        chmod 777 /var/tmp/foundation-terminal
        BIN=/var/tmp/foundation-terminal
    else
        say "CANNOT START"
        sleep 8
        exit 1
    fi
fi

export GOMAXPROCS=1
echo "starting $BIN" >> "$LOG"
"$BIN" -device -state "$ROOT/state" >> "$LOG" 2>&1
code=$?
echo "exit $code" >> "$LOG"
if [ "$code" -eq 137 ]; then
    say "OUT OF MEMORY"
    sleep 8
elif [ "$code" -ne 0 ]; then
    say "STOPPED $code"
    sleep 8
fi
exit "$code"
