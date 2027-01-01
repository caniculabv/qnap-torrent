import gzip
import io
import os
import subprocess
import sys
import tarfile
from pathlib import Path

APP_NAME = "SimpleTorrent"
APP_DISPLAY_NAME = "QNAP Torrent"
APP_VER = "2.0.0"
APP_ARCH = "arm_64"
ROOT = Path(__file__).resolve().parent
QPKG_DIR = ROOT / "qpkg"
ICON_DIR = QPKG_DIR / "icons"
BUILD_DIR = ROOT / "build"
QPKG_ENCRYPT = ROOT / "tools" / "qpkg_encrypt"
OUT_FILE = ROOT / f"{APP_NAME}_{APP_VER}_{APP_ARCH}.qpkg"
SRC_ICON = Path.home() / "Downloads/SimpleTorrentAndroid/app/src/main/res/drawable-night-nodpi/ic_launcher_fg.png"

ICONS = [
    ("SimpleTorrent.gif", 64, False),
    ("SimpleTorrent_80.gif", 80, False),
    ("SimpleTorrent_gray.gif", 64, True),
]


def generate_icons() -> None:
    ICON_DIR.mkdir(parents=True, exist_ok=True)
    if not SRC_ICON.exists():
        raise FileNotFoundError(f"Source icon not found: {SRC_ICON}")

    try:
        from PIL import Image, ImageDraw
    except ImportError:
        swift_code = f'''
import AppKit
let srcURL = URL(fileURLWithPath: "{SRC_ICON}")
guard let src = NSImage(contentsOf: srcURL),
      let tiff = src.tiffRepresentation,
      let rep = NSBitmapImageRep(data: tiff) else {{ exit(1) }}
let w = Double(rep.pixelsWide)
let h = Double(rep.pixelsHigh)
let cw = w * 72.0 / 108.0
let ch = h * 72.0 / 108.0
let cropRect = NSRect(x: (w - cw) / 2.0, y: (h - ch) / 2.0, width: cw, height: ch)
let specs: [(String, Int, Bool)] = [
    ("{ICON_DIR / 'SimpleTorrent.gif'}", 64, false),
    ("{ICON_DIR / 'SimpleTorrent_80.gif'}", 80, false),
    ("{ICON_DIR / 'SimpleTorrent_gray.gif'}", 64, true),
]
for (path, size, isGray) in specs {{
    let img = NSBitmapImageRep(
        bitmapDataPlanes: nil,
        pixelsWide: size,
        pixelsHigh: size,
        bitsPerSample: 8,
        samplesPerPixel: 4,
        hasAlpha: true,
        isPlanar: false,
        colorSpaceName: .deviceRGB,
        bytesPerRow: 0,
        bitsPerPixel: 0
    )!
    NSGraphicsContext.saveGraphicsState()
    NSGraphicsContext.current = NSGraphicsContext(bitmapImageRep: img)
    let rect = NSRect(x: 0, y: 0, width: size, height: size)
    let r = CGFloat(Double(size) * 0.18)
    let clip = NSBezierPath(roundedRect: rect, xRadius: r, yRadius: r)
    clip.addClip()
    NSColor(calibratedRed: 0.08, green: 0.11, blue: 0.16, alpha: 1.0).setFill()
    rect.fill()
    src.draw(in: rect, from: cropRect, operation: .sourceOver, fraction: 1.0)
    NSGraphicsContext.restoreGraphicsState()
    let outRep: NSBitmapImageRep
    if isGray, let ci = CIImage(bitmapImageRep: img),
       let filter = CIFilter(name: "CIColorControls") {{
        filter.setValue(ci, forKey: kCIInputImageKey)
        filter.setValue(0.0, forKey: kCIInputSaturationKey)
        let ctx = CIContext()
        let cg = ctx.createCGImage(filter.outputImage!, from: ci.extent)!
        outRep = NSBitmapImageRep(cgImage: cg)
    }} else {{
        outRep = img
    }}
    let gifData = outRep.representation(using: .gif, properties: [:])!
    try gifData.write(to: URL(fileURLWithPath: path))
}}
'''
        subprocess.run(["swift", "-"], input=swift_code, text=True, check=True)
        return

    src = Image.open(SRC_ICON).convert("RGBA")
    w, h = src.size
    cw = round(w * 72 / 108)
    ch = round(h * 72 / 108)
    left = (w - cw) // 2
    top = (h - ch) // 2
    cropped = src.crop((left, top, left + cw, top + ch))

    for filename, size, grayscale in ICONS:
        bg = Image.new("RGBA", (size, size), (20, 28, 41, 255))
        fg = cropped.resize((size, size), Image.Resampling.LANCZOS)
        bg.alpha_composite(fg)

        mask = Image.new("L", (size, size), 0)
        draw = ImageDraw.Draw(mask)
        radius = max(1, round(size * 0.18))
        draw.rounded_rectangle((0, 0, size - 1, size - 1), radius=radius, fill=255)

        out = Image.new("RGBA", (size, size), (0, 0, 0, 0))
        out.paste(bg, (0, 0), mask)
        if grayscale:
            luma = out.convert("L")
            alpha = out.split()[3]
            out = Image.merge("RGBA", (luma, luma, luma, alpha))
        pal = out.convert("RGB").quantize(colors=255)
        alpha_mask = out.split()[3].point(lambda a: 255 if a < 128 else 0)
        pal.paste(255, alpha_mask)
        pal.save(ICON_DIR / filename, format="GIF", transparency=255, optimize=True)


