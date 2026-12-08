#!/bin/sh
# Started by KUAL. Detach immediately: when KUAL exits it returns to the
# Home screen and kills anything still in its process group.
mkdir -p /mnt/us/extensions/foundation_terminal/logs
LOG=/mnt/us/extensions/foundation_terminal/logs/kual.out
if command -v setsid >/dev/null 2>&1; then
    setsid sh /mnt/us/extensions/foundation_terminal/bin/launch.sh </dev/null >>"$LOG" 2>&1 &
else
    sh /mnt/us/extensions/foundation_terminal/bin/launch.sh </dev/null >>"$LOG" 2>&1 &
fi
exit 0
