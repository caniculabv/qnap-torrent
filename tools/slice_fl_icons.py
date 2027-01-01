#!/usr/bin/env python3
import glob
import statistics
import sys
from pathlib import Path
from PIL import Image, ImageDraw

SHEET1_KEYS = [
    "movies_4k",
    "movies_4k_bd",
    "movies_bd",
    "movies_3d",
    "movies_hd",
    "movies_hd_ro",
    "movies_dvd",
    "movies_dvd_ro",
    "movies_sd",
    "ro_dubbed",
    "series_4k",
    "series_hd",
    "series_sd",
    "kdrama",
    "animation",
    "anime",
]

SHEET2_KEYS = [
    "games_pc",
    "games_console",
    "software",
    "linux",
    "mobile",
    "audio",
    "flac",
    "music_video",
    "docs",
    "sport",
    "misc",
    "xxx",
]

HOME = Path.home()
GO_OUT = Path("/Users/catalin/Downloads/QNAP Torrent/assets/cat")
ANDROID_OUT = HOME / "Downloads/SimpleTorrentAndroid/app/src/main/res/drawable-nodpi"


def find_sheet(prefix: str) -> Path:
    matches = sorted(glob.glob(str(HOME / "Downloads" / f"{prefix}*")))
    matches = [Path(m) for m in matches if Path(m).is_file()]
    if not matches:
        sys.exit(f"ERROR: could not find ~/Downloads/{prefix}*")
    return matches[0]


def sample_inner_perimeter_bg(px, w: int, h: int, mx: int, my: int) -> tuple[float, float, float]:
    band_x = max(1, int(round((w - 2 * mx) * 0.06)))
    band_y = max(1, int(round((h - 2 * my) * 0.06)))
    rs, gs, bs = [], [], []
    for y in range(my, h - my):
        for x in range(mx, w - mx):
            if (
                x < mx + band_x
                or x >= w - mx - band_x
                or y < my + band_y
                or y >= h - my - band_y
            ):
                r, g, b = px[x, y]
                rs.append(r)
                gs.append(g)
                bs.append(b)
    if not rs:
        return (255.0, 255.0, 255.0)
    return (float(statistics.median(rs)), float(statistics.median(gs)), float(statistics.median(bs)))


def largest_contiguous_run(flags: list[bool]) -> tuple[int, int] | None:
    best_start = -1
    best_len = 0
    cur_start = -1
    cur_len = 0
    for i, f in enumerate(flags):
        if f:
            if cur_start == -1:
                cur_start = i
                cur_len = 1
            else:
                cur_len += 1
            if cur_len > best_len:
                best_start = cur_start
                best_len = cur_len
        else:
            cur_start = -1
            cur_len = 0
    if best_len == 0:
        return None
    return (best_start, best_start + best_len)


def detect_icon_bbox(cell: Image.Image) -> tuple[int, int, int, int]:
    rgb = cell.convert("RGB")
    w, h = rgb.size
    mx = int(round(w * 0.04))
    my = int(round(h * 0.04))
    inner_w = max(1, w - 2 * mx)
    inner_h = max(1, h - 2 * my)
    px = rgb.load()
    br, bg, bb = sample_inner_perimeter_bg(px, w, h, mx, my)

    row_counts = [0] * inner_h
    col_counts = [0] * inner_w
    for iy in range(inner_h):
        y = my + iy
        for ix in range(inner_w):
            x = mx + ix
            r, g, b = px[x, y]
            sat = max(r, g, b) - min(r, g, b)
            manhattan = abs(r - br) + abs(g - bg) + abs(b - bb)
            if sat > 26 or manhattan > 75:
                row_counts[iy] += 1
                col_counts[ix] += 1

    row_thresh = inner_w * 0.25
    col_thresh = inner_h * 0.25
    row_run = largest_contiguous_run([c >= row_thresh for c in row_counts])
    col_run = largest_contiguous_run([c >= col_thresh for c in col_counts])
    if row_run is None or col_run is None:
        return (mx, my, w - mx, h - my)
    x0 = mx + col_run[0]
    x1 = mx + col_run[1]
    y0 = my + row_run[0]
    y1 = my + row_run[1]
    return (x0, y0, x1, y1)