def build_go_binary() -> Path:
    BUILD_DIR.mkdir(parents=True, exist_ok=True)
    bin_path = BUILD_DIR / "simple-torrent"
    env = os.environ.copy()
    env.update({"GOOS": "linux", "GOARCH": "arm64", "CGO_ENABLED": "0"})
    subprocess.run(
        ["go", "build", "-ldflags=-s -w", "-o", str(bin_path), "."],
        cwd=ROOT,
        env=env,
        check=True,
    )
    return bin_path


def make_tar_gz(entries: list[tuple[str, Path, int]]) -> bytes:
    buf = io.BytesIO()
    with gzip.GzipFile(fileobj=buf, mode="wb", mtime=0) as gz:
        with tarfile.open(fileobj=gz, mode="w", format=tarfile.GNU_FORMAT) as tf:
            for arcname, path, mode in entries:
                if arcname.startswith("._") or "/._" in arcname:
                    continue
                data = path.read_bytes()
                ti = tarfile.TarInfo(name=arcname)
                ti.size = len(data)
                ti.mode = mode
                ti.uid = 0
                ti.gid = 0
                ti.uname = "root"
                ti.gname = "root"
                ti.mtime = 0
                tf.addfile(ti, io.BytesIO(data))
    return buf.getvalue()


CONTROL_TAR_SIZE = 20480
MAX_CONTROL_TGZ_SIZE = 19456


def make_control_tar(control_tgz: bytes) -> bytes:
    if len(control_tgz) > MAX_CONTROL_TGZ_SIZE:
        raise ValueError(
            f"control.tar.gz too large: {len(control_tgz)} bytes (max {MAX_CONTROL_TGZ_SIZE})"
        )
    buf = io.BytesIO()
    with tarfile.open(fileobj=buf, mode="w", format=tarfile.GNU_FORMAT) as tf:
        ti = tarfile.TarInfo(name="control.tar.gz")
        ti.size = len(control_tgz)
        ti.mode = 0o644
        ti.uid = 0
        ti.gid = 0
        ti.uname = "root"
        ti.gname = "root"
        ti.mtime = 0
        tf.addfile(ti, io.BytesIO(control_tgz))
    raw = buf.getvalue()
    if len(raw) > CONTROL_TAR_SIZE:
        raise ValueError(
            f"control.tar exceeds {CONTROL_TAR_SIZE} bytes: {len(raw)}"
        )
    return raw.ljust(CONTROL_TAR_SIZE, b"\x00")


