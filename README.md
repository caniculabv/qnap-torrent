# QNAP Torrent (`SimpleTorrent`) v2.4.8

Lightweight, self-contained BitTorrent server for QNAP ARM64 NAS — written in pure Go (`anacrolix/torrent v1.64.0`) with zero CGO, zero Docker, and an embedded responsive Web UI packaged as a **6.4 MB QPKG**.

**[Presentation Page →](https://caniculabv.github.io/qnap-torrent/)** · **[Download v2.4.8 QPKG](https://github.com/caniculabv/qnap-torrent/releases/latest/download/SimpleTorrent_2.4.8_arm_64.qpkg)** · **[Releases](https://github.com/caniculabv/qnap-torrent/releases/tag/v2.4.8)**

![QNAP Torrent v2.4.8 Tasks dashboard](docs/screenshots/tasks-dark.png)

## Highlights

- **Private tracker compliant:** Emulates `Transmission/4.0.5` peer ID (`-TR4050-...`) and HTTP User-Agent with DHT and PEX disabled (`NoDHT = true`, `DisablePEX = true`).
- **Live Expressive Web UI:** 30-second throughput sparkline, DL/UL bento speeds, segmented filters, inline search, Command Palette (`⌘K` / `Ctrl+K`), responsive mobile bottom-sheets, and Light/Dark theme parity.
- **Pre-download selection & staging:** Drag-and-drop `.torrent` inspection, magnet staging with 30-minute cleanup reaper, folder tree view, and `All / Video Only / + Subtitles / None` presets.
- **Same-volume atomic staging:** Downloads into hidden `.simpletorrent_tmp` on the target filesystem and moves via an O(1) rename when complete (toggleable in Settings).
- **Sequential Download & Turtle Mode:** Per-torrent `SEQ` piece prioritization and live `rate.Limiter` DL/UL bandwidth caps.
- **Multi-volume NAS Explorer:** Discovers QNAP volumes and SMB shares from `/etc/config/smb.conf`, displays live free space and CPU temperature (`/sys/class/thermal/thermal_zone0/temp`), hides system junk folders, and creates directories inline.
- **Integrated Browse tab:** FileList API browser (28 embedded category PNG icons, IMDb `tt...` search, `FL Only` filter, enriched release details modal, disk-space warnings) plus ThePirateBay search fallback (`apibay.org` / `piratebay.party`).
- **RSS auto-download & Jellyfin refresh:** Background RSS rule polling with regex include/exclude filters, plus debounced `POST /Library/Refresh` triggered when downloads finish.
- **Upgrade-safe QPKG:** `package_routines` preserves `config.json`, `state.json`, `rss_rules.json`, and `torrents/` across App Center upgrades.

## Screenshots

| Tasks (Light Mode) | Integrated Browse |
| :---: | :---: |
| ![Tasks Light Mode](docs/screenshots/tasks-light.png) | ![Integrated Browse](docs/screenshots/browse-dark.png) |

| NAS Explorer | Torrent Details |
| :---: | :---: |
| ![NAS Explorer](docs/screenshots/explorer-dark.png) | ![Torrent Details](docs/screenshots/details-dark.png) |

## Security Model

- **Dual listeners:**
  - `:8094` — LAN-only plain HTTP (loopback + RFC1918) with `X-Frame-Options: SAMEORIGIN` and CSP headers.
  - `:8095` — Hardened HTTPS using `/etc/stunnel/stunnel.pem` for remote API clients.
- **Token auth & lockout:** External requests require `X-API-Token` checked with `subtle.ConstantTimeCompare`. Five consecutive failures lock out the source IP for 15 minutes.
- **External delete protection:** Remote disk deletion (`?files=true`) is blocked outside local LAN.
- **Reverse-proxy ready:** Configured with `QPKG_PROXY_PATH="/SimpleTorrent"` and duplicate-slash normalization.
- **Credential redaction:** FileList passkeys, Jellyfin API keys, and tracker query/path tokens are stripped from logs, API errors, and torrent details responses.

## Install on QNAP NAS

1. Download `SimpleTorrent_2.4.8_arm_64.qpkg` from the [v2.4.8 Release](https://github.com/caniculabv/qnap-torrent/releases/tag/v2.4.8).
   - **SHA-256:** `3f045ef3f33fbf34908ca394817f849ee1ad7bb519aff37337781223743ecc36`
   - **MD5:** `fb8764c28d1bcd1c21ae7fca595d3df1`
2. Open QTS/QuTS **App Center → Install Manually** and upload the `.qpkg`.
3. Open `http://<nas-ip>:8094` on your LAN (or via QTS proxy at `/SimpleTorrent/`).
4. For remote HTTPS access on `:8095`, pass the generated `api_token` from `config.json` in the `X-API-Token` header (or save it in *Settings → API Connection / Token*).

## Build & Test from Source

Requires Go `1.27+` and either Docker (recommended) or QDK (`~/.qdk/shared/bin/qbuild_macos` on macOS).

```sh
git clone https://github.com/caniculabv/qnap-torrent.git
cd qnap-torrent
go test ./...
./build_qpkg.sh
```

The packaged installer is written to `./SimpleTorrent_<QPKG_VER>_arm_64.qpkg`.

## Key API Endpoints

| Area | Endpoints |
| :--- | :--- |
| Health | `GET /api/ping` |
| Torrents | `GET /api/torrents`, `POST /api/torrents/add`, `POST /api/torrents/inspect`, `POST /api/torrents/stage`, `POST /api/torrents/pause-all`, `POST /api/torrents/resume-all` |
| Per-torrent | `GET /api/torrents/{ih}/details`, `GET/POST /api/torrents/{ih}/files`, `POST /api/torrents/{ih}/sequential`, `POST /api/torrents/{ih}/pause\|resume\|delete`, `POST /api/torrents/{ih}/commit`, `DELETE /api/torrents/{ih}/stage` |
| NAS Storage | `GET /api/fs/roots`, `GET /api/fs/list`, `POST /api/fs/mkdir`, `GET /api/system/volumes` |
| Settings | `GET/POST /api/settings/limits`, `/api/settings/staging`, `/api/settings/filelist`, `/api/settings/jellyfin`, `POST /api/settings/jellyfin/test` |
| Browse & RSS | `GET /api/filelist/browse\|latest\|search\|details`, `POST /api/filelist/load`, `GET /api/tpb/search`, `GET/POST/DELETE /api/rss`, `GET /api/rss/feed` |

## Release History

- **v2.4.5–v2.4.8 (Dec 26–31, 2026):** Security middleware hardening, QPKG build script updates, and Web UI refinements.
- **v2.4.3–v2.4.4 (Dec 24, 2026):** 28 embedded category PNG icons and FileList release metadata details.
- **v2.4.0–v2.4.2 (Dec 24, 2026):** Same-volume atomic staging (`.simpletorrent_tmp`), sequential download mode, and Jellyfin auto-refresh.
- **v2.3.0–v2.3.2 (Dec 24, 2026):** Multi-volume NAS Explorer, reverse-proxy auth hardening, and FileList API browser.
- **v1.0.0–v2.0.0 (Dec 18–21, 2026):** Initial ARM64 Go BitTorrent engine and QDK packaging.
