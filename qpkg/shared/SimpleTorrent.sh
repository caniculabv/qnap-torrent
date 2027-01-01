#!/bin/sh
CONF=/etc/config/qpkg.conf
export QNAP_QPKG="SimpleTorrent"
QPKG_NAME="SimpleTorrent"
QPKG_ROOT=$(/sbin/getcfg "$QPKG_NAME" Install_Path -f "$CONF")
PIDFILE="/var/run/simple-torrent.pid"

case "$1" in
  start)
    ENABLED=$(/sbin/getcfg "$QPKG_NAME" Enable -u -d FALSE -f "$CONF")
    if [ "$ENABLED" != "TRUE" ]; then
        echo "$QPKG_NAME is disabled."
        exit 1
    fi
    if [ -f "$PIDFILE" ]; then
        OLD_PID=$(cat "$PIDFILE" 2>/dev/null)
        if [ -n "$OLD_PID" ] && kill -0 "$OLD_PID" 2>/dev/null; then
            echo "$QPKG_NAME is already running."
            exit 0
        fi
    fi
    if [ -z "$QPKG_ROOT" ] || [ ! -d "$QPKG_ROOT" ]; then
        echo "$QPKG_NAME install path not found."
        exit 1
    fi
    chmod +x "$QPKG_ROOT/simple-torrent"
    /bin/setsid "$QPKG_ROOT/simple-torrent" -config "$QPKG_ROOT/config.json" </dev/null > "$QPKG_ROOT/app.log" 2>&1 &
    echo $! > "$PIDFILE"
    ;;
  stop)
    if [ -f "$PIDFILE" ]; then
        PID=$(cat "$PIDFILE" 2>/dev/null)
        if [ -n "$PID" ] && kill -0 "$PID" 2>/dev/null; then
            kill "$PID" 2>/dev/null || true
            i=0
            while [ "$i" -lt 5 ]; do
                kill -0 "$PID" 2>/dev/null || break
                sleep 1
                i=$((i + 1))
            done
            kill -0 "$PID" 2>/dev/null && kill -9 "$PID" 2>/dev/null || true
        fi
        rm -f "$PIDFILE"
    fi
    killall -9 simple-torrent 2>/dev/null || true
    ;;
  restart)
    "$0" stop
    sleep 1
    "$0" start
    ;;
  *)
    echo "Usage: $0 {start|stop|restart}"
    exit 1
    ;;
esac

exit 0