def render_header(script_len: int, data_len: int) -> bytes:
    blocks = (data_len + 1023) // 1024
    extract_dir = f"$QPKG_INSTALL_PATH/.tmp-{APP_NAME}"
    prefix = "QTS"
    wrong_arch_msg = (
        f"[{prefix}] Failed to install {APP_DISPLAY_NAME} {APP_VER}. "
        "Installation package is incompatible. Use the correct package."
    )
    log_tool = "/sbin/log_tool -t2 -uSystem -p127.0.0.1 -mlocalhost -a"
    header = (
        "#!/bin/sh\n"
        "find_base(){\n"
        "HDD_MOUNT=`/sbin/getcfg Public path -f /etc/config/smb.conf`\n"
        f'local log_tool="{log_tool}"\n'
        "\n"
        'if [ -e "$HDD_MOUNT" ]; then\n'
        '\tif [ -z "$QINSTALL_PATH" ]; then\n'
        '\t\tBASE_GROUP="/share/HDA_DATA /share/HDB_DATA /share/HDC_DATA /share/HDD_DATA /share/HDE_DATA /share/HDF_DATA /share/HDG_DATA /share/HDH_DATA /share/HDI_DATA /share/HDJ_DATA /share/HDK_DATA /share/HDL_DATA /share/MD0_DATA /share/MD1_DATA /share/MD2_DATA /share/MD3_DATA"\n'
        "\t\tpublicdir=`/sbin/getcfg Public path -f /etc/config/smb.conf`\n"
        "\t\tif [ ! -z $publicdir ] && [ -d $publicdir ];then\n"
        '\t\t\tpublicdirp1=`/bin/echo $publicdir | /bin/cut -d "/" -f 2`\n'
        '\t\t\tpublicdirp2=`/bin/echo $publicdir | /bin/cut -d "/" -f 3`\n'
        '\t\t\tpublicdirp3=`/bin/echo $publicdir | /bin/cut -d "/" -f 4`\n'
        "\t\t\tif [ ! -z $publicdirp1 ] && [ ! -z $publicdirp2 ] && [ ! -z $publicdirp3 ]; then\n"
        '\t\t\t\t[ -d "/${publicdirp1}/${publicdirp2}/Public" ] && QPKG_BASE="/${publicdirp1}/${publicdirp2}"\n'
        "\t\t\tfi\n"
        "\t\tfi\n"
        "\n"
        "\t\t# Determine BASE installation location by checking where the Public folder is.\n"
        "\t\tif [ -z $QPKG_BASE ]; then\n"
        "\t\t\tfor datadirtest in $BASE_GROUP; do\n"
        '\t\t\t\t[ -d $datadirtest/Public ] && QPKG_BASE="/${publicdirp1}/${publicdirp2}"\n'
        "\t\t\tdone\n"
        "\t\tfi\n"
        "\t\tif [ -z $QPKG_BASE ] ; then\n"
        '\t\t\techo "The Public share not found."\n'
        "\t\t\treturn 1\n"
        "\t\tfi\n"
        '\t\tQPKG_INSTALL_PATH="${QPKG_BASE}/.qpkg"\n'
        '\t\tQPKG_DIR="${QPKG_INSTALL_PATH}/${QPKG_NAME}"\n'
        "\telse\n"
        '\t\tif [ -e "$QINSTALL_PATH" ]; then\n'
        '\t\t\tQPKG_INSTALL_PATH="${QINSTALL_PATH}"\n'
        '\t\t\tQPKG_DIR="${QINSTALL_PATH}/${QPKG_NAME}"\n'
        "\t\telse\n"
        '\t\t\tif [ -x "/usr/local/sbin/notify" ]; then\n'
        f'\t\t\t\t/usr/local/sbin/notify send -A A039 -C C001 -M 50 -l error -t 3 "[{{0}}] {{1}} install failed due to QTS application install volume not found." "{prefix}" "{APP_DISPLAY_NAME}"\n'
        "\t\t\t\techo -1 > /tmp/update_process && exit 1\n"
        "\t\t\telse\n"
        f'\t\t\t\t{log_tool} "[{prefix}] Failed to install {APP_DISPLAY_NAME}. The selected installation volume is missing."\n'
        "\t\t\tfi\n"
        "\t\t\techo -1 > /tmp/update_process && exit 1\n"
        "\t\tfi\n"
        "\tfi\n"
        "\treturn 0\n"
        "else\n"
        '\tif [ 0 = 1 ] && [ -d "/mnt/HDA_ROOT/update_pkg" ]; then\n'
        '\t\tQPKG_INSTALL_PATH="/mnt/HDA_ROOT/update_pkg"\n'
        f'\t\tQPKG_DIR="${{QPKG_INSTALL_PATH}}/{APP_NAME}"\n'
        f'\t\t_EXTRACT_DIR="/tmp/{APP_NAME}"\n'
        "\telse\n"
        '\t\tif [ -x "/usr/local/sbin/notify" ]; then\n'
        f'\t\t\t/usr/local/sbin/notify send -A A039 -C C001 -M 50 -l error -t 3 "[{{0}}] {{1}} install failed due to QTS application install volume not found." "{prefix}" "{APP_DISPLAY_NAME}"\n'
        "\t\t\techo -1 > /tmp/update_process && exit 1\n"
        "\t\telse\n"
        f'\t\t\t{log_tool} "[{prefix}] Failed to install {APP_DISPLAY_NAME}. The selected installation volume is missing."\n'
        "\t\tfi\n"
        "\t\techo -1 > /tmp/update_process && exit 1\n"
        "\tfi\n"
        "fi\n"
        "}\n"
        "wrong_arch(){\n"
        '\tif [ -x "/usr/local/sbin/notify" ]; then\n'
        f'\t\t/usr/local/sbin/notify send -A A039 -C C001 -M 51 -l error -t 3 "[{{0}}] {{1}} {{2}} install failed due to the platform is incompatible. Please use correct package for installation." "{prefix}" "{APP_DISPLAY_NAME}" "{APP_VER}"\n'
        "\t\techo -1 > /tmp/update_process && exit 1\n"
        "\telse\n"
        f'\t\tlocal wrong_arch_msg="{wrong_arch_msg}"\n'
        '\t\techo "Installation Abort." && echo "$wrong_arch_msg"\n'
        f'\t\t{log_tool} "{wrong_arch_msg}"\n'
        "\t\techo -1 > /tmp/update_process && exit 1\n"
        "\tfi\n"
        "}\n"
        "arch_ok(){\n"
        "\tlocal cpu_arch=$(/bin/uname -m)\n"
        '\tlocal reject_platform=$(/sbin/getcfg "" Platform -f /etc/platform.conf)\n'
        '\tif [ $(/usr/bin/expr match "$reject_platform" "") == 0 ]; then\n'
        '\t\t[ $(/usr/bin/expr match "$cpu_arch" "aarch64") -ne 0 ] || return 1\n'
        "\telse\n"
        "\t\treturn 1\n"
        "\tfi\n"
        "}\n"
        '/bin/echo "Install QNAP package on TS-NAS..."\n'
        '/bin/grep "/mnt/HDA_ROOT" /proc/mounts >/dev/null 2>&1 || exit 1\n'
        "arch_ok || wrong_arch\n"
        "find_base\n"
        f'_EXTRACT_DIR="{extract_dir}"\n'
        "/bin/mkdir -p $_EXTRACT_DIR || exit 1\n"
        f"script_len={script_len}\n"
        '/bin/dd if="${0}" bs=$script_len skip=1 | /bin/tar -xO | /bin/tar -xzv -C $_EXTRACT_DIR || exit 1\n'
        f"offset=$(/usr/bin/expr $script_len + {CONTROL_TAR_SIZE})\n"
        f'/bin/dd if="${{0}}" bs=$offset skip=1 | /bin/cat | /bin/dd bs=1024 count={blocks} of=$_EXTRACT_DIR/data.tar.gz || exit 1\n'
        f'[ -f /usr/local/bin/python ] && /usr/local/bin/python -c "with open(\'$_EXTRACT_DIR/data.tar.gz\', \'rw+\') as f: f.seek({data_len}); f.truncate()"\n'
        f"offset=$(/usr/bin/expr $offset + {data_len})\n"
        '( cd $_EXTRACT_DIR && /bin/sh qinstall.sh || echo "Installation Abort." )\n'
        "/bin/rm -fr $_EXTRACT_DIR && exit 10\n"
        "exit 1\n"
    )
    return header.encode("ascii")


