#!/bin/sh
QPKG_VER=$(grep "^QPKG_VER=" "$(dirname "$0")/qpkg_src/qpkg.cfg" | head -n 1 | cut -d= -f2 | tr -d "\"'\r")
set -e

ROOT_DIR="$(cd "$(dirname "$0")" && pwd)"
QPKG_SRC="$ROOT_DIR/qpkg_src"

mkdir -p "$QPKG_SRC/shared" "$QPKG_SRC/icons" "$QPKG_SRC/arm_64"
cp "$ROOT_DIR/qpkg/shared/SimpleTorrent.sh" "$QPKG_SRC/shared/SimpleTorrent.sh"
chmod 0755 "$QPKG_SRC/shared/SimpleTorrent.sh"
cp "$ROOT_DIR/qpkg/icons/SimpleTorrent.gif" \
   "$ROOT_DIR/qpkg/icons/SimpleTorrent_80.gif" \
   "$ROOT_DIR/qpkg/icons/SimpleTorrent_gray.gif" \
   "$QPKG_SRC/icons/"

GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -ldflags="-s -w" -o "$QPKG_SRC/arm_64/simple-torrent" "$ROOT_DIR"
chmod 0755 "$QPKG_SRC/arm_64/simple-torrent"

if command -v docker >/dev/null 2>&1; then
    docker run --rm -v "$QPKG_SRC:/work" ubuntu:22.04 sh -c '
        set -e
        apt-get update -qq && apt-get install -y -qq build-essential git tar gzip bsdmainutils rsync >/dev/null
        git clone --depth 1 https://github.com/qnap-dev/QDK.git /tmp/QDK
        make -C /tmp/QDK/src
        cp /tmp/QDK/src/qpkg_encrypt /bin/qpkg_encrypt
        cp -r /tmp/QDK/shared /usr/share/QDK
        mkdir -p /etc/config
        printf "QDK_VERSION=2.5.4\nQDK_PATH=/usr/share/QDK\n" > /etc/config/qdk.conf
        cd /work && /usr/share/QDK/bin/qbuild --build-arch arm_64
    '
else
    if [ ! -x $HOME/.qdk/shared/bin/qbuild_macos ]; then
        echo "Error: $HOME/.qdk/shared/bin/qbuild_macos not found (clone qnap-dev/QDK into $HOME/.qdk first)." >&2
        exit 1
    fi
    cd "$QPKG_SRC"
    rm -rf build
    COPYFILE_DISABLE=1 PATH="$ROOT_DIR/tools:$HOME/.qdk/shared/bin:/opt/local/bin:/opt/homebrew/bin:$PATH" \
        QDK_PATH="$HOME/.qdk/shared" \
        QDK_MD5SUM_APP="$HOME/.qdk/shared/bin/md5sum" \
        $HOME/.qdk/shared/bin/qbuild_macos --build-arch arm_64
fi

cp "$QPKG_SRC/build/SimpleTorrent_${QPKG_VER}_arm_64.qpkg" "$ROOT_DIR/SimpleTorrent_${QPKG_VER}_arm_64.qpkg"
ls -lh "$ROOT_DIR/SimpleTorrent_${QPKG_VER}_arm_64.qpkg"
