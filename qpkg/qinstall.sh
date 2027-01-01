#!/bin/sh
set -e

CONF="/etc/config/qpkg.conf"
QPKG_NAME="SimpleTorrent"
QPKG_DISPLAY_NAME="QNAP Torrent"
QPKG_VER="2.0.0"
QPKG_AUTHOR="Catalin Dabija"
QPKG_RC_NUM="101"
QPKG_FILE="SimpleTorrent_2.0.0_arm_64.qpkg"
QPKG_SERVICE_PROGRAM="SimpleTorrent.sh"
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"

EXISTING_DIR=$(/sbin/getcfg "$QPKG_NAME" Install_Path -f "$CONF" 2>/dev/null || true)
if [ -n "$EXISTING_DIR" ]; then
    QPKG_DIR="$EXISTING_DIR"
elif [ -d "/share/CACHEDEV1_DATA" ]; then
    QPKG_DIR="/share/CACHEDEV1_DATA/.qpkg/${QPKG_NAME}"
else
    VOL_BASE=$(/sbin/getcfg Public path -f /etc/config/smb.conf 2>/dev/null | sed 's|/Public/*$||')
    [ -z "$VOL_BASE" ] && VOL_BASE="/share/CACHEDEV1_DATA"
    QPKG_DIR="${VOL_BASE}/.qpkg/${QPKG_NAME}"
fi

PRESERVE_DIR="${QPKG_DIR}/.upgrade_preserve"
IS_UPGRADE=0
if [ -d "$QPKG_DIR" ]; then
    IS_UPGRADE=1
fi

if [ "$IS_UPGRADE" -eq 1 ]; then
    if [ -x "${QPKG_DIR}/${QPKG_SERVICE_PROGRAM}" ]; then
        "${QPKG_DIR}/${QPKG_SERVICE_PROGRAM}" stop || true
    fi
    rm -rf "$PRESERVE_DIR"
    mkdir -p "$PRESERVE_DIR"
    for f in config.json state.json rss_rules.json; do
        [ -f "${QPKG_DIR}/${f}" ] && cp -af "${QPKG_DIR}/${f}" "${PRESERVE_DIR}/${f}"
    done
    if [ -d "${QPKG_DIR}/torrents" ]; then
        cp -af "${QPKG_DIR}/torrents" "${PRESERVE_DIR}/torrents"
    fi
fi

mkdir -p "$QPKG_DIR"

if [ -z "$QPKG_SOURCE_FILE" ] || [ -z "$DATA_OFFSET" ] || [ -z "$DATA_SIZE" ]; then
    echo "ERROR: Missing QPKG_SOURCE_FILE, DATA_OFFSET, or DATA_SIZE."
    exit 1
fi

if head -c 1 "$QPKG_SOURCE_FILE" >/dev/null 2>&1 && tail -c +1 "$QPKG_SOURCE_FILE" >/dev/null 2>&1; then
    tail -c +"$((DATA_OFFSET + 1))" "$QPKG_SOURCE_FILE" | head -c "$DATA_SIZE" | tar -xzf - -C "$QPKG_DIR"
else
    dd if="$QPKG_SOURCE_FILE" bs=1 skip="$DATA_OFFSET" count="$DATA_SIZE" 2>/dev/null | tar -xzf - -C "$QPKG_DIR"
fi

chmod 0755 "${QPKG_DIR}/simple-torrent" "${QPKG_DIR}/${QPKG_SERVICE_PROGRAM}"

if [ -d "$PRESERVE_DIR" ]; then
    for f in config.json state.json rss_rules.json; do
        [ -f "${PRESERVE_DIR}/${f}" ] && cp -af "${PRESERVE_DIR}/${f}" "${QPKG_DIR}/${f}"
    done
    if [ -d "${PRESERVE_DIR}/torrents" ]; then
        rm -rf "${QPKG_DIR}/torrents"
        mv "${PRESERVE_DIR}/torrents" "${QPKG_DIR}/torrents"
    fi
    rm -rf "$PRESERVE_DIR"
fi