def build_header(data_len: int) -> bytes:
    script_len = 0
    for _ in range(10):
        header = render_header(script_len, data_len)
        if len(header) == script_len:
            return header
        script_len = len(header)
    raise RuntimeError("Failed to converge header script_len")


def build_trailer() -> bytes:
    model = b" " * 10
    space_50 = b" " * 50
    name = APP_NAME.encode("ascii")[:20].ljust(20, b" ")
    ver = APP_VER.encode("ascii")[:10].ljust(10, b" ")
    flag = b"QNAPQPKG  "
    trailer = model + space_50 + name + ver + flag
    assert len(trailer) == 100
    return trailer


def main() -> None:
    os.chmod(QPKG_DIR / "qinstall.sh", 0o755)
    os.chmod(QPKG_DIR / "shared" / "SimpleTorrent.sh", 0o755)

    generate_icons()
    bin_path = build_go_binary()

    control_tgz = make_tar_gz([
        ("qpkg.cfg", QPKG_DIR / "qpkg.cfg", 0o644),
        ("qinstall.sh", QPKG_DIR / "qinstall.sh", 0o755),
        ("SimpleTorrent.gif", ICON_DIR / "SimpleTorrent.gif", 0o644),
        ("SimpleTorrent_80.gif", ICON_DIR / "SimpleTorrent_80.gif", 0o644),
        ("SimpleTorrent_gray.gif", ICON_DIR / "SimpleTorrent_gray.gif", 0o644),
    ])
    control_tar = make_control_tar(control_tgz)

    data_tgz = make_tar_gz([
        ("simple-torrent", bin_path, 0o755),
        ("SimpleTorrent.sh", QPKG_DIR / "shared" / "SimpleTorrent.sh", 0o755),
    ])

    header = build_header(len(data_tgz))
    marker = b"QDK\xff"
    trailer = build_trailer()

    OUT_FILE.write_bytes(header + control_tar + data_tgz + marker + trailer)
    if not QPKG_ENCRYPT.is_file():
        raise FileNotFoundError(f"Official qpkg_encrypt binary not found: {QPKG_ENCRYPT}")
    subprocess.run([str(QPKG_ENCRYPT), str(OUT_FILE)], check=True)
    os.chmod(OUT_FILE, 0o644)
    actual_size = OUT_FILE.stat().st_size
    assert actual_size == len(header) + len(control_tar) + len(data_tgz) + len(marker) + len(trailer)
    print(f"Built {OUT_FILE.name} ({actual_size} bytes)")
    print(
        f"  header={len(header)} control_tar={len(control_tar)} (tgz={len(control_tgz)}) "
        f"data={len(data_tgz)} marker={len(marker)} trailer={len(trailer)}"
    )


if __name__ == "__main__":
    main()