def make_squircle_mask(size: int, radius_px: int = 22, ss: int = 4) -> Image.Image:
    big = size * ss
    radius = radius_px * ss
    mask_big = Image.new("L", (big, big), 0)
    draw = ImageDraw.Draw(mask_big)
    draw.rounded_rectangle((0, 0, big - 1, big - 1), radius=radius, fill=255)
    return mask_big.resize((size, size), Image.Resampling.LANCZOS)


def slice_sheet(path: Path, cols: int, rows: int, keys: list[str], mask: Image.Image) -> tuple[int, list[int], list[int]]:
    img = Image.open(path).convert("RGBA")
    w, h = img.size
    cell_w = w / cols
    cell_h = h / rows

    cells = []
    bboxes = []
    for idx, key in enumerate(keys):
        r = idx // cols
        c = idx % cols
        x0 = int(round(c * cell_w))
        y0 = int(round(r * cell_h))
        x1 = int(round((c + 1) * cell_w))
        y1 = int(round((r + 1) * cell_h))
        cell = img.crop((x0, y0, x1, y1))
        bbox = detect_icon_bbox(cell)
        cells.append((key, cell))
        bboxes.append(bbox)

    widths = [b[2] - b[0] for b in bboxes]
    heights = [b[3] - b[1] for b in bboxes]
    med_w = float(statistics.median(widths))
    med_h = float(statistics.median(heights))
    med_side = int(round(statistics.median([med_w, med_h])))

    for (key, cell), (bx0, by0, bx1, by1) in zip(cells, bboxes):
        bw = bx1 - bx0
        bh = by1 - by0
        cx = (bx0 + bx1) / 2.0
        cy = (by0 + by1) / 2.0
        if abs(bw - med_w) > 0.08 * med_w or abs(bh - med_h) > 0.08 * med_h:
            side = med_side
        else:
            side = max(bw, bh)

        sx0 = int(round(cx - side / 2.0)) + 2
        sy0 = int(round(cy - side / 2.0)) + 2
        sx1 = int(round(cx + side / 2.0)) - 2
        sy1 = int(round(cy + side / 2.0)) - 2

        sx0 = max(0, sx0)
        sy0 = max(0, sy0)
        sx1 = min(cell.width, max(sx0 + 1, sx1))
        sy1 = min(cell.height, max(sy0 + 1, sy1))

        cropped = cell.crop((sx0, sy0, sx1, sy1))
        if cropped.width != cropped.height:
            s = max(cropped.width, cropped.height)
            sq = Image.new("RGBA", (s, s), (0, 0, 0, 0))
            sq.paste(cropped, ((s - cropped.width) // 2, (s - cropped.height) // 2))
            cropped = sq

        resized = cropped.resize((96, 96), Image.Resampling.LANCZOS)
        resized.putalpha(mask)
        resized.save(GO_OUT / f"{key}.png", format="PNG", optimize=True)
        resized.save(ANDROID_OUT / f"fl_cat_{key}.png", format="PNG", optimize=True)

    return len(keys), widths, heights


def main() -> None:
    GO_OUT.mkdir(parents=True, exist_ok=True)
    ANDROID_OUT.mkdir(parents=True, exist_ok=True)
    s1 = find_sheet("fl_sheet1")
    s2 = find_sheet("fl_sheet2")
    mask = make_squircle_mask(96, radius_px=22, ss=4)
    n1, w1, h1 = slice_sheet(s1, 4, 4, SHEET1_KEYS, mask)
    n2, w2, h2 = slice_sheet(s2, 4, 3, SHEET2_KEYS, mask)
    print(f"Sheet 1 ({s1.name}, {n1}): w min/med/max={min(w1)}/{statistics.median(w1):.1f}/{max(w1)}, h min/med/max={min(h1)}/{statistics.median(h1):.1f}/{max(h1)}")
    print(f"Sheet 2 ({s2.name}, {n2}): w min/med/max={min(w2)}/{statistics.median(w2):.1f}/{max(w2)}, h min/med/max={min(h2)}/{statistics.median(h2):.1f}/{max(h2)}")


if __name__ == "__main__":
    main()