mkdir -p /home/httpd/RSS/images
for icon in SimpleTorrent.gif SimpleTorrent_80.gif SimpleTorrent_gray.gif; do
    if [ -f "${SCRIPT_DIR}/${icon}" ]; then
        cp -f "${SCRIPT_DIR}/${icon}" "/home/httpd/RSS/images/${icon}"
        chmod 0644 "/home/httpd/RSS/images/${icon}"
    fi
done

/sbin/setcfg "$QPKG_NAME" Name "$QPKG_NAME" -f "$CONF"
/sbin/setcfg "$QPKG_NAME" Display_Name "$QPKG_DISPLAY_NAME" -f "$CONF"
/sbin/setcfg "$QPKG_NAME" Version "$QPKG_VER" -f "$CONF"
/sbin/setcfg "$QPKG_NAME" Author "$QPKG_AUTHOR" -f "$CONF"
/sbin/setcfg "$QPKG_NAME" Date "$(date +%F)" -f "$CONF"
/sbin/setcfg "$QPKG_NAME" QPKG_File "$QPKG_FILE" -f "$CONF"
/sbin/setcfg "$QPKG_NAME" Shell "${QPKG_DIR}/${QPKG_SERVICE_PROGRAM}" -f "$CONF"
/sbin/setcfg "$QPKG_NAME" Install_Path "$QPKG_DIR" -f "$CONF"
/sbin/setcfg "$QPKG_NAME" WebUI "/" -f "$CONF"
/sbin/setcfg "$QPKG_NAME" Web_Port "8094" -f "$CONF"
/sbin/setcfg "$QPKG_NAME" Web_SSL_Port "8095" -f "$CONF"
/sbin/setcfg "$QPKG_NAME" Proxy_Path "/SimpleTorrent" -f "$CONF"
/sbin/setcfg "$QPKG_NAME" Desktop "1" -f "$CONF"
/sbin/setcfg "$QPKG_NAME" Visible "1" -f "$CONF"
/sbin/setcfg "$QPKG_NAME" RC_Number "$QPKG_RC_NUM" -f "$CONF"
/sbin/setcfg "$QPKG_NAME" Enable "TRUE" -f "$CONF"

ln -sf "${QPKG_DIR}/${QPKG_SERVICE_PROGRAM}" "/etc/init.d/${QPKG_SERVICE_PROGRAM}"
ln -sf "../init.d/${QPKG_SERVICE_PROGRAM}" "/etc/rcS.d/QS${QPKG_RC_NUM}${QPKG_NAME}"
ln -sf "../init.d/${QPKG_SERVICE_PROGRAM}" "/etc/rcK.d/QK${QPKG_RC_NUM}${QPKG_NAME}"

cat << EOF > "${QPKG_DIR}/.uninstall.sh"
#!/bin/sh
CONF="/etc/config/qpkg.conf"
QPKG_NAME="${QPKG_NAME}"
QPKG_DIR="${QPKG_DIR}"
[ -x "\${QPKG_DIR}/${QPKG_SERVICE_PROGRAM}" ] && "\${QPKG_DIR}/${QPKG_SERVICE_PROGRAM}" stop || true
rm -f "/etc/init.d/${QPKG_SERVICE_PROGRAM}"
rm -f "/etc/rcS.d/QS${QPKG_RC_NUM}${QPKG_NAME}"
rm -f "/etc/rcK.d/QK${QPKG_RC_NUM}${QPKG_NAME}"
rm -f "/home/httpd/RSS/images/${QPKG_NAME}.gif"
rm -f "/home/httpd/RSS/images/${QPKG_NAME}_80.gif"
rm -f "/home/httpd/RSS/images/${QPKG_NAME}_gray.gif"
/sbin/rmcfg "\$QPKG_NAME" -f "\$CONF" 2>/dev/null || true
exit 0
EOF
chmod 0755 "${QPKG_DIR}/.uninstall.sh"

if [ -x /etc/init.d/thttpd.sh ]; then
    /etc/init.d/thttpd.sh reload >/dev/null 2>&1 || true
fi
if [ -x /sbin/qpkg_service ]; then
    /sbin/qpkg_service reload "$QPKG_NAME" >/dev/null 2>&1 || true
fi

"${QPKG_DIR}/${QPKG_SERVICE_PROGRAM}" start
exit 0
