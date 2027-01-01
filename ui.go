package main

import "net/http"

func webUIHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write([]byte(expressiveWebUIHTML))
}

const expressiveWebUIHTML = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8" />
<meta name="viewport" content="width=device-width, initial-scale=1.0" />
<title>QNAP Torrent</title>
<link rel="preconnect" href="https://fonts.googleapis.com">
<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
<link href="https://fonts.googleapis.com/css2?family=Inter:wght@400;500;600;700&family=JetBrains+Mono:wght@500;600&display=swap" rel="stylesheet">
<style>
  :root {
    --canvas: #F7F7F8;
    --ambient: none;
    --card: #FFFFFF;
    --card-border: rgba(23, 23, 23, 0.08);
    --card-solid: #FFFFFF;
    --card-highlight: none;
    --card-shadow: none;
    --sheet: #FFFFFF;
    --hairline: rgba(23, 23, 23, 0.08);
    --border: rgba(23, 23, 23, 0.08);
    --surface: #FFFFFF;
    --ink: #171717;
    --text: #171717;
    --muted: #6E6E73;
    --text-2: #525252;
    --danger: #B91C1C;
    --chip-bg: #F1F1F3;
    --chip-hover: #E6E6EA;
    --hdr-pill-bg: #FFFFFF;
    --hdr-pill-shadow: none;
    --filter-track: #F1F1F3;
    --filter-thumb: #FFFFFF;
    --filter-thumb-shadow: inset 0 0 0 1px rgba(23, 23, 23, 0.08);
    --accent: #0F766E;
    --accent-btn: #171717;
    --accent-btn-ink: #FFFFFF;
    --accent-soft: rgba(15, 118, 110, 0.09);
    --accent-border: rgba(15, 118, 110, 0.28);
    --dl-color: #0F766E;
    --ul-color: #737373;
    --track-bg: rgba(23, 23, 23, 0.12);
    --mint-bg: rgba(21, 128, 61, 0.10);
    --mint-ink: #15803D;
    --dock-bg: #FFFFFF;
    --dock-border: rgba(23, 23, 23, 0.08);
    --dock-shadow: none;
    --dock-thumb-bg: #FFFFFF;
    --dock-thumb-shadow: inset 0 0 0 1px rgba(23, 23, 23, 0.08);
    --dock-pill-ink: #171717;
    --fab-bg: #171717;
    --fab-shadow: none;
    --filme-bg: #F1F1F3; --filme-ink: #525252;
    --seriale-bg: #F1F1F3; --seriale-ink: #525252;
    --desene-bg: #F1F1F3; --desene-ink: #525252;
    --general-bg: #F1F1F3; --general-ink: #525252;
  }

  [data-theme="dark"] {
    --canvas: #111213;
    --ambient: none;
    --card: #17181A;
    --card-border: rgba(237, 237, 237, 0.08);
    --card-solid: #17181A;
    --card-highlight: none;
    --card-shadow: none;
    --sheet: #17181A;
    --hairline: rgba(237, 237, 237, 0.08);
    --border: rgba(237, 237, 237, 0.08);
    --surface: #17181A;
    --ink: #EDEDED;
    --text: #EDEDED;
    --muted: #85858B;
    --text-2: #A1A1A6;
    --danger: #E5484D;
    --chip-bg: #202124;
    --chip-hover: #282A2E;
    --hdr-pill-bg: #17181A;
    --hdr-pill-shadow: none;
    --filter-track: #202124;
    --filter-thumb: #17181A;
    --filter-thumb-shadow: inset 0 0 0 1px rgba(237, 237, 237, 0.10);
    --accent: #2DD4BF;
    --accent-btn: #EDEDED;
    --accent-btn-ink: #111213;
    --accent-soft: rgba(45, 212, 191, 0.12);
    --accent-border: rgba(45, 212, 191, 0.30);
    --dl-color: #2DD4BF;
    --ul-color: #85858B;
    --track-bg: rgba(237, 237, 237, 0.12);
    --mint-bg: rgba(76, 195, 138, 0.12);
    --mint-ink: #4CC38A;
    --dock-bg: #17181A;
    --dock-border: rgba(237, 237, 237, 0.08);
    --dock-shadow: none;
    --dock-thumb-bg: #17181A;
    --dock-thumb-shadow: inset 0 0 0 1px rgba(237, 237, 237, 0.10);
    --dock-pill-ink: #EDEDED;
    --fab-bg: #EDEDED;
    --fab-shadow: none;
    --filme-bg: #202124; --filme-ink: #A1A1A6;
    --seriale-bg: #202124; --seriale-ink: #A1A1A6;
    --desene-bg: #202124; --desene-ink: #A1A1A6;
    --general-bg: #202124; --general-ink: #A1A1A6;
  }

  * { box-sizing: border-box; margin: 0; padding: 0; }
  ::selection { background: var(--accent-soft); color: var(--ink); }
  :focus-visible {
    outline: 2px solid var(--accent);
    outline-offset: 2px;
  }
  input, textarea { caret-color: var(--accent); }
  a { text-underline-offset: 2px; }

  html {
    background-color: var(--canvas);
    min-height: 100%;
    overflow-x: clip;
    overflow-y: auto;
    scroll-padding-bottom: 152px;
    -webkit-overflow-scrolling: touch;
  }

  body {
    background-color: transparent;
    color: var(--ink);
    font-family: 'Inter', -apple-system, BlinkMacSystemFont, sans-serif;
    min-height: 100vh;
    min-height: 100dvh;
    overflow: visible;
    touch-action: pan-y;
    transition: background-color 0.2s ease, color 0.2s ease;
  }

  body::before {
    content: '';
    position: fixed;
    inset: 0;
    z-index: -1;
    pointer-events: none;
    background-image: var(--ambient);
  }

  .mono { font-family: 'JetBrains Mono', monospace; font-variant-numeric: tabular-nums; }

  .wrap {
    width: 100%;
    max-width: min(95vw, 1440px);
    height: auto;
    min-height: 0;
    overflow: visible;
    margin: 0 auto;
    padding: 24px clamp(16px, 2.5vw, 36px) calc(148px + env(safe-area-inset-bottom, 0px));
  }

  #tasksView,
  #tpbView,
  #fileListPanel,
  #tpbPanel {
    height: auto;
    min-height: 0;
    max-height: none;
    overflow: visible;
    touch-action: pan-y;
  }

  header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    margin-bottom: 20px;
    flex-wrap: wrap;
  }

  .title-group {
    display: flex;
    align-items: center;
    gap: 10px;
    flex-wrap: wrap;
  }

  h1 {
    font-size: 24px;
    font-weight: 800;
    letter-spacing: -0.03em;
  }

  .badge {
    background: var(--mint-bg);
    color: var(--mint-ink);
    font-size: 11px;
    font-weight: 600;
    padding: 4px 10px;
    border-radius: 999px;
    border: none;
    transition: background-color 0.2s ease, color 0.2s ease;
  }
  .badge.ok {
    background: var(--mint-bg);
    color: var(--mint-ink);
  }
  .badge.auth {
    background: #FEF3C7;
    color: #B45309;
  }
  [data-theme="dark"] .badge.auth {
    background: rgba(245, 158, 11, 0.18);
    color: #FBBF24;
  }
  .badge.offline {
    background: #FEE2E2;
    color: #B91C1C;
  }
  [data-theme="dark"] .badge.offline {
    background: rgba(239, 68, 68, 0.16);
    color: #F87171;
  }

  .telemetry-pill {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    background: var(--hdr-pill-bg);
    border: none;
    box-shadow: var(--hdr-pill-shadow);
    color: var(--ink);
    font-size: 12px;
    font-weight: 600;
    padding: 7px 14px;
    border-radius: 999px;
    cursor: pointer;
    transition: transform 0.15s ease, opacity 0.15s ease;
  }
  .telemetry-pill:active { transform: scale(0.97); }

  .telemetry-dot {
    width: 7px;
    height: 7px;
    border-radius: 50%;
    background: #10B981;
    box-shadow: 0 0 0 3px rgba(16, 185, 129, 0.22);
    transition: background-color 0.2s ease, box-shadow 0.2s ease;
  }
  .telemetry-dot.ok {
    background: #10B981;
    box-shadow: 0 0 0 3px rgba(16, 185, 129, 0.22);
  }
  .telemetry-dot.auth {
    background: #F59E0B;
    box-shadow: 0 0 0 3px rgba(245, 158, 11, 0.24);
  }
  .telemetry-dot.offline {
    background: #EF4444;
    box-shadow: 0 0 0 3px rgba(239, 68, 68, 0.22);
  }

  .icon-btn {
    width: 38px;
    height: 38px;
    border-radius: 999px;
    border: none;
    background: var(--hdr-pill-bg);
    box-shadow: var(--hdr-pill-shadow);
    color: var(--ink);
    display: inline-flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    transition: transform 0.15s ease, background 0.15s ease;
  }
  .icon-btn:hover { background: var(--chip-hover); }
  .icon-btn:active { transform: scale(0.97); }

  .telemetry-card {
    background: var(--card);
    backdrop-filter: blur(24px) saturate(165%);
    -webkit-backdrop-filter: blur(24px) saturate(165%);
    border: 1px solid var(--card-border);
    box-shadow: var(--card-highlight), var(--card-shadow);
    border-radius: 24px;
    padding: 18px;
    margin-bottom: 16px;
  }

  .spark-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    margin-bottom: 10px;
    flex-wrap: wrap;
  }

  .spark-title-row {
    display: flex;
    align-items: center;
    gap: 6px;
    flex-wrap: wrap;
  }

  .spark-label {
    font-size: 11px;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.06em;
    color: var(--muted);
  }

  .spark-badge {
    height: 24px;
    padding: 0 9px;
    border-radius: 999px;
    background: var(--chip-bg);
    color: var(--muted);
    font-size: 11px;
    font-weight: 600;
    letter-spacing: 0.04em;
    text-transform: uppercase;
    display: inline-flex;
    align-items: center;
    border: none;
  }
  .spark-badge.accent {
    background: var(--accent-soft);
    color: var(--mint-ink);
  }
  [data-theme="dark"] .spark-badge.accent {
    color: var(--dl-color);
  }

  .spark-legend {
    display: flex;
    align-items: center;
    gap: 12px;
    font-size: 11px;
    font-weight: 600;
    color: var(--muted);
  }

  .leg-dot {
    display: inline-block;
    width: 7px;
    height: 7px;
    border-radius: 50%;
    margin-right: 4px;
  }

  .spark-box {
    position: relative;
    width: 100%;
    height: 100px;
    background: linear-gradient(180deg, var(--chip-bg), transparent);
    border: none;
    border-radius: 16px;
    overflow: hidden;
    touch-action: pan-y;
    cursor: crosshair;
  }

  .spark-box canvas {
    width: 100%;
    height: 100%;
    display: block;
  }

  .spark-readout {
    position: absolute;
    top: 6px;
    left: 8px;
    padding: 4px 10px;
    border-radius: 999px;
    background: var(--dock-bg);
    backdrop-filter: blur(14px);
    -webkit-backdrop-filter: blur(14px);
    box-shadow: var(--dock-shadow);
    color: var(--ink);
    font-size: 11px;
    font-weight: 700;
    pointer-events: none;
    opacity: 0;
    transition: opacity 0.12s ease;
    white-space: nowrap;
  }
  .spark-readout.visible { opacity: 1; }

  .speed-row {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 10px;
    margin-top: 12px;
  }

  .speed-bento {
    background: var(--chip-bg);
    border: none;
    border-radius: 16px;
    padding: 12px 14px;
    display: flex;
    flex-direction: column;
    gap: 6px;
  }

  .speed-bento-top {
    display: flex;
    align-items: center;
    gap: 6px;
  }

  .speed-arrow-badge {
    width: 18px;
    height: 18px;
    border-radius: 50%;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    font-size: 11px;
    font-weight: 700;
  }

  .speed-bento-lbl {
    font-size: 11px;
    font-weight: 600;
    letter-spacing: 0.04em;
    color: var(--muted);
  }

  .speed-bento-val-row {
    display: flex;
    align-items: baseline;
    gap: 4px;
  }

  .speed-bento-num {
    font-size: 22px;
    font-weight: 800;
    line-height: 1.1;
    color: var(--ink);
  }

  .speed-bento-unit {
    font-size: 12px;
    font-weight: 500;
    color: var(--muted);
  }

  .toolbar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    margin-bottom: 16px;
    flex-wrap: wrap;
  }

  .seg-filter-track {
    position: relative;
    display: grid;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    height: 44px;
    padding: 4px;
    border-radius: 999px;
    background: var(--filter-track);
    border: none;
    min-width: 310px;
    flex: 1;
    max-width: 460px;
  }

  .seg-filter-thumb {
    position: absolute;
    top: 4px;
    bottom: 4px;
    left: 4px;
    width: calc((100% - 8px) / 4);
    border-radius: 999px;
    background: var(--filter-thumb);
    box-shadow: var(--filter-thumb-shadow);
    transition: transform 0.28s cubic-bezier(0.22, 1, 0.36, 1);
    pointer-events: none;
  }

  .seg-filter-btn {
    position: relative;
    z-index: 1;
    border: none;
    background: transparent;
    color: var(--muted);
    opacity: 0.88;
    font-family: inherit;
    font-size: 12.5px;
    font-weight: 500;
    border-radius: 999px;
    cursor: pointer;
    transition: color 0.18s ease, opacity 0.18s ease;
    white-space: nowrap;
  }
  .seg-filter-btn.active {
    color: var(--mint-ink);
    opacity: 1;
    font-weight: 600;
  }
  [data-theme="dark"] .seg-filter-btn.active {
    color: var(--dl-color);
  }

  .tasks-filter-bar {
    display: flex;
    flex-direction: column;
    margin-bottom: 16px;
  }
  .tasks-filter-row {
    display: flex;
    align-items: center;
    gap: 10px;
    width: 100%;
  }
  .tasks-filter-row .seg-filter-track {
    min-width: 0;
    max-width: none;
    flex: 1;
  }
  .search-toggle-btn {
    width: 44px;
    height: 44px;
    flex-shrink: 0;
    border-radius: 50%;
    border: none;
    background: var(--filter-track);
    color: var(--muted);
    display: inline-flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    transition: background 0.18s ease, color 0.18s ease, transform 0.14s ease;
  }
  .search-toggle-btn:hover { color: var(--ink); }
  .search-toggle-btn:active { transform: scale(0.94); }
  .search-toggle-btn.active {
    background: var(--accent-soft);
    color: var(--dl-color);
  }
  .inline-search-wrap {
    max-height: 0;
    opacity: 0;
    overflow: hidden;
    margin-top: 0;
    transition: max-height 0.24s cubic-bezier(0.22, 1, 0.36, 1), opacity 0.2s ease, margin-top 0.24s ease;
  }
  .inline-search-wrap.open {
    max-height: 56px;
    opacity: 1;
    margin-top: 10px;
  }
  .inline-search-pill {
    display: flex;
    align-items: center;
    gap: 8px;
    height: 44px;
    padding: 0 8px 0 14px;
    border-radius: 999px;
    background: var(--filter-track);
    border: none;
  }
  .inline-search-pill svg {
    flex-shrink: 0;
    color: var(--muted);
  }
  .inline-search-input {
    flex: 1;
    min-width: 0;
    height: 100%;
    border: none !important;
    background: transparent !important;
    color: var(--ink);
    font-family: inherit;
    font-size: 13.5px;
    padding: 0 !important;
    border-radius: 0 !important;
    outline: none;
  }
  .inline-search-input::placeholder { color: var(--muted); opacity: 0.96; }
  .inline-search-input:focus { box-shadow: none !important; }
  .inline-search-clear {
    width: 30px;
    height: 30px;
    flex-shrink: 0;
    border-radius: 50%;
    border: none;
    background: transparent;
    color: var(--muted);
    display: inline-flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    font-size: 13px;
    transition: background 0.16s ease, color 0.16s ease;
  }
  .inline-search-clear:hover {
    background: var(--chip-hover);
    color: var(--ink);
  }

  .filters {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-wrap: wrap;
  }

  .filter-pill {
    border: none;
    background: var(--chip-bg);
    color: var(--muted);
    font-family: inherit;
    font-size: 13px;
    font-weight: 500;
    padding: 7px 15px;
    border-radius: 999px;
    cursor: pointer;
    transition: transform 0.15s ease, background 0.16s ease, color 0.16s ease;
  }
  .filter-pill:hover { background: var(--chip-hover); color: var(--ink); }
  .filter-pill:active { transform: scale(0.97); }
  .filter-pill.active {
    background: var(--accent-soft);
    color: var(--mint-ink);
    font-weight: 600;
  }
  [data-theme="dark"] .filter-pill.active {
    color: var(--accent);
  }

  .toolbar-right {
    display: flex;
    align-items: center;
    gap: 10px;
    flex-wrap: wrap;
    flex: 1;
    justify-content: flex-end;
  }

  .search-box {
    background: var(--card);
    border: 1px solid var(--card-border);
    box-shadow: var(--card-shadow);
    color: var(--ink);
    font-family: inherit;
    font-size: 13px;
    padding: 9px 15px;
    border-radius: 999px;
    min-width: 210px;
    outline: none;
  }
  .search-box:focus { border-color: var(--accent); }

  .list {
    display: flex;
    flex-direction: column;
    gap: 12px;
    height: auto;
    min-height: 0;
    max-height: none;
    overflow: visible;
    padding-bottom: 12px;
    touch-action: pan-y;
    -webkit-overflow-scrolling: touch;
  }

  .list > .card {
    flex-shrink: 0;
    touch-action: pan-y;
  }

  #flResultsList .card,
  #tpbResultsList .card {
    background: var(--card-solid);
    backdrop-filter: none;
    -webkit-backdrop-filter: none;
    contain: layout style;
  }

  #flResultsList .card {
    border: none;
    border-radius: 16px;
    padding: 14px 16px;
    box-shadow: 0 2px 10px rgba(24, 24, 27, 0.045), 0 1px 2px rgba(24, 24, 27, 0.03);
    display: flex;
    flex-direction: row;
    align-items: center;
    gap: 12px;
    cursor: pointer;
    transition: background 0.16s ease, box-shadow 0.16s ease, transform 0.14s ease;
  }
  [data-theme="dark"] #flResultsList .card {
    box-shadow: 0 4px 18px rgba(0, 0, 0, 0.42), inset 0 1px 0 rgba(255, 255, 255, 0.05);
  }
  #flResultsList .card:hover {
    border-color: transparent;
    background: var(--chip-bg);
    box-shadow: 0 4px 14px rgba(24, 24, 27, 0.08), 0 1px 3px rgba(24, 24, 27, 0.04);
  }
  [data-theme="dark"] #flResultsList .card:hover {
    background: #111A2B;
    box-shadow: 0 6px 22px rgba(0, 0, 0, 0.56), inset 0 1px 0 rgba(255, 255, 255, 0.08);
  }

  #flResultsList .card-main {
    cursor: pointer;
  }

  .card {
    background: var(--card);
    backdrop-filter: blur(24px) saturate(165%);
    -webkit-backdrop-filter: blur(24px) saturate(165%);
    border: 1px solid var(--card-border);
    box-shadow: var(--card-highlight), var(--card-shadow);
    border-radius: 22px;
    padding: 18px;
    display: flex;
    flex-direction: column;
    align-items: stretch;
    gap: 9px;
    transition: border-color 0.16s ease, transform 0.16s ease;
  }
  .card:hover { border-color: var(--accent-border); }

  .card-main {
    width: 100%;
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: 9px;
    cursor: pointer;
  }

  .card-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    width: 100%;
  }

  .card-title {
    font-size: 16.5px;
    font-weight: 700;
    color: var(--ink);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    flex: 1;
    min-width: 0;
  }

  .status-pill {
    font-size: 11px;
    font-weight: 700;
    padding: 4px 10px;
    border-radius: 999px;
    flex-shrink: 0;
    display: inline-flex;
    align-items: center;
    gap: 4px;
  }
  .status-pill.done { background: var(--mint-bg); color: var(--mint-ink); }
  .status-pill.paused { background: rgba(245, 158, 11, 0.16); color: #F59E0B; }
  [data-theme="light"] .status-pill.paused { background: #FEF3C7; color: #92400E; }
  .status-pct {
    font-size: 14px;
    font-weight: 700;
    color: var(--dl-color);
    flex-shrink: 0;
  }

  .card-sub {
    display: flex;
    align-items: center;
    gap: 8px;
    font-size: 12px;
    color: var(--muted);
    flex-wrap: wrap;
  }

  .progress-track {
    width: 100%;
    height: 4.5px;
    background: var(--track-bg);
    border-radius: 999px;
    overflow: hidden;
  }
  .progress-track.done {
    height: 3px;
    background: rgba(16, 185, 129, 0.14);
  }

  .progress-fill {
    height: 100%;
    background: linear-gradient(90deg, var(--dl-color), var(--ul-color));
    border-radius: 999px;
    transition: width 0.35s ease;
  }
  .progress-fill.done { background: var(--mint-ink); opacity: 0.45; }
  .progress-fill.paused { background: var(--muted); opacity: 0.45; }

  .card-foot {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    width: 100%;
  }

  .card-meta {
    display: flex;
    align-items: center;
    gap: 6px;
    flex-wrap: wrap;
    font-size: 12px;
    color: var(--muted);
    min-width: 0;
  }

  .cat-pill {
    font-size: 11px;
    font-weight: 600;
    padding: 4px 10px;
    border-radius: 999px;
  }
  .cat-Filme { background: var(--filme-bg); color: var(--filme-ink); }
  .cat-Seriale { background: var(--seriale-bg); color: var(--seriale-ink); }
  .cat-Desene { background: var(--desene-bg); color: var(--desene-ink); }
  .cat-General { background: var(--general-bg); color: var(--general-ink); }

  .files-chip {
    background: var(--chip-bg);
    border: none;
    color: var(--ink);
    font-family: inherit;
    font-size: 11px;
    font-weight: 500;
    padding: 4px 10px;
    border-radius: 999px;
    cursor: pointer;
    transition: background 0.15s ease, transform 0.15s ease;
  }
  .files-chip:hover { background: var(--chip-hover); }
  .files-chip:active { transform: scale(0.97); }

  .card-actions {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-shrink: 0;
  }

  .circle-btn {
    width: 34px;
    height: 34px;
    border-radius: 50%;
    border: none;
    background: var(--chip-bg);
    color: var(--ink);
    display: inline-flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    font-size: 13px;
    transition: transform 0.15s ease, background 0.15s ease;
  }
  .circle-btn:hover { background: var(--chip-hover); }
  .circle-btn:active { transform: scale(0.94); }
  .circle-btn.btn-play {
    background: var(--accent-soft);
    color: var(--accent);
  }
  .circle-btn.btn-del {
    background: var(--general-bg);
    color: var(--general-ink);
  }

  .empty {
    background: var(--card);
    border: 1px dashed var(--card-border);
    border-radius: 22px;
    padding: 36px 20px;
    text-align: center;
    color: var(--muted);
    font-size: 13px;
  }

  .oneui-dock {
    position: fixed;
    bottom: 20px;
    left: 50%;
    transform: translateX(-50%);
    z-index: 40;
    display: flex;
    align-items: center;
    gap: 10px;
    max-width: calc(100vw - 24px);
  }

  .oneui-pill-group {
    position: relative;
    display: grid;
    grid-template-columns: 1fr 1fr;
    padding: 4px;
    border-radius: 999px;
    background: var(--dock-bg);
    backdrop-filter: blur(22px) saturate(160%);
    -webkit-backdrop-filter: blur(22px) saturate(160%);
    border: 1px solid var(--dock-border);
    box-shadow: var(--dock-shadow);
    overflow: hidden;
  }

  .oneui-dock-thumb {
    position: absolute;
    top: 4px;
    bottom: 4px;
    left: 4px;
    width: calc((100% - 8px) / 2);
    border-radius: 999px;
    background: var(--dock-thumb-bg);
    box-shadow: var(--dock-thumb-shadow);
    transition: transform 0.28s cubic-bezier(0.22, 1, 0.36, 1);
    pointer-events: none;
  }

  .oneui-tab {
    position: relative;
    z-index: 1;
    border: none;
    background: transparent;
    color: var(--muted);
    font-family: inherit;
    font-size: 13px;
    font-weight: 600;
    padding: 9px 18px;
    border-radius: 999px;
    cursor: pointer;
    white-space: nowrap;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 6px;
    transition: color 0.18s ease, transform 0.15s ease;
  }
  .oneui-tab:active { transform: scale(0.97); }
  .oneui-tab.active { color: var(--dock-pill-ink); font-weight: 700; }

  .oneui-fab {
    width: 52px;
    height: 52px;
    border-radius: 50%;
    border: none;
    background: var(--fab-bg);
    box-shadow: var(--fab-shadow);
    color: #FFFFFF;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    flex-shrink: 0;
    transition: transform 0.16s ease, filter 0.16s ease;
  }
  .oneui-fab:hover { transform: scale(1.05); filter: brightness(1.06); }
  .oneui-fab:active { transform: scale(0.95); }

  /* Modals */
  .backdrop {
    position: fixed;
    inset: 0;
    background: rgba(0, 0, 0, 0.65);
    backdrop-filter: blur(10px);
    -webkit-backdrop-filter: blur(10px);
    display: none;
    align-items: center;
    justify-content: center;
    padding: 16px;
    z-index: 60;
    overscroll-behavior: contain;
  }
  .backdrop.open { display: flex; }

  .modal {
    width: 100%;
    max-width: 480px;
    background: var(--sheet);
    backdrop-filter: blur(28px) saturate(175%);
    -webkit-backdrop-filter: blur(28px) saturate(175%);
    border: 1px solid var(--card-border);
    box-shadow: var(--card-highlight), 0 24px 60px rgba(0, 0, 0, 0.6);
    border-radius: 26px;
    padding: 22px;
    display: flex;
    flex-direction: column;
    gap: 14px;
    max-height: 88vh;
    overflow-y: auto;
  }

  .modal-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
  }
  .modal-head h2 { font-size: 18px; font-weight: 700; }

  .dropzone {
    border: 1.5px dashed var(--accent-border);
    background: var(--chip-bg);
    border-radius: 18px;
    padding: 22px;
    text-align: center;
    color: var(--muted);
    font-size: 13px;
    cursor: pointer;
  }
  .dropzone.drag { border-color: var(--accent); background: var(--accent-soft); }

  input[type="text"],
  input[type="number"],
  input[type="password"],
  input[type="url"],
  input[type="search"],
  .modal textarea,
  textarea.magnet-textarea {
    width: 100%;
    box-sizing: border-box;
    background: var(--chip-bg);
    border: none;
    color: var(--ink);
    font-family: inherit;
    font-size: 13px;
    padding: 11px 14px;
    border-radius: 14px;
    outline: none;
    color-scheme: light;
    transition: box-shadow 0.15s ease, background-color 0.15s ease;
  }
  [data-theme="dark"] input[type="text"],
  [data-theme="dark"] input[type="number"],
  [data-theme="dark"] input[type="password"],
  [data-theme="dark"] input[type="url"],
  [data-theme="dark"] input[type="search"],
  [data-theme="dark"] .modal textarea,
  [data-theme="dark"] textarea.magnet-textarea {
    color-scheme: dark;
  }
  input[type="text"]::placeholder,
  input[type="number"]::placeholder,
  input[type="password"]::placeholder,
  input[type="url"]::placeholder,
  input[type="search"]::placeholder,
  .modal textarea::placeholder,
  textarea.magnet-textarea::placeholder {
    color: var(--muted);
    opacity: 0.96;
  }
  input[type="number"] { font-variant-numeric: tabular-nums; }
  input[type="text"]:focus,
  input[type="number"]:focus,
  input[type="password"]:focus,
  input[type="url"]:focus,
  input[type="search"]:focus,
  .modal textarea:focus,
  textarea.magnet-textarea:focus { box-shadow: 0 0 0 2px var(--accent); }
  textarea.magnet-textarea {
    resize: vertical;
    min-height: 46px;
    max-height: 110px;
    line-height: 1.45;
    display: block;
  }
  .bulk-magnet-badge {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    align-self: flex-start;
    padding: 5px 12px;
    border-radius: 999px;
    border: none;
    background: var(--accent-soft);
    color: var(--dl-color);
    font-size: 12px;
    font-weight: 600;
    margin-top: -6px;
  }

  .cat-picker { display: flex; gap: 8px; flex-wrap: wrap; }
  .cat-choice { border: 1px solid transparent; cursor: pointer; opacity: 0.72; }
  .cat-choice.selected { opacity: 1; border-color: var(--ink); }

  .primary-btn {
    width: 100%;
    border: none;
    background: var(--accent-btn);
    color: var(--accent-btn-ink);
    font-family: inherit;
    font-size: 14px;
    font-weight: 600;
    padding: 12px;
    border-radius: 999px;
    cursor: pointer;
  }

  .outline-btn {
    width: 100%;
    border: 1px solid var(--hairline);
    background: var(--chip-bg);
    color: var(--ink);
    font-family: inherit;
    font-size: 13px;
    font-weight: 500;
    padding: 11px;
    border-radius: 999px;
    cursor: pointer;
  }
  .outline-btn.danger { color: var(--general-ink); border-color: rgba(244, 63, 94, 0.35); }

  .file-list {
    display: flex;
    flex-direction: column;
    gap: 8px;
    max-height: 300px;
    overflow-y: auto;
    -webkit-overflow-scrolling: touch;
    overscroll-behavior: contain;
    touch-action: pan-y;
  }
  .file-row {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 8px 10px;
    border-radius: 12px;
    background: var(--chip-bg);
    font-size: 12px;
  }

  /* Interactive Telemetry Pill & Toast */
  .telemetry-pill:hover {
    background: var(--accent-soft);
  }
  .dest-chip-btn {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    background: var(--chip-bg);
    border: 1px solid var(--hairline);
    color: var(--ink);
    font-family: inherit;
    font-size: 12px;
    font-weight: 500;
    padding: 6px 12px;
    border-radius: 999px;
    cursor: pointer;
    max-width: 100%;
    transition: border-color 0.15s ease;
  }
  .dest-chip-btn:hover { border-color: var(--accent); }
  .dest-chip-btn span.dest-path-txt {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .toast-pill {
    position: fixed;
    top: 18px;
    left: 50%;
    transform: translateX(-50%) translateY(-16px);
    z-index: 120;
    background: var(--sheet);
    border: 1px solid var(--accent-border);
    color: var(--ink);
    padding: 10px 18px;
    border-radius: 999px;
    font-size: 13px;
    font-weight: 600;
    box-shadow: 0 12px 32px rgba(0,0,0,0.45);
    backdrop-filter: blur(20px);
    opacity: 0;
    pointer-events: none;
    transition: opacity 0.2s ease, transform 0.2s ease;
  }
  .toast-pill.show {
    opacity: 1;
    transform: translateX(-50%) translateY(0);
  }
  .toast-pill.has-action {
    display: inline-flex;
    align-items: center;
    gap: 10px;
    pointer-events: auto;
    padding-right: 8px;
  }
  .toast-action-btn {
    border: 1px solid var(--accent-border);
    background: var(--accent-soft);
    color: var(--accent);
    font-family: inherit;
    font-size: 12px;
    font-weight: 700;
    padding: 5px 11px;
    border-radius: 999px;
    cursor: pointer;
    white-space: nowrap;
    transition: background 0.15s ease, transform 0.12s ease;
  }
  .toast-action-btn:hover { background: var(--accent-btn); color: var(--accent-btn-ink); border-color: var(--accent-btn); }
  .toast-action-btn:active { transform: scale(0.96); }
  .toast-pill.err { border-color: #EF4444; color: #FCA5A5; }
  @keyframes torrentJumpPulse {
    0% { box-shadow: 0 0 0 0 rgba(16, 185, 129, 0.55), var(--card-shadow); }
    50% { box-shadow: 0 0 0 5px rgba(16, 185, 129, 0.25), var(--card-shadow); }
    100% { box-shadow: var(--card-highlight), var(--card-shadow); }
  }
  .card.torrent-highlight-pulse {
    animation: torrentJumpPulse 1.3s ease-out 2;
    border-color: var(--mint-ink, #10b981);
  }

  /* Dual-mode Expressive Modals (#fsBrowserModal & #filesModal) */
  #filesModal { z-index: 70; }
  #detailModal { z-index: 75; }
  #filelistDetailsModal { z-index: 76; }
  #filelistLoadModal { z-index: 78; }
  #fsBrowserModal { z-index: 80; }
  #settingsModal { z-index: 85; }
  .browse-source-track {
    position: relative;
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    height: 44px;
    padding: 4px;
    border-radius: 999px;
    background: var(--filter-track);
    border: none;
    max-width: 320px;
    margin-bottom: 14px;
  }
  .browse-source-thumb {
    position: absolute;
    top: 4px;
    bottom: 4px;
    left: 4px;
    width: calc((100% - 8px) / 2);
    border-radius: 999px;
    background: var(--filter-thumb);
    box-shadow: var(--filter-thumb-shadow);
    transition: transform 0.28s cubic-bezier(0.22, 1, 0.36, 1);
    pointer-events: none;
  }
  .browse-source-btn {
    position: relative;
    z-index: 1;
    border: none;
    background: transparent;
    color: var(--muted);
    opacity: 0.88;
    font-family: inherit;
    font-size: 13px;
    font-weight: 600;
    border-radius: 999px;
    cursor: pointer;
    transition: color 0.18s ease, opacity 0.18s ease;
  }
  .browse-source-btn.active {
    color: var(--ink);
    opacity: 1;
    font-weight: 700;
  }
  .fl-chip-strip {
    display: flex;
    align-items: center;
    gap: 8px;
    overflow-x: auto;
    overflow-y: hidden;
    padding: 2px 2px 8px 2px;
    scrollbar-width: none;
    -webkit-overflow-scrolling: touch;
    touch-action: pan-x pan-y;
  }
  .fl-chip-strip::-webkit-scrollbar { display: none; }
  .fl-chip {
    flex-shrink: 0;
    border: none;
    background: var(--chip-bg);
    color: var(--muted);
    font-family: inherit;
    font-size: 12px;
    font-weight: 600;
    padding: 7px 13px;
    border-radius: 999px;
    cursor: pointer;
    transition: background 0.15s ease, color 0.15s ease, transform 0.12s ease;
  }
  .fl-chip:hover { background: var(--chip-hover); color: var(--ink); }
  .fl-chip:active { transform: scale(0.96); }
  .fl-chip.active {
    background: var(--accent-soft);
    color: var(--mint-ink);
    font-weight: 700;
  }
  [data-theme="dark"] .fl-chip.active {
    color: var(--accent);
  }
  .fl-chip.fl-free.active {
    background: rgba(16, 185, 129, 0.16);
    color: var(--mint-ink);
  }
  .fl-controls-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    flex-wrap: wrap;
    margin-bottom: 10px;
  }
  .fl-dest-bar {
    display: flex;
    align-items: center;
    gap: 6px;
    flex-wrap: wrap;
  }
  .fl-badge {
    display: inline-flex;
    align-items: center;
    padding: 2px 7px;
    border-radius: 999px;
    font-size: 11px;
    font-weight: 700;
    letter-spacing: 0.02em;
    line-height: 1.3;
  }
  .fl-badge-fl { background: rgba(16, 185, 129, 0.16); color: var(--mint-ink); }
  .fl-badge-2x { background: rgba(6, 182, 212, 0.16); color: #22D3EE; }
  [data-theme="light"] .fl-badge-2x { color: #0E7490; }
  .fl-badge-int { background: rgba(245, 158, 11, 0.18); color: #FBBF24; }
  [data-theme="light"] .fl-badge-int { color: #B45309; }
  .fl-badge-tech { background: var(--chip-bg); color: var(--muted); font-weight: 600; }
  .card[data-fl-card-idx]:hover .fl-badge-tech { background: rgba(255, 255, 255, 0.12); border: 1px solid rgba(255, 255, 255, 0.08); }
  [data-theme="light"] .card[data-fl-card-idx]:hover .fl-badge-tech { background: #FFFFFF; border: 1px solid rgba(0, 0, 0, 0.06); color: var(--ink); }
  .fl-raw-sub {
    font-size: 11px;
    color: var(--muted);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    margin-top: 2px;
    opacity: 0.85;
  }
  .fl-load-btn {
    border: none;
    background: var(--accent-btn);
    color: var(--accent-btn-ink);
    font-family: inherit;
    font-size: 12.5px;
    font-weight: 700;
    min-height: 40px;
    padding: 0 18px;
    border-radius: 999px;
    cursor: pointer;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 6px;
    transition: opacity 0.15s ease, transform 0.14s ease, background 0.2s ease, box-shadow 0.14s ease;
    white-space: nowrap;
    box-shadow: 0 2px 8px rgba(5, 150, 105, 0.22);
  }
  [data-theme="dark"] .fl-load-btn {
    box-shadow: 0 2px 10px rgba(2, 132, 199, 0.28);
  }
  .fl-load-btn:hover:not(:disabled) {
    transform: translateY(-1px);
    box-shadow: 0 5px 14px rgba(5, 150, 105, 0.30);
  }
  [data-theme="dark"] .fl-load-btn:hover:not(:disabled) {
    box-shadow: 0 5px 16px rgba(2, 132, 199, 0.40);
  }
  .fl-load-btn:active { transform: scale(0.96); }
  .fl-load-btn:disabled { opacity: 0.78; cursor: default; box-shadow: none; }
  .fl-load-btn.loaded {
    background: rgba(16, 185, 129, 0.14);
    color: var(--mint-ink);
    border: 1px solid rgba(16, 185, 129, 0.32);
    box-shadow: none;
  }
  .fl-load-btn.loaded:hover:not(:disabled) {
    background: rgba(16, 185, 129, 0.24);
    box-shadow: 0 3px 10px rgba(16, 185, 129, 0.20);
  }
  .fl-spinner {
    width: 12px;
    height: 12px;
    border: 2px solid rgba(255, 255, 255, 0.35);
    border-top-color: #FFFFFF;
    border-radius: 50%;
    animation: flSpin 0.7s linear infinite;
  }
  @keyframes flSpin { to { transform: rotate(360deg); } }
  .fl-status-pill {
    display: inline-flex;
    align-items: center;
    padding: 3px 9px;
    border-radius: 999px;
    font-size: 11px;
    font-weight: 700;
  }
  .fl-status-pill.ok { background: rgba(16, 185, 129, 0.16); color: var(--mint-ink); }
  .fl-status-pill.off { background: var(--chip-hover); color: var(--muted); }
  .fl-settings-card {
    background: var(--chip-bg);
    border: none;
    border-radius: 16px;
    padding: 13px;
    margin-top: 12px;
    display: flex;
    flex-direction: column;
    gap: 10px;
  }
  .fl-settings-card input[type="text"],
  .fl-settings-card input[type="password"],
  .fl-settings-card input[type="number"],
  .fl-settings-card input[type="url"],
  .fl-settings-card input[type="search"] {
    background: #FFFFFF;
    box-shadow: 0 1px 2px rgba(24, 24, 27, 0.06), inset 0 0 0 1px rgba(24, 24, 27, 0.08);
  }
  [data-theme="dark"] .fl-settings-card input[type="text"],
  [data-theme="dark"] .fl-settings-card input[type="password"],
  [data-theme="dark"] .fl-settings-card input[type="number"],
  [data-theme="dark"] .fl-settings-card input[type="url"],
  [data-theme="dark"] .fl-settings-card input[type="search"] {
    background: #070B14;
    box-shadow: inset 0 1px 2px rgba(0, 0, 0, 0.45), inset 0 0 0 1px rgba(255, 255, 255, 0.12);
  }
  .fl-settings-card input[type="text"]:focus,
  .fl-settings-card input[type="password"]:focus,
  .fl-settings-card input[type="number"]:focus,
  .fl-settings-card input[type="url"]:focus,
  .fl-settings-card input[type="search"]:focus {
    box-shadow: 0 0 0 2px var(--accent);
  }
  .fl-settings-msg {
    font-size: 12px;
    font-weight: 600;
    min-height: 16px;
  }
  .fl-settings-msg.ok { color: var(--mint-ink); }
  .fl-settings-msg.err { color: #F87171; }
  #cmdPalette { z-index: 95; align-items: flex-start; padding-top: 10vh; }

  .turtle-pill {
    display: inline-flex; align-items: center; gap: 6px;
    padding: 6px 12px; border-radius: 999px;
    border: none; background: var(--hdr-pill-bg);
    box-shadow: var(--hdr-pill-shadow);
    color: var(--muted); font-size: 12px; font-weight: 600;
    cursor: pointer; transition: transform 0.15s ease, color 0.15s ease;
  }
  .turtle-pill:hover { color: var(--ink); }
  .turtle-pill:active { transform: scale(0.97); }
  .turtle-pill.active {
    background: rgba(245, 158, 11, 0.16);
    border-color: rgba(245, 158, 11, 0.55);
    color: #fbbf24;
  }
  [data-theme="light"] .turtle-pill.active {
    background: rgba(217, 119, 6, 0.14);
    border-color: rgba(217, 119, 6, 0.45);
    color: #b45309;
  }
  .cmdk-pill {
    display: inline-flex; align-items: center; gap: 4px;
    padding: 6px 11px; border-radius: 999px;
    border: none; background: var(--hdr-pill-bg);
    box-shadow: var(--hdr-pill-shadow);
    color: var(--muted); font-size: 11.5px; font-weight: 600;
    cursor: pointer; transition: transform 0.15s ease, color 0.15s ease;
  }
  .cmdk-pill:hover { color: var(--ink); }
  .cmdk-pill:active { transform: scale(0.97); }
  @media (max-width: 640px) { .cmdk-pill { display: none; } }

  .vol-strip {
    display: grid; grid-template-columns: repeat(auto-fit, minmax(210px, 1fr));
    gap: 8px; margin-bottom: 10px;
  }
  .vol-card {
    background: rgba(255,255,255,0.03);
    border: 1px solid var(--border);
    border-radius: 14px; padding: 9px 11px;
    cursor: pointer; transition: border-color 0.2s ease, transform 0.15s ease;
  }
  [data-theme="light"] .vol-card { background: rgba(15,23,42,0.03); }
  .vol-card:hover { border-color: var(--accent); transform: translateY(-1px); }
  .vol-card-top { display: flex; justify-content: space-between; align-items: center; gap: 8px; margin-bottom: 5px; }
  .vol-label { font-size: 12px; font-weight: 700; color: var(--text); }
  .vol-stat { font-size: 11px; color: var(--muted); }
  .vol-bar-track { height: 5px; border-radius: 999px; background: var(--border); overflow: hidden; margin-bottom: 6px; }
  .vol-bar-fill { height: 100%; border-radius: 999px; background: var(--accent); transition: width 0.3s ease; }
  .vol-bar-fill.warn { background: #f59e0b; }
  .vol-bar-fill.crit { background: #ef4444; }
  .vol-cats { display: flex; flex-wrap: wrap; gap: 4px; align-items: center; }
  .vol-cat-chip {
    font-size: 10px; padding: 2px 6px; border-radius: 999px;
    background: var(--surface); border: 1px solid var(--border); color: var(--muted);
  }
  .temp-chip {
    display: inline-flex; align-items: center; gap: 4px;
    font-size: 11px; font-weight: 700; padding: 3px 8px; border-radius: 999px;
    border: 1px solid var(--border);
  }
  .temp-chip.cool { color: #065F46; background: rgba(16,185,129,0.14); border-color: rgba(4,120,87,0.30); }
  .temp-chip.warm { color: #92400E; background: rgba(245,158,11,0.16); border-color: rgba(180,83,9,0.32); }
  .temp-chip.hot { color: #991B1B; background: rgba(239,68,68,0.15); border-color: rgba(185,28,28,0.34); }
  [data-theme="dark"] .temp-chip.cool { color: #34D399; background: rgba(16,185,129,0.12); border-color: rgba(16,185,129,0.3); }
  [data-theme="dark"] .temp-chip.warm { color: #FBBF24; background: rgba(245,158,11,0.14); border-color: rgba(245,158,11,0.35); }
  [data-theme="dark"] .temp-chip.hot { color: #F87171; background: rgba(239,68,68,0.15); border-color: rgba(239,68,68,0.38); }

  .detail-bento {
    display: grid; grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 10px; margin: 12px 0;
  }
  .detail-tile {
    background: var(--chip-bg); border: none;
    border-radius: 16px; padding: 11px 13px;
  }
  .detail-tile-lbl { font-size: 11px; color: var(--muted); margin-bottom: 4px; text-transform: uppercase; letter-spacing: 0.04em; }
  .detail-tile-val { font-size: 14px; font-weight: 700; color: var(--text); }
  .detail-dest-pill {
    display: flex; align-items: center; justify-content: space-between; gap: 8px;
    width: 100%; text-align: left; padding: 10px 12px; border-radius: 14px;
    border: 1px solid var(--border); background: var(--surface); color: var(--text);
    cursor: pointer; font-size: 12px; word-break: break-all; margin: 8px 0 12px;
  }
  .detail-dest-pill:hover { border-color: var(--accent); }
  .detail-toggle-row {
    display: flex; align-items: center; justify-content: space-between; gap: 12px;
    width: 100%; text-align: left; padding: 11px 13px; border-radius: 16px;
    border: none; background: var(--chip-bg); color: var(--text);
    cursor: pointer; margin: 0 0 12px; transition: background 0.16s ease, transform 0.12s ease;
  }
  .detail-toggle-row:hover { background: var(--chip-hover); }
  .detail-toggle-row:active { transform: scale(0.99); }
  .tonal-switch {
    position: relative; width: 42px; height: 24px; border-radius: 999px;
    background: var(--track-bg); flex-shrink: 0; transition: background 0.18s ease;
  }
  .tonal-switch::after {
    content: ''; position: absolute; top: 3px; left: 3px; width: 18px; height: 18px;
    border-radius: 50%; background: var(--ink); opacity: 0.75;
    transition: transform 0.18s ease, background 0.18s ease, opacity 0.18s ease;
  }
  .tonal-switch.on { background: var(--accent); }
  .tonal-switch.on::after { transform: translateX(18px); background: #FFFFFF; opacity: 1; }
  .seq-chip {
    display: inline-flex; align-items: center; padding: 2px 7px; border-radius: 999px;
    font-size: 11px; font-weight: 700; letter-spacing: 0.04em;
    background: var(--accent-soft); color: var(--accent);
  }
  .tracker-list { display: flex; flex-direction: column; gap: 5px; max-height: 140px; overflow-y: auto; -webkit-overflow-scrolling: touch; overscroll-behavior: contain; touch-action: pan-y; }
  .tracker-row {
    font-size: 11.5px; padding: 6px 9px; border-radius: 10px;
    background: rgba(255,255,255,0.025); border: 1px solid var(--border);
    color: var(--muted); word-break: break-all;
  }
  [data-theme="light"] .tracker-row { background: rgba(15,23,42,0.025); }

  #globalDropOverlay {
    position: fixed; inset: 0; z-index: 120; display: none;
    align-items: center; justify-content: center;
    background: rgba(8, 10, 16, 0.76); backdrop-filter: blur(18px);
    -webkit-backdrop-filter: blur(18px);
    pointer-events: none;
  }
  #globalDropOverlay.open { display: flex; }
  .global-drop-card {
    padding: 36px 44px; border-radius: 28px;
    border: 2px dashed var(--accent);
    background: var(--surface); text-align: center;
    box-shadow: 0 24px 60px rgba(0,0,0,0.45);
  }

  .cmdk-box {
    width: 100%; max-width: 560px; border-radius: 22px;
    background: var(--surface); border: 1px solid var(--border);
    box-shadow: 0 24px 60px rgba(0,0,0,0.5); overflow: hidden;
  }
  .cmdk-input-wrap { padding: 14px 16px; border-bottom: 1px solid var(--border); }
  .cmdk-input {
    width: 100%; border: none !important; background: transparent !important;
    outline: none; font-size: 15px; color: var(--text); padding: 0 !important;
  }
  .cmdk-input:focus { box-shadow: none !important; }
  .cmdk-list { max-height: 340px; overflow-y: auto; -webkit-overflow-scrolling: touch; overscroll-behavior: contain; touch-action: pan-y; padding: 8px; display: flex; flex-direction: column; gap: 4px; }
  .cmdk-item {
    display: flex; align-items: center; justify-content: space-between; gap: 10px;
    padding: 10px 12px; border-radius: 12px; cursor: pointer;
    border: 1px solid transparent; background: transparent; color: var(--text);
    text-align: left; width: 100%;
  }
  .cmdk-item:hover, .cmdk-item.active {
    background: rgba(99, 102, 241, 0.14);
    border-color: rgba(99, 102, 241, 0.35);
  }
  .cmdk-sub { font-size: 11px; color: var(--muted); }
  .modal.modal-wide {
    max-width: 680px;
    max-height: 85vh;
    max-height: 85dvh;
    min-height: 0;
    display: flex;
    flex-direction: column;
    border-radius: 24px;
    padding: 0;
    overflow: hidden;
    gap: 0;
  }
  .modal.modal-files {
    max-width: 720px;
    max-height: 85vh;
    max-height: 85dvh;
    min-height: 0;
    display: flex;
    flex-direction: column;
    border-radius: 24px;
    padding: 0;
    overflow: hidden;
    gap: 0;
  }
  .modal.modal-load-opts {
    max-width: 540px;
    max-height: 88vh;
    max-height: 88dvh;
    min-height: 0;
    display: flex;
    flex-direction: column;
    border-radius: 26px;
    padding: 0;
    overflow: hidden;
    gap: 0;
  }
  .modal-sticky-head {
    padding: 18px 22px 12px;
    border-bottom: 1px solid var(--hairline);
    display: flex;
    flex-direction: column;
    gap: 10px;
    flex-shrink: 0;
  }
  .modal-scroll-body {
    flex: 1 1 auto;
    min-height: 0;
    overflow-y: auto;
    -webkit-overflow-scrolling: touch;
    overscroll-behavior: contain;
    touch-action: pan-y;
    padding: 14px 22px;
    display: flex;
    flex-direction: column;
    gap: 12px;
  }
  .modal-sticky-foot {
    padding: 14px 22px;
    border-top: 1px solid var(--hairline);
    background: var(--sheet);
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    flex-shrink: 0;
    flex-wrap: wrap;
  }

  /* Folder Browser UI */
  .fs-roots-row {
    display: flex;
    gap: 6px;
    flex-wrap: nowrap;
    overflow-x: auto;
    overflow-y: hidden;
    scrollbar-width: none;
    -webkit-overflow-scrolling: touch;
    touch-action: pan-x pan-y;
    padding-bottom: 2px;
  }
  .fs-roots-row::-webkit-scrollbar { display: none; }
  .fs-roots-row .filter-pill { flex-shrink: 0; padding: 6px 12px; font-size: 12px; }
  .fs-nav-row { display: flex; align-items: center; gap: 8px; flex-wrap: nowrap; min-width: 0; }
  .fs-up-btn {
    width: 32px; height: 32px; border-radius: 10px;
    border: 1px solid var(--hairline); background: var(--chip-bg);
    color: var(--ink); font-weight: 700; cursor: pointer;
    display: inline-flex; align-items: center; justify-content: center; flex-shrink: 0;
  }
  .fs-up-btn:disabled { opacity: 0.35; cursor: not-allowed; }
  .fs-breadcrumbs { display: flex; align-items: center; gap: 3px; flex-wrap: wrap; font-size: 12px; min-width: 0; flex: 1; }
  .fs-crumb {
    border: none; background: transparent; color: var(--muted);
    font-family: inherit; font-size: 12px; font-weight: 500;
    padding: 4px 7px; border-radius: 8px; cursor: pointer;
    max-width: 180px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap;
  }
  .fs-crumb:hover { background: var(--chip-bg); color: var(--ink); }
  .fs-crumb.active { color: var(--ink); font-weight: 700; background: var(--chip-bg); }
  .fs-mkdir-bar {
    display: flex; align-items: center; gap: 8px;
    padding: 8px 10px; border-radius: 14px;
    background: var(--chip-bg); border: 1px solid var(--accent-border);
  }
  .fs-section-lbl {
    font-size: 11px; font-weight: 700; letter-spacing: 0.06em;
    color: var(--muted); text-transform: uppercase; margin-bottom: 6px;
    display: flex; align-items: center; justify-content: space-between; gap: 8px;
  }
  .fs-group-card {
    background: var(--card-solid); border: 1px solid var(--card-border);
    border-radius: 16px; overflow: hidden;
  }
  .fs-dir-row {
    display: flex; align-items: center; gap: 10px;
    padding: 11px 14px; cursor: pointer;
    border-bottom: 1px solid var(--hairline);
    transition: background 0.12s ease;
    background: transparent;
    width: 100%;
    text-align: left;
    border-left: none;
    border-right: none;
    border-top: none;
    color: var(--ink);
    font-family: inherit;
    font-size: 13px;
  }
  .fs-dir-row:last-child { border-bottom: none; }
  .fs-dir-row:hover { background: var(--accent-soft); }
  .fs-dir-row.highlight { background: var(--accent-soft); }
  .fs-vol-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
    gap: 10px;
  }
  .fs-vol-card {
    background: var(--card-solid);
    border: 1px solid var(--card-border);
    border-radius: 16px;
    padding: 12px 14px;
    cursor: pointer;
    text-align: left;
    width: 100%;
    color: var(--ink);
    font-family: inherit;
    transition: border-color 0.15s ease, background 0.15s ease, transform 0.12s ease;
  }
  .fs-vol-card:hover { border-color: var(--accent); background: var(--accent-soft); }
  .fs-vol-card:active { transform: scale(0.99); }
  .fs-vol-path {
    font-size: 11px;
    color: var(--muted);
    margin: 2px 0 7px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .fs-meta-pill {
    font-size: 10.5px;
    font-weight: 600;
    padding: 2px 7px;
    border-radius: 999px;
    background: var(--chip-bg);
    color: var(--muted);
    white-space: nowrap;
    flex-shrink: 0;
  }
  .fs-file-group {
    background: var(--chip-bg); border: 1px solid var(--hairline);
    border-radius: 16px; overflow: hidden;
    opacity: 0.88;
  }
  .fs-file-row {
    display: flex; align-items: center; gap: 10px;
    padding: 8px 14px; border-bottom: 1px solid var(--hairline);
    font-size: 12px; color: var(--muted);
  }
  .fs-file-row:last-child { border-bottom: none; }
  .fs-muted-hint {
    font-size: 12px;
    color: var(--muted);
    padding: 10px 14px;
    border-radius: 14px;
    background: var(--chip-bg);
    border: 1px dashed var(--hairline);
  }
  .fs-new-btn {
    border: 1px solid var(--hairline);
    background: var(--chip-bg);
    color: var(--ink);
    font-family: inherit;
    font-size: 12px;
    font-weight: 600;
    padding: 6px 12px;
    border-radius: 999px;
    cursor: pointer;
    white-space: nowrap;
  }
  .fs-new-btn:hover:not(:disabled) { border-color: var(--accent); color: var(--accent); }
  .fs-new-btn:disabled { opacity: 0.38; cursor: not-allowed; }
  .primary-btn:disabled { opacity: 0.45; cursor: not-allowed; }

  /* FileList-style Tracker Category Emblems */
  .fl-result-main {
    display: flex;
    flex-direction: row;
    align-items: center;
    gap: 14px;
    min-width: 0;
    flex: 1;
    width: auto;
  }
  .fl-result-body {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: 3px;
  }
  .fl-result-title-row {
    display: flex;
    align-items: center;
    gap: 6px;
    min-width: 0;
  }
  .fl-result-title {
    font-size: 15px;
    font-weight: 700;
    color: var(--ink);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    min-width: 0;
    flex: 0 1 auto;
  }
  .fl-result-perks {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    flex-shrink: 0;
  }
  .fl-result-raw {
    font-size: 11.5px;
    color: var(--muted);
    opacity: 0.88;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    line-height: 1.3;
  }
  .fl-result-meta {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 6px 8px;
    font-size: 12px;
    color: var(--muted);
    margin-top: 2px;
  }
  .fl-meta-cat {
    color: var(--muted);
    font-weight: 500;
  }
  .fl-meta-size {
    color: var(--ink);
    font-weight: 700;
    font-variant-numeric: tabular-nums;
  }
  .fl-meta-seed {
    color: var(--mint-ink);
    font-weight: 700;
    font-variant-numeric: tabular-nums;
  }
  .fl-meta-leech {
    color: var(--muted);
    font-variant-numeric: tabular-nums;
  }
  .fl-result-action {
    flex-shrink: 0;
    margin-left: 14px;
    align-self: center;
    display: flex;
    align-items: center;
  }
  @media (max-width: 560px), (pointer: coarse) {
    .fl-load-btn {
      min-height: 44px;
      min-width: 84px;
    }
  }
  @media (max-width: 560px) {
    #flResultsList .card {
      flex-wrap: wrap;
      align-items: flex-start;
      gap: 10px 12px;
    }
    .fl-result-main {
      flex: 1 1 100%;
    }
    .fl-result-action {
      margin-left: auto;
    }
  }
  .fl-cat-col {
    width: 54px;
    flex-shrink: 0;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 3px;
    user-select: none;
    cursor: pointer;
    border-radius: 14px;
    padding: 2px;
    transition: transform 0.14s ease, filter 0.14s ease, box-shadow 0.14s ease;
  }
  .fl-cat-col:hover {
    transform: scale(1.05);
    box-shadow: 0 0 0 2px var(--accent-border);
  }
  .fl-cat-col:focus-visible {
    outline: none;
    box-shadow: 0 0 0 2px var(--accent);
  }
  .fl-cat-col.modal-tile { cursor: default; padding: 0; }
  .fl-cat-col.modal-tile:hover { transform: none; box-shadow: none; }
  .fl-cat-pill[data-fl-filter-cat] {
    cursor: pointer;
    transition: transform 0.12s ease, filter 0.12s ease, box-shadow 0.12s ease, border-color 0.12s ease;
  }
  .fl-cat-pill[data-fl-filter-cat]:hover {
    filter: brightness(1.1);
    transform: translateY(-1px);
    box-shadow: 0 2px 8px rgba(0, 0, 0, 0.18);
  }
  .fl-cat-pill[data-fl-filter-cat]:focus-visible {
    outline: none;
    box-shadow: 0 0 0 2px var(--accent);
  }
  .fl-cat-pill .fl-pill-filter-ico {
    width: 10px;
    height: 10px;
    flex-shrink: 0;
    opacity: 0.8;
  }
  .fl-meta-dl { color: var(--mint-ink, #0f766e); font-weight: 700; }
  [data-theme="dark"] .fl-meta-dl { color: #5eead4; }
  .fl-meta-extra { color: var(--muted); font-size: 11px; }
  .fl-result-subdesc { font-size: 11.5px; color: var(--muted); margin-top: 2px; line-height: 1.3; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .fl-sort-select {
    background: var(--surface);
    color: var(--ink);
    border: 1px solid var(--border);
    border-radius: 999px;
    padding: 5px 10px;
    font-size: 11.5px;
    font-weight: 600;
    cursor: pointer;
    outline: none;
  }
  .fl-active-cat-bar {
    display: none;
    align-items: center;
    gap: 8px;
    margin: 6px 0 8px;
  }
  .fl-active-cat-bar.visible { display: flex; }
  .fl-active-cat-chip {
    display: inline-flex;
    align-items: center;
    gap: 7px;
    padding: 4px 10px 4px 5px;
    border-radius: 999px;
    background: rgba(15, 118, 110, 0.12);
    border: 1px solid rgba(15, 118, 110, 0.32);
    color: var(--ink);
    font-size: 12px;
    font-weight: 700;
    cursor: pointer;
  }
  [data-theme="dark"] .fl-active-cat-chip {
    background: rgba(45, 212, 191, 0.14);
    border-color: rgba(45, 212, 191, 0.35);
    color: #f0fdfa;
  }
  .fl-active-cat-chip img { width: 20px; height: 20px; border-radius: 6px; display: block; }
  .fl-active-cat-chip .fl-chip-x { font-weight: 800; opacity: 0.72; margin-left: 2px; }
  .fl-active-cat-chip:hover .fl-chip-x { opacity: 1; }
  @keyframes flChipPulse {
    0% { box-shadow: 0 0 0 0 rgba(45, 212, 191, 0.55); transform: scale(1); }
    45% { box-shadow: 0 0 0 6px rgba(45, 212, 191, 0.12); transform: scale(1.04); }
    100% { box-shadow: 0 0 0 0 rgba(45, 212, 191, 0); transform: scale(1); }
  }
  .fl-active-cat-chip.pulse {
    animation: flChipPulse 0.65s ease-out 1;
  }
  .modal-fl-details { max-width: 720px; width: calc(100% - 24px); padding: 0; overflow: hidden; }
  .fl-det-hero {
    position: relative;
    min-height: 150px;
    padding: 18px 20px 14px;
    display: flex;
    gap: 16px;
    align-items: flex-end;
    background: linear-gradient(135deg, rgba(15,23,42,0.06), rgba(15,23,42,0.02));
    overflow: hidden;
  }
  [data-theme="dark"] .fl-det-hero {
    background: linear-gradient(135deg, rgba(255,255,255,0.05), rgba(0,0,0,0.4));
  }
  .fl-det-backdrop {
    position: absolute;
    inset: 0;
    background-size: cover;
    background-position: center;
    opacity: 0.22;
    filter: blur(2px);
    pointer-events: none;
  }
  .fl-det-backdrop-scrim {
    position: absolute;
    inset: 0;
    background: linear-gradient(to bottom, rgba(248,244,236,0.35), var(--surface, #fff));
    pointer-events: none;
  }
  [data-theme="dark"] .fl-det-backdrop-scrim {
    background: linear-gradient(to bottom, rgba(0,0,0,0.35), var(--surface, #0c0c0e));
  }
  .fl-det-poster {
    position: relative;
    z-index: 1;
    width: 96px;
    min-width: 96px;
    max-height: 144px;
    border-radius: 10px;
    object-fit: cover;
    box-shadow: 0 6px 18px rgba(0,0,0,0.28);
    background: rgba(128,128,128,0.14);
  }
  .fl-det-poster.wide { width: 156px; min-width: 156px; max-height: 92px; }
  .fl-det-head-info { position: relative; z-index: 1; flex: 1; min-width: 0; }
  .fl-det-title { font-size: 18px; font-weight: 800; line-height: 1.25; color: var(--ink); word-break: break-word; }
  .fl-det-raw { font-size: 11px; color: var(--muted); margin-top: 3px; word-break: break-all; }
  .fl-det-badges { display: flex; flex-wrap: wrap; gap: 6px; margin-top: 8px; align-items: center; }
  .fl-det-rating {
    display: inline-flex; align-items: center; gap: 4px;
    padding: 2px 8px; border-radius: 999px;
    font-size: 11.5px; font-weight: 800;
    background: #f59e0b26; color: #b45309; border: 1px solid #f59e0b55;
  }
  [data-theme="dark"] .fl-det-rating { color: #fcd34d; }
  .fl-det-genre {
    padding: 2px 8px; border-radius: 999px;
    font-size: 11px; font-weight: 600;
    background: rgba(128,128,128,0.12); color: var(--ink);
  }
  .fl-det-stats {
    display: flex; flex-wrap: wrap; gap: 8px 14px;
    padding: 10px 20px;
    border-top: 1px solid var(--border);
    border-bottom: 1px solid var(--border);
    font-size: 12px;
    align-items: center;
  }
  .fl-det-body { padding: 14px 20px 18px; display: flex; flex-direction: column; gap: 14px; }
  .fl-det-desc { font-size: 13.5px; line-height: 1.55; color: var(--ink); white-space: pre-line; }
  .fl-det-shots { display: grid; grid-template-columns: repeat(3, 1fr); gap: 8px; }
  .fl-det-shots img { width: 100%; height: 96px; object-fit: cover; border-radius: 8px; display: block; border: 1px solid var(--border); }
  .fl-det-specs { display: grid; grid-template-columns: repeat(auto-fill, minmax(190px, 1fr)); gap: 8px; }
  .fl-det-spec {
    padding: 8px 10px;
    border-radius: 9px;
    background: rgba(128,128,128,0.08);
    border: 1px solid var(--border);
  }
  .fl-det-spec-lbl { font-size: 10px; font-weight: 800; text-transform: uppercase; letter-spacing: 0.05em; color: var(--muted); }
  .fl-det-spec-val { font-size: 12px; color: var(--ink); margin-top: 2px; line-height: 1.35; word-break: break-word; }
  .fl-det-skel {
    height: 14px; border-radius: 6px;
    background: linear-gradient(90deg, rgba(128,128,128,0.12) 25%, rgba(128,128,128,0.22) 50%, rgba(128,128,128,0.12) 75%);
    background-size: 200% 100%;
    animation: flSkelPulse 1.2s ease-in-out infinite;
  }
  @keyframes flSkelPulse { 0% { background-position: 200% 0; } 100% { background-position: -200% 0; } }
  @media (max-width: 600px) {
    .fl-det-hero { flex-direction: column; align-items: flex-start; }
    .fl-det-shots { grid-template-columns: 1fr; }
  }
  .fl-cat-img {
    width: 48px;
    height: 48px;
    display: block;
    border-radius: 11px;
    filter: drop-shadow(0 2px 5px rgba(0, 0, 0, 0.22));
  }
  .fl-cat-caption {
    font-size: 9.5px;
    font-weight: 800;
    line-height: 1.05;
    letter-spacing: 0.03em;
    text-transform: uppercase;
    text-align: center;
    white-space: nowrap;
    max-width: 54px;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .fl-cat-col.modal-tile {
    width: 50px;
  }
  .fl-cat-col.modal-tile .fl-cat-img {
    width: 48px;
    height: 48px;
  }
  .fl-cat-pill {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    padding: 1px 7px;
    border-radius: 999px;
    font-size: 11px;
    font-weight: 700;
    line-height: 1.4;
    border: 1px solid transparent;
    white-space: nowrap;
  }
  .fl-cat-tile {
    width: 44px;
    height: 44px;
    min-width: 44px;
    border-radius: 12px;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    position: relative;
    overflow: hidden;
    flex-shrink: 0;
    color: #FFFFFF;
    font-weight: 800;
    letter-spacing: -0.02em;
    line-height: 1;
    user-select: none;
    text-shadow: 0 1px 2px rgba(0, 0, 0, 0.35);
    box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.28), 0 2px 6px rgba(0, 0, 0, 0.16);
  }
  .fl-cat-tile.has-ro {
    padding-bottom: 10px;
  }
  .fl-cat-main {
    font-size: 13.5px;
    font-weight: 800;
    line-height: 1;
  }
  .fl-cat-tile.sm-text .fl-cat-main {
    font-size: 9.5px;
    letter-spacing: 0.01em;
  }
  .fl-cat-sub {
    font-size: 8.5px;
    font-weight: 800;
    letter-spacing: 0.04em;
    opacity: 0.94;
    margin-top: 2px;
    line-height: 1;
  }
  .fl-cat-ro {
    position: absolute;
    bottom: 0;
    left: 0;
    right: 0;
    font-size: 7.5px;
    font-weight: 800;
    letter-spacing: 0.08em;
    line-height: 11px;
    text-align: center;
    background: linear-gradient(90deg, #DC2626 0%, #B91C1C 100%);
    color: #FDE047;
    border-top: 1px solid rgba(253, 224, 71, 0.5);
    text-shadow: none;
  }
  .fl-cat-tile.modal-tile {
    width: 34px;
    height: 34px;
    min-width: 34px;
    border-radius: 9px;
  }
  .fl-cat-tile.modal-tile .fl-cat-main { font-size: 11.5px; }
  .fl-cat-tile.modal-tile.sm-text .fl-cat-main { font-size: 8.5px; }
  .fl-cat-tile.modal-tile .fl-cat-sub { font-size: 7.5px; margin-top: 1px; }
  .fl-cat-tile.modal-tile .fl-cat-ro { font-size: 6.5px; line-height: 9px; }
  .fl-cat-tile.modal-tile.has-ro { padding-bottom: 7px; }

  /* FileList Load Options Modal (#filelistLoadModal) */
  .fl-load-hero {
    background: var(--chip-bg);
    border: 1px solid var(--hairline);
    border-radius: 18px;
    padding: 13px 14px;
    display: flex;
    flex-direction: column;
    gap: 5px;
  }
  .fl-load-title {
    font-size: 16px;
    font-weight: 700;
    color: var(--ink);
    line-height: 1.3;
    word-break: break-word;
  }
  .fl-load-raw {
    font-size: 11px;
    color: var(--muted);
    word-break: break-all;
    line-height: 1.35;
  }
  .fl-load-stats {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 6px;
    font-size: 11.5px;
    color: var(--muted);
    margin-top: 3px;
  }
  .fl-load-lbl {
    font-size: 11px;
    font-weight: 700;
    letter-spacing: 0.06em;
    text-transform: uppercase;
    color: var(--muted);
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    margin-bottom: 6px;
  }
  .fl-load-folder-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    background: var(--chip-bg);
    border: 1px solid var(--hairline);
    border-radius: 16px;
    padding: 10px 12px;
    flex-wrap: wrap;
  }
  .fl-load-path-wrap {
    flex: 1;
    min-width: 170px;
    display: flex;
    flex-direction: column;
    gap: 3px;
  }
  .fl-load-path {
    font-size: 12px;
    font-weight: 600;
    color: var(--ink);
    word-break: break-all;
    line-height: 1.35;
  }
  .fl-load-path-meta {
    display: flex;
    align-items: center;
    gap: 6px;
    flex-wrap: wrap;
    font-size: 11px;
    color: var(--muted);
  }
  .fl-load-custom-tag {
    display: inline-flex;
    align-items: center;
    padding: 1px 7px;
    border-radius: 999px;
    font-size: 11px;
    font-weight: 700;
    background: var(--accent-soft);
    color: var(--mint-ink);
  }
  [data-theme="dark"] .fl-load-custom-tag {
    color: var(--accent);
  }
  .fl-load-reset-btn {
    border: none;
    background: transparent;
    color: var(--accent);
    font-family: inherit;
    font-size: 11px;
    font-weight: 600;
    cursor: pointer;
    padding: 0;
    text-decoration: underline;
  }
  .fl-browse-btn {
    border: 1px solid var(--accent-border);
    background: var(--accent-soft);
    color: var(--mint-ink);
    font-family: inherit;
    font-size: 12.5px;
    font-weight: 700;
    padding: 8px 14px;
    border-radius: 999px;
    cursor: pointer;
    white-space: nowrap;
    flex-shrink: 0;
    transition: transform 0.12s ease, background 0.15s ease;
  }
  [data-theme="dark"] .fl-browse-btn {
    color: var(--accent);
  }
  .fl-browse-btn:hover { background: var(--accent-btn); color: var(--accent-btn-ink); border-color: var(--accent-btn); }
  .fl-browse-btn:active { transform: scale(0.96); }
  .fl-load-error {
    padding: 10px 12px;
    border-radius: 14px;
    background: var(--general-bg);
    color: var(--general-ink);
    border: 1px solid rgba(239, 68, 68, 0.35);
    font-size: 12.5px;
    font-weight: 600;
    word-break: break-word;
  }
  .fl-space-alert {
    padding: 10px 12px;
    border-radius: 14px;
    font-size: 12.5px;
    font-weight: 600;
    line-height: 1.35;
    display: flex;
    align-items: flex-start;
    gap: 8px;
  }
  .fl-space-alert.critical {
    background: rgba(239, 68, 68, 0.14);
    color: #b91c1c;
    border: 1px solid rgba(239, 68, 68, 0.42);
  }
  [data-theme="dark"] .fl-space-alert.critical {
    background: rgba(239, 68, 68, 0.18);
    color: #fca5a5;
  }
  .fl-space-alert.warn {
    background: rgba(245, 158, 11, 0.14);
    color: #b45309;
    border: 1px solid rgba(245, 158, 11, 0.42);
  }
  [data-theme="dark"] .fl-space-alert.warn {
    background: rgba(245, 158, 11, 0.18);
    color: #fcd34d;
  }
  .fl-space-override {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 8px 12px;
    border-radius: 12px;
    background: rgba(239, 68, 68, 0.08);
    border: 1px solid rgba(239, 68, 68, 0.25);
    font-size: 12.5px;
    font-weight: 600;
    color: var(--ink);
    cursor: pointer;
    user-select: none;
  }
  .fl-space-override input[type="checkbox"] {
    width: 16px;
    height: 16px;
    accent-color: #ef4444;
    cursor: pointer;
    flex-shrink: 0;
  }
  .ext-badge {
    font-family: 'JetBrains Mono', monospace; font-size: 11px; font-weight: 700;
    padding: 2px 6px; border-radius: 6px;
    background: var(--accent-soft); color: var(--accent); flex-shrink: 0;
  }
  .ext-badge.muted { background: var(--track-bg); color: var(--muted); }

  /* Tree Multi-File Selector UI */
  .tree-folder-row {
    display: flex; align-items: center; gap: 8px;
    padding: 9px 12px; border-radius: 12px;
    background: var(--card); border: 1px solid var(--card-border);
    font-size: 12.5px; font-weight: 600;
  }
  .tree-caret {
    width: 22px; height: 22px; border: none; background: transparent;
    color: var(--muted); cursor: pointer; font-size: 12px;
    display: inline-flex; align-items: center; justify-content: center; flex-shrink: 0;
  }
  .tree-file-row {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto auto;
    align-items: center;
    gap: 10px;
    padding: 8px 12px;
    border-radius: 12px;
    background: var(--chip-bg);
    font-size: 12.5px;
    border: 1px solid transparent;
    cursor: pointer;
  }
  .tree-file-row:hover { border-color: var(--hairline); }
  .tree-file-row.focused { border-color: var(--accent); }
  .tree-file-row.junk { opacity: 0.58; }
  .tree-file-main {
    display: flex; align-items: center; gap: 8px; min-width: 0;
  }
  .tree-file-name {
    overflow: hidden; text-overflow: ellipsis; white-space: nowrap;
  }
  .tree-prog-cell {
    display: flex; align-items: center; gap: 6px; width: 92px; justify-content: flex-end;
    font-size: 11px; color: var(--muted);
  }
  .tree-mini-bar {
    width: 44px; height: 5px; border-radius: 999px; background: var(--track-bg); overflow: hidden;
  }
  .tree-mini-fill { height: 100%; background: var(--accent); }
  .sweep-bar {
    width: 100%; height: 4px; border-radius: 999px; background: var(--track-bg); overflow: hidden;
    position: relative;
  }
  .sweep-bar::after {
    content: ''; position: absolute; inset: 0; width: 40%;
    background: linear-gradient(90deg, transparent, var(--accent), transparent);
    animation: sweepAnim 1.2s infinite ease-in-out;
  }
  @keyframes sweepAnim { 0% { transform: translateX(-100%); } 100% { transform: translateX(300%); } }
  .shimmer-row {
    height: 38px; border-radius: 12px;
    background: linear-gradient(90deg, var(--chip-bg) 25%, var(--track-bg) 50%, var(--chip-bg) 75%);
    background-size: 200% 100%;
    animation: shimmerAnim 1.3s infinite linear;
  }
  @keyframes shimmerAnim { 0% { background-position: 200% 0; } 100% { background-position: -200% 0; } }
  .inline-banner {
    display: flex; align-items: center; justify-content: space-between; gap: 10px; flex-wrap: wrap;
    padding: 10px 14px; border-radius: 14px;
    background: var(--accent-soft); border: 1px solid var(--accent-border); font-size: 12.5px;
  }
  .inline-banner.warn {
    background: rgba(245, 158, 11, 0.14); border-color: rgba(245, 158, 11, 0.45);
  }
  .space-amber { color: #F59E0B !important; font-weight: 700; }
  .space-red { color: #EF4444 !important; font-weight: 700; }

  @media (max-width: 640px) {
    .backdrop.sheet-mobile { padding: 0; align-items: flex-end; }
    .modal.modal-wide, .modal.modal-files, .modal.modal-load-opts {
      max-width: 100%; max-height: 90vh; max-height: 90dvh;
      border-radius: 24px 24px 0 0;
    }
  }

  @media (prefers-reduced-motion: reduce) {
    .sweep-bar::after {
      animation: none;
      width: 100%;
      opacity: 0.45;
      background: var(--accent);
    }
    .shimmer-row { animation: none; opacity: 0.7; }
    .card.torrent-highlight-pulse { animation: none; }
    .fl-spinner { animation-duration: 1.8s; }
    .seg-filter-thumb,
    .browse-source-thumb,
    .inline-search-wrap,
    .tonal-switch,
    .tonal-switch::after {
      transition-duration: 0.08s;
    }
  }

  /* Unslop graphite redesign layer */
  body::before { display: none; }
  .wrap {
    max-width: 1280px;
    padding: 0 clamp(16px, 2.5vw, 32px) 64px;
  }
  header.app-header {
    min-height: 60px;
    padding: 12px 0;
    margin-bottom: 24px;
    border-bottom: 1px solid var(--hairline);
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
    flex-wrap: wrap;
  }
  .brand-row {
    display: flex;
    align-items: center;
    gap: 12px;
    min-width: 0;
  }
  .brand-mark {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    color: var(--ink);
  }
  .brand-mark h1 {
    font-size: 16px;
    font-weight: 600;
    letter-spacing: 0;
    line-height: 1.2;
  }
  .brand-divider {
    width: 1px;
    height: 16px;
    background: var(--hairline);
  }
  .header-nav {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    padding: 4px;
    background: var(--filter-track);
    border-radius: 8px;
  }
  .header-nav .oneui-tab {
    height: 28px;
    padding: 0 12px;
    border-radius: 6px;
    font-size: 13px;
    font-weight: 500;
    color: var(--text-2);
    gap: 6px;
    transition: background-color 140ms cubic-bezier(0.22, 1, 0.36, 1), color 140ms cubic-bezier(0.22, 1, 0.36, 1);
  }
  .header-nav .oneui-tab:hover { color: var(--ink); }
  .header-nav .oneui-tab:active { transform: scale(0.98); }
  .header-nav .oneui-tab.active {
    background: var(--card);
    color: var(--ink);
    font-weight: 500;
    box-shadow: inset 0 0 0 1px var(--hairline);
  }
  .header-actions {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-wrap: wrap;
  }
  .add-header-btn {
    height: 32px;
    padding: 0 12px;
    border-radius: 8px;
    border: none;
    background: var(--accent-btn);
    color: var(--accent-btn-ink);
    font-family: inherit;
    font-size: 13px;
    font-weight: 500;
    display: inline-flex;
    align-items: center;
    gap: 6px;
    cursor: pointer;
    transition: opacity 140ms cubic-bezier(0.22, 1, 0.36, 1), transform 140ms cubic-bezier(0.22, 1, 0.36, 1);
  }
  .add-header-btn:hover { opacity: 0.9; }
  .add-header-btn:active { transform: scale(0.98); }
  .badge,
  .spark-badge,
  .cat-pill,
  .fl-badge,
  .fl-status-pill,
  .seq-chip,
  .temp-chip,
  .vol-cat-chip,
  .fs-meta-pill,
  .fl-load-custom-tag,
  .bulk-magnet-badge,
  .fl-det-rating,
  .fl-det-genre {
    border-radius: 4px;
    text-transform: none;
    letter-spacing: 0;
    font-weight: 500;
  }
  .telemetry-pill,
  .turtle-pill,
  .cmdk-pill,
  .icon-btn,
  .filter-pill,
  .fl-chip,
  .fl-sort-select,
  .fl-load-btn,
  .fl-browse-btn,
  .fs-new-btn,
  .dest-chip-btn,
  .files-chip,
  .primary-btn,
  .outline-btn,
  .search-box,
  .inline-search-pill,
  .seg-filter-track,
  .seg-filter-thumb,
  .seg-filter-btn,
  .browse-source-track,
  .browse-source-thumb,
  .browse-source-btn,
  .search-toggle-btn,
  .circle-btn,
  .toast-pill,
  .toast-action-btn,
  .fl-active-cat-chip {
    border-radius: 8px;
    box-shadow: none;
  }
  .seg-filter-thumb,
  .browse-source-thumb {
    border-radius: 6px;
    box-shadow: inset 0 0 0 1px var(--hairline);
  }
  .seg-filter-track,
  .browse-source-track {
    height: 36px;
  }
  .search-toggle-btn {
    width: 36px;
    height: 36px;
  }
  .inline-search-pill {
    height: 36px;
  }
  .icon-btn {
    width: 32px;
    height: 32px;
    border: 1px solid var(--hairline);
    background: transparent;
    color: var(--text-2);
  }
  .icon-btn:hover { background: var(--chip-bg); color: var(--ink); }
  .telemetry-pill {
    background: transparent;
    border: none;
    padding: 4px 8px;
    font-weight: 400;
    color: var(--text-2);
    border-radius: 6px;
  }
  .telemetry-pill:hover { background: var(--chip-bg); color: var(--ink); }
  .telemetry-dot,
  .telemetry-dot.ok,
  .telemetry-dot.auth,
  .telemetry-dot.offline {
    width: 6px;
    height: 6px;
    box-shadow: none;
  }
  .turtle-pill,
  .cmdk-pill {
    height: 32px;
    padding: 0 10px;
    border: 1px solid var(--hairline);
    background: transparent;
    font-weight: 500;
  }
  .telemetry-card,
  .card,
  #flResultsList .card,
  #tpbResultsList .card,
  .modal,
  .modal.modal-wide,
  .modal.modal-files,
  .modal.modal-load-opts,
  .cmdk-box,
  .empty,
  .vol-card,
  .detail-tile,
  .detail-toggle-row,
  .fl-settings-card,
  .fl-load-hero,
  .fl-load-folder-row,
  .fs-group-card,
  .fs-vol-card,
  .fs-file-group {
    backdrop-filter: none;
    -webkit-backdrop-filter: none;
    box-shadow: none;
    border-radius: 12px;
  }
  .telemetry-card {
    background: var(--card);
    border: 1px solid var(--hairline);
    padding: 20px;
    margin-bottom: 20px;
  }
  .spark-box {
    background: transparent;
    border-radius: 8px;
    height: 120px;
  }
  .spark-label,
  .detail-tile-lbl,
  .fs-section-lbl,
  .fl-load-lbl,
  .fl-det-spec-lbl,
  .fl-cat-caption {
    text-transform: none;
    letter-spacing: 0;
    font-weight: 400;
  }
  .speed-bento {
    background: var(--chip-bg);
    border-radius: 8px;
    padding: 12px 16px;
  }
  .speed-bento-num {
    font-size: 24px;
    font-weight: 500;
    letter-spacing: 0;
  }
  .speed-arrow-badge {
    border-radius: 4px;
  }
  .card {
    padding: 16px 20px;
    gap: 8px;
    background: var(--card);
    border: 1px solid var(--hairline);
    transition: background-color 140ms cubic-bezier(0.22, 1, 0.36, 1), border-color 140ms cubic-bezier(0.22, 1, 0.36, 1);
  }
  .card:hover {
    background: var(--chip-bg);
    border-color: var(--hairline);
  }
  .card-title,
  .fl-result-title,
  .fl-load-title,
  .fl-det-title,
  .modal-head h2 {
    font-weight: 500;
  }
  .status-pct,
  .fl-meta-size,
  .fl-meta-seed,
  .fl-meta-dl,
  .detail-tile-val {
    font-weight: 500;
  }
  .progress-track {
    height: 3px;
    border-radius: 2px;
  }
  .progress-fill {
    background: var(--dl-color);
    border-radius: 2px;
  }
  .circle-btn {
    width: 28px;
    height: 28px;
    background: transparent;
    color: var(--text-2);
    border-radius: 6px;
  }
  .circle-btn:hover { background: var(--chip-hover); color: var(--ink); }
  .circle-btn.btn-play { background: var(--accent-soft); color: var(--accent); }
  .circle-btn.btn-del { background: transparent; color: var(--muted); }
  .circle-btn.btn-del:hover { background: rgba(229, 72, 77, 0.12); color: var(--danger); }
  .fl-load-btn {
    min-height: 32px;
    padding: 0 12px;
    font-size: 12px;
    font-weight: 500;
    background: var(--chip-bg);
    color: var(--ink);
    border: 1px solid var(--hairline);
  }
  .fl-load-btn:hover:not(:disabled) {
    transform: none;
    box-shadow: none;
    background: var(--chip-hover);
  }
  .fl-load-btn.loaded {
    background: var(--mint-bg);
    color: var(--mint-ink);
    border-color: transparent;
  }
  .backdrop {
    backdrop-filter: none;
    -webkit-backdrop-filter: none;
    background: rgba(0, 0, 0, 0.55);
  }
  .modal {
    border: 1px solid var(--hairline);
    border-radius: 16px;
  }
  input[type="text"],
  input[type="number"],
  input[type="password"],
  input[type="url"],
  input[type="search"],
  .modal textarea,
  textarea.magnet-textarea {
    border-radius: 8px;
  }
  .cat-choice {
    border-radius: 6px;
  }
  .cat-choice.selected {
    background: var(--accent-soft);
    color: var(--accent);
    border-color: transparent;
  }
  .card.torrent-highlight-pulse {
    animation: none;
    border-color: var(--accent);
  }
  .fl-active-cat-chip.pulse {
    animation: none;
  }
  .shimmer-row,
  .fl-det-skel {
    animation: none;
    background: var(--chip-bg);
  }
  .oneui-dock { display: none !important; }
  .fl-cat-img { filter: none; }
  .toast-pill {
    box-shadow: 0 8px 24px rgba(0, 0, 0, 0.25);
    backdrop-filter: none;
    -webkit-backdrop-filter: none;
  }
  @media (max-width: 720px) {
    header.app-header { gap: 12px; }
    .brand-divider { display: none; }
    .header-nav { order: 3; width: 100%; display: grid; grid-template-columns: 1fr 1fr; }
    .header-nav .oneui-tab { justify-content: center; }
  }
</style>
</head>
<body>
<div class="wrap">
  <header class="app-header">
    <div class="brand-row">
      <div class="brand-mark">
        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="4" width="18" height="6" rx="1.5"/><rect x="3" y="14" width="18" height="6" rx="1.5"/><line x1="7" y1="7" x2="7.01" y2="7"/><line x1="7" y1="17" x2="7.01" y2="17"/></svg>
        <h1>QNAP Torrent</h1>
      </div>
      <span class="brand-divider"></span>
      <span id="connBadge" class="badge ok">LAN</span>
      <span id="telemetryPill" class="telemetry-pill mono" title="Browse NAS folders" role="button" tabindex="0">
        <span id="telemetryDot" class="telemetry-dot ok"></span>
        <span id="telemetryText">TS-230 · — free</span>
      </span>
    </div>
    <nav class="header-nav" aria-label="Primary Navigation">
      <button type="button" class="oneui-tab active" data-tab="tasks" data-idx="0">
        <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M12 3l9 4.5-9 4.5-9-4.5L12 3z"/><path d="M3 12l9 4.5 9-4.5"/><path d="M3 16.5L12 21l9-4.5"/></svg>
        <span>Tasks</span>
      </button>
      <button type="button" class="oneui-tab" data-tab="tpb" data-idx="1">
        <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="9"/><polygon points="15.5 8.5 13.4 13.4 8.5 15.5 10.6 10.6 15.5 8.5"/></svg>
        <span>Browse</span>
      </button>
    </nav>
    <div class="header-actions">
      <button type="button" id="turtleBtn" class="turtle-pill mono" title="Toggle speed limit">
        <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="m12 14 4-4"/><path d="M3.34 19a10 10 0 1 1 17.32 0"/></svg>
        <span id="turtleBtnText">Off</span>
      </button>
      <button type="button" id="cmdkBtn" class="cmdk-pill mono" title="Command Palette (Cmd/Ctrl+K)">⌘K</button>
      <button type="button" id="openSettingsBtn" class="icon-btn" title="Settings" aria-label="Settings">
        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 1 1-4 0v-.09a1.65 1.65 0 0 0-1-1.51 1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 1 1 0-4h.09a1.65 1.65 0 0 0 1.51-1 1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 1 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 1 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1z"/></svg>
      </button>
      <button id="themeBtn" class="icon-btn" title="Toggle Light/Dark Theme" aria-label="Toggle Theme"></button>
      <button type="button" class="add-header-btn" id="openAddBtn" title="Add Torrent" aria-label="Add Torrent">
        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M12 5v14M5 12h14"/></svg>
        <span>Add torrent</span>
      </button>
    </div>
  </header>

  <div id="tasksView">
    <div class="telemetry-card">
      <div class="spark-header">
        <div class="spark-title-row">
          <span class="spark-label">Live Throughput</span>
          <span class="spark-badge accent mono">30S</span>
          <span id="sparkPeakBadge" class="spark-badge mono">IDLE</span>
        </div>
        <div class="spark-legend mono">
          <span><i class="leg-dot" style="background:var(--dl-color)"></i>DL</span>
          <span><i class="leg-dot" style="background:var(--ul-color)"></i>UL</span>
        </div>
      </div>
      <div class="spark-box" id="sparkBox">
        <canvas id="throughputCanvas"></canvas>
        <div id="sparkReadout" class="spark-readout mono"></div>
      </div>
      <div class="speed-row">
        <div class="speed-bento">
          <div class="speed-bento-top">
            <span class="speed-arrow-badge" style="background:var(--accent-soft);color:var(--dl-color)">↓</span>
            <span class="speed-bento-lbl">Download</span>
          </div>
          <div class="speed-bento-val-row">
            <span class="speed-bento-num mono" id="dlSpeedVal">0.0</span>
            <span class="speed-bento-unit" id="dlSpeedUnit">MB/s</span>
          </div>
        </div>
        <div class="speed-bento">
          <div class="speed-bento-top">
            <span class="speed-arrow-badge" style="background:rgba(129,140,248,0.16);color:var(--ul-color)">↑</span>
            <span class="speed-bento-lbl">Upload</span>
          </div>
          <div class="speed-bento-val-row">
            <span class="speed-bento-num mono" id="ulSpeedVal">0.0</span>
            <span class="speed-bento-unit" id="ulSpeedUnit">MB/s</span>
          </div>
        </div>
      </div>
    </div>

    <div class="tasks-filter-bar">
      <div class="tasks-filter-row">
        <div class="seg-filter-track" id="filters">
          <div class="seg-filter-thumb" id="filterThumb"></div>
          <button type="button" class="seg-filter-btn active" data-filter="All" data-idx="0">All</button>
          <button type="button" class="seg-filter-btn" data-filter="Active" data-idx="1">Active</button>
          <button type="button" class="seg-filter-btn" data-filter="Completed" data-idx="2">Done</button>
          <button type="button" class="seg-filter-btn" data-filter="Paused" data-idx="3">Paused</button>
        </div>
        <button type="button" class="search-toggle-btn" id="taskSearchToggle" title="Filter tasks" aria-label="Filter tasks" aria-expanded="false">
          <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><circle cx="11" cy="11" r="8"/><line x1="21" y1="21" x2="16.65" y2="16.65"/></svg>
        </button>
      </div>
      <div class="inline-search-wrap" id="taskSearchWrap">
        <div class="inline-search-pill">
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.1" stroke-linecap="round" stroke-linejoin="round"><circle cx="11" cy="11" r="8"/><line x1="21" y1="21" x2="16.65" y2="16.65"/></svg>
          <input type="text" id="searchInput" class="inline-search-input" placeholder="Filter tasks..." aria-label="Filter tasks" autocomplete="off" />
          <button type="button" class="inline-search-clear" id="taskSearchClear" title="Clear filter" aria-label="Clear filter">✕</button>
        </div>
      </div>
    </div>

    <div id="torrentList" class="list"></div>
  </div>

  <div id="tpbView" style="display:none">
    <div class="browse-source-track" role="tablist" aria-label="Browse source">
      <div class="browse-source-thumb" id="browseSourceThumb"></div>
      <button type="button" class="browse-source-btn" data-src="filelist" onclick="window.setBrowseSource('filelist')">FileList</button>
      <button type="button" class="browse-source-btn active" data-src="tpb" onclick="window.setBrowseSource('tpb')">PirateBay</button>
    </div>

    <div id="fileListPanel" style="display:none">
      <div class="fl-controls-row">
        <input type="text" id="flSearchInput" class="search-box" style="flex:1;min-width:220px" placeholder="Search FileList or IMDb (tt...)" aria-label="Search FileList or IMDb" oninput="window.onFileListQueryInput()" onkeydown="if(event.key==='Enter')window.fetchFileList(true)" />
        <div class="fl-dest-bar">
          <button type="button" class="fl-chip active" data-flsave="" onclick="window.setFlSaveCat('', this)">Auto</button>
          <button type="button" class="fl-chip" data-flsave="Filme" onclick="window.setFlSaveCat('Filme', this)">Filme</button>
          <button type="button" class="fl-chip" data-flsave="Seriale" onclick="window.setFlSaveCat('Seriale', this)">Seriale</button>
          <button type="button" class="fl-chip" data-flsave="Desene Animate" onclick="window.setFlSaveCat('Desene Animate', this)">Desene</button>
          <button type="button" class="fl-chip" data-flsave="General" onclick="window.setFlSaveCat('General', this)">General</button>
          <button type="button" class="fl-chip" id="flSeqToggle" onclick="window.toggleFlSeq()">Seq</button>
          <select id="flSortSelect" class="fl-sort-select" aria-label="Sort FileList results" onchange="window.onFlSortChange(this.value)">
            <option value="">Sort: Default</option>
            <option value="downloads">Sort: Downloads</option>
            <option value="seeders">Sort: Seeders</option>
            <option value="size">Sort: Size</option>
            <option value="newest">Sort: Newest</option>
          </select>
        </div>
      </div>
      <div class="fl-chip-strip" id="flCatFilters">
        <button type="button" class="fl-chip fl-free" id="flFreeleechChip" onclick="window.toggleFlFreeleech()">FL Only</button>
        <button type="button" class="fl-chip active" data-flcat="" onclick="window.setFlCat('', this)">All</button>
        <button type="button" class="fl-chip" data-flcat="4" onclick="window.setFlCat('4', this)">Movies HD</button>
        <button type="button" class="fl-chip" data-flcat="6" onclick="window.setFlCat('6', this)">Movies 4K</button>
        <button type="button" class="fl-chip" data-flcat="19" onclick="window.setFlCat('19', this)">Movies HD-RO</button>
        <button type="button" class="fl-chip" data-flcat="20" onclick="window.setFlCat('20', this)">Movies 4K-RO</button>
        <button type="button" class="fl-chip" data-flcat="21" onclick="window.setFlCat('21', this)">TV HD</button>
        <button type="button" class="fl-chip" data-flcat="27" onclick="window.setFlCat('27', this)">TV 4K</button>
        <button type="button" class="fl-chip" data-flcat="15" onclick="window.setFlCat('15', this)">Animation</button>
        <button type="button" class="fl-chip" data-flcat="9" onclick="window.setFlCat('9', this)">Games</button>
        <button type="button" class="fl-chip" data-flcat="8" onclick="window.setFlCat('8', this)">Software</button>
        <button type="button" class="fl-chip" data-flcat="11" onclick="window.setFlCat('11', this)">Audio</button>
      </div>
      <div id="flActiveCatBar" class="fl-active-cat-bar"></div>
      <div id="flResultsList" class="list">
        <div class="empty">Loading FileList...</div>
      </div>
    </div>

    <div id="tpbPanel">
      <div class="toolbar">
        <div class="filters" id="tpbCatFilters">
          <button type="button" class="filter-pill active" data-tpbcat="" onclick="window.setTpbCat('', this)">All</button>
          <button type="button" class="filter-pill" data-tpbcat="200" onclick="window.setTpbCat('200', this)">Movies</button>
          <button type="button" class="filter-pill" data-tpbcat="205" onclick="window.setTpbCat('205', this)">TV Shows</button>
          <button type="button" class="filter-pill" data-tpbcat="100" onclick="window.setTpbCat('100', this)">Audio</button>
          <button type="button" class="filter-pill" data-tpbcat="400" onclick="window.setTpbCat('400', this)">Games</button>
          <button type="button" class="filter-pill" data-tpbcat="300" onclick="window.setTpbCat('300', this)">Apps</button>
        </div>
        <div class="toolbar-right">
          <button type="button" class="filter-pill" id="tpbDestBtn" title="Choose NAS destination folder">Save to: Filme ▾</button>
          <input type="text" id="tpbSearchInput" class="search-box" placeholder="Search ThePirateBay..." aria-label="Search ThePirateBay" onkeydown="if(event.key==='Enter')window.searchTpb()" />
          <button type="button" class="filter-pill active" id="tpbSearchBtn" onclick="window.searchTpb()">Search</button>
        </div>
      </div>
      <div id="tpbResultsList" class="list">
        <div class="empty">Enter a query above to search ThePirateBay and queue magnets directly to your TS-230.</div>
      </div>
    </div>
  </div>
</div>

<div id="dockThumb" style="display:none" aria-hidden="true"></div>

<div id="toastPill" class="toast-pill"></div>

<div class="backdrop" id="addModal" role="dialog" aria-modal="true" aria-labelledby="addModalTitle">
  <div class="modal">
    <div class="modal-head">
      <h2 id="addModalTitle">Add Torrent</h2>
      <button class="icon-btn" id="closeAddBtn" aria-label="Close">✕</button>
    </div>
    <div class="dropzone" id="dropzone">
      <div style="margin-bottom:6px">⬆</div>
      <div id="fileLabel">Drop or browse .torrent files</div>
      <input type="file" id="fileInput" accept=".torrent,application/x-bittorrent" hidden />
    </div>
    <textarea id="magnetInput" class="magnet-textarea" rows="2" placeholder="Paste magnet link(s)..." aria-label="Magnet links"></textarea>
    <div id="bulkMagnetBadge" class="bulk-magnet-badge" style="display:none"></div>
    <div>
      <div style="display:flex;align-items:center;justify-content:space-between;margin-bottom:8px">
        <span style="font-size:13px;font-weight:500">Destination</span>
        <button type="button" class="filter-pill" id="addBrowseBtn">Browse…</button>
      </div>
      <div class="cat-picker" id="catPicker">
        <button type="button" class="cat-pill cat-Filme cat-choice selected" data-cat="Filme">Filme</button>
        <button type="button" class="cat-pill cat-Seriale cat-choice" data-cat="Seriale">Seriale</button>
        <button type="button" class="cat-pill cat-Desene cat-choice" data-cat="Desene Animate">Desene Animate</button>
        <button type="button" class="cat-pill cat-General cat-choice" data-cat="General">General</button>
      </div>
      <div id="addDestPreview" class="mono" style="font-size:11px;color:var(--muted);margin-top:8px;word-break:break-all"></div>
    </div>
    <button class="primary-btn" id="submitAddBtn">Continue</button>
  </div>
</div>

<div class="backdrop sheet-mobile" id="filesModal" role="dialog" aria-modal="true" aria-labelledby="filesModalTitle">
  <div class="modal modal-files">
    <div class="modal-sticky-head">
      <div class="modal-head">
        <h2 id="filesModalTitle" style="overflow:hidden;text-overflow:ellipsis;white-space:nowrap;padding-right:10px">Select Files</h2>
        <button class="icon-btn" id="closeFilesBtn" aria-label="Close">✕</button>
      </div>
      <div style="display:flex;align-items:center;justify-content:space-between;gap:8px;flex-wrap:wrap">
        <button type="button" class="dest-chip-btn" id="filesDestChip" title="Destination NAS folder">
          <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"/></svg>
          <span class="dest-path-txt" id="filesDestText">General</span>
          <span id="filesDestCaret">▾</span>
        </button>
        <span id="filesStatusMeta" class="mono" style="font-size:11.5px;color:var(--muted)"></span>
      </div>
      <div id="filesToolbar" style="display:none;flex-direction:column;gap:8px">
        <div style="display:flex;align-items:center;justify-content:space-between;gap:8px;flex-wrap:wrap">
          <div style="display:flex;gap:6px;flex-wrap:wrap">
            <button type="button" class="filter-pill" id="filesSelectAllBtn">All</button>
            <button type="button" class="filter-pill" id="filesVideoOnlyBtn">Video Only</button>
            <button type="button" class="filter-pill" id="filesSubtitlesBtn">+ Subtitles</button>
            <button type="button" class="filter-pill" id="filesSelectNoneBtn">None</button>
          </div>
        </div>
        <input type="text" id="filesSearchInput" placeholder="Filter files by name or folder (/)..." aria-label="Filter files by name or folder" style="display:none;padding:8px 12px;font-size:12px" />
      </div>
    </div>

    <div class="modal-scroll-body" id="filesModalBody">
      <div id="filesConfirmCancel" class="inline-banner warn" style="display:none">
        <span>Metadata fetch in progress. Cancel and discard or continue in background?</span>
        <div style="display:flex;gap:6px">
          <button type="button" class="filter-pill" id="filesCancelDiscardBtn">Cancel &amp; Remove</button>
          <button type="button" class="filter-pill active" id="filesCancelBgBtn">Start in Background</button>
        </div>
      </div>

      <div id="filesFetchPane" style="display:none;flex-direction:column;gap:12px">
        <div class="sweep-bar"></div>
        <div id="filesFetchStatus" class="mono" style="font-size:12.5px;color:var(--muted)">Contacting trackers &amp; peers…</div>
        <div id="filesEscapeHatch" class="inline-banner" style="display:none">
          <span>Taking a while to reach peers? You can queue all files in the background.</span>
          <div style="display:flex;gap:6px">
            <button type="button" class="filter-pill active" id="filesBgCommitBtn">Start All in Background</button>
            <button type="button" class="filter-pill" id="filesEscapeCancelBtn">Cancel &amp; Remove</button>
          </div>
        </div>
        <div class="shimmer-row"></div>
        <div class="shimmer-row"></div>
        <div class="shimmer-row"></div>
        <div class="shimmer-row"></div>
      </div>

      <div id="fileListContainer" style="display:flex;flex-direction:column;gap:6px"></div>
    </div>

    <div class="modal-sticky-foot">
      <div style="display:flex;flex-direction:column;gap:2px">
        <span id="filesSummary" class="mono" style="font-size:12px;font-weight:600">Selected: 0 B (0/0)</span>
        <span id="filesFreeSpace" class="mono" style="font-size:11px;color:var(--muted)">— free</span>
      </div>
      <div style="display:flex;gap:8px;align-items:center">
        <button type="button" class="outline-btn" id="filesCancelBtn" style="width:auto;padding:10px 16px">Cancel</button>
        <button type="button" class="primary-btn" id="saveFilesBtn" style="width:auto;padding:10px 20px">Apply Selection</button>
      </div>
    </div>
  </div>
</div>

<div class="backdrop sheet-mobile" id="filelistDetailsModal" role="dialog" aria-modal="true" aria-labelledby="flDetTitle">
  <div class="modal modal-fl-details">
    <div class="modal-sticky-head" style="padding:10px 16px;border-bottom:1px solid var(--border);display:flex;align-items:center;justify-content:space-between;gap:10px">
      <div style="display:flex;align-items:center;gap:8px;min-width:0">
        <span id="flDetSourceBadge" class="fl-badge fl-badge-tech" style="display:none"></span>
        <span style="font-size:12px;font-weight:700;color:var(--muted)" id="flDetCatLabel">Details</span>
      </div>
      <button type="button" class="icon-btn" id="closeFlDetBtn" aria-label="Close">✕</button>
    </div>
    <div class="modal-scroll-body" style="padding:0">
      <div class="fl-det-hero" id="flDetHero">
        <div class="fl-det-backdrop" id="flDetBackdrop"></div>
        <div class="fl-det-backdrop-scrim"></div>
        <div id="flDetMediaSlot" style="position:relative;z-index:1;flex-shrink:0"></div>
        <div class="fl-det-head-info">
          <div class="fl-det-title" id="flDetTitle"></div>
          <div class="fl-det-raw mono" id="flDetRaw"></div>
          <div class="fl-det-badges" id="flDetBadges"></div>
        </div>
      </div>
      <div class="fl-det-stats mono" id="flDetStats"></div>
      <div class="fl-det-body" id="flDetBody"></div>
    </div>
    <div class="modal-sticky-foot" style="padding:12px 20px;gap:10px;justify-content:flex-end;flex-wrap:wrap">
      <a id="flDetExternalLink" href="#" target="_blank" rel="noopener noreferrer" class="outline-btn" style="width:auto;padding:9px 16px;text-decoration:none;display:none">External Info</a>
      <a id="flDetFileListLink" href="#" target="_blank" rel="noopener noreferrer" class="outline-btn" style="width:auto;padding:9px 16px;text-decoration:none">Open on FileList</a>
      <button type="button" class="primary-btn" id="flDetLoadBtn" style="width:auto;padding:9px 20px">Load Torrent</button>
    </div>
  </div>
</div>

<div class="backdrop sheet-mobile" id="filelistLoadModal" role="dialog" aria-modal="true" aria-labelledby="flLoadModalHeading">
  <div class="modal modal-load-opts">
    <div class="modal-sticky-head">
      <div class="modal-head">
        <div style="display:flex;align-items:center;gap:10px;min-width:0">
          <div id="flLoadCatTile" style="display:flex;align-items:center;flex-shrink:0"></div>
          <h2 id="flLoadModalHeading" style="min-width:0">Load from FileList</h2>
        </div>
        <button type="button" class="icon-btn" id="closeFlLoadBtn" aria-label="Close">✕</button>
      </div>
    </div>
    <div class="modal-scroll-body">
      <div class="fl-load-hero">
        <div id="flLoadTitle" class="fl-load-title"></div>
        <div id="flLoadRaw" class="fl-load-raw mono"></div>
        <div id="flLoadStats" class="fl-load-stats mono"></div>
      </div>

      <div>
        <div class="fl-load-lbl"><span>Category</span></div>
        <div class="cat-picker" id="flLoadCatPicker"></div>
      </div>

      <div>
        <div class="fl-load-lbl">
          <span>Download Folder</span>
          <span id="flLoadFreeHint" class="mono" style="font-weight:500;text-transform:none;letter-spacing:0"></span>
        </div>
        <div class="fl-load-folder-row">
          <div class="fl-load-path-wrap">
            <div id="flLoadPathText" class="fl-load-path mono">—</div>
            <div class="fl-load-path-meta" id="flLoadPathMeta" style="display:none">
              <span class="fl-load-custom-tag">Custom</span>
              <button type="button" class="fl-load-reset-btn" id="flLoadResetPathBtn">Reset to default</button>
            </div>
          </div>
          <button type="button" class="fl-browse-btn" id="flLoadBrowseBtn">Browse NAS…</button>
        </div>
      </div>

      <div id="flLoadSpaceAlert" class="fl-space-alert" role="alert" style="display:none"></div>
      <label id="flLoadSpaceOverrideWrap" class="fl-space-override" style="display:none">
        <input type="checkbox" id="flLoadSpaceOverride" />
        <span>I understand, load anyway</span>
      </label>

      <button type="button" class="detail-toggle-row" id="flLoadSeqBtn" role="switch" aria-checked="false" style="margin:0">
        <div>
          <div style="font-size:13px;font-weight:700;color:var(--text)">Sequential Download</div>
          <div style="font-size:11.5px;color:var(--muted);margin-top:2px">Prioritize pieces in order for early playback</div>
        </div>
        <span class="tonal-switch" id="flLoadSeqSwitch"></span>
      </button>

      <div id="flLoadError" class="fl-load-error" style="display:none"></div>
    </div>
    <div class="modal-sticky-foot">
      <button type="button" class="outline-btn" id="flLoadCancelBtn" style="width:auto;padding:10px 18px">Cancel</button>
      <button type="button" class="primary-btn" id="flLoadConfirmBtn" style="width:auto;padding:10px 22px;display:inline-flex;align-items:center;justify-content:center;gap:8px">Download Here</button>
    </div>
  </div>
</div>

<div class="backdrop sheet-mobile" id="fsBrowserModal" role="dialog" aria-modal="true" aria-labelledby="fsBrowserTitle">
  <div class="modal modal-wide">
    <div class="modal-sticky-head">
      <div class="modal-head">
        <h2 id="fsBrowserTitle">NAS Explorer</h2>
        <div style="display:flex;align-items:center;gap:6px;flex-wrap:wrap;justify-content:flex-end">
          <span id="fsTempChip" class="temp-chip cool mono" style="display:none">—°C</span>
          <span id="fsFreeBadge" class="badge mono">— free</span>
          <button type="button" class="fs-new-btn" id="fsNewFolderBtn">+ New Folder</button>
          <button type="button" class="icon-btn" id="closeFsBtn" aria-label="Close">✕</button>
        </div>
      </div>
      <div id="fsMkdirBar" class="fs-mkdir-bar" style="display:none">
        <input type="text" id="fsMkdirInput" placeholder="New folder name..." aria-label="New folder name" style="padding:7px 10px;font-size:12.5px" />
        <button type="button" class="filter-pill active" id="fsMkdirCreateBtn">Create</button>
        <button type="button" class="filter-pill" id="fsMkdirCancelBtn">Cancel</button>
      </div>
      <div class="fs-roots-row" id="fsRootPills"></div>
      <div class="fs-nav-row">
        <button type="button" class="fs-up-btn" id="fsUpBtn" title="Up one level" aria-label="Up one level">↑</button>
        <div class="fs-breadcrumbs" id="fsBreadcrumbs"></div>
      </div>
      <input type="text" id="fsFilterInput" placeholder="Filter..." aria-label="Filter folders" style="display:none;padding:8px 12px;font-size:12px" />
    </div>

    <div class="modal-scroll-body" id="fsBrowserBody"></div>

    <div class="modal-sticky-foot">
      <div id="fsFooterPath" class="mono" style="font-size:11.5px;color:var(--muted);flex:1;min-width:160px;word-break:break-all"></div>
      <button type="button" class="primary-btn" id="fsPrimaryBtn" style="width:auto;padding:10px 20px">Use This Folder</button>
    </div>
  </div>
</div>

<div class="backdrop" id="delModal" role="dialog" aria-modal="true" aria-labelledby="delModalTitle">
  <div class="modal">
    <div class="modal-head">
      <h2 id="delModalTitle">Remove Torrent</h2>
      <button class="icon-btn" id="closeDelBtn" aria-label="Close">✕</button>
    </div>
    <div id="delName" style="font-size:14px;color:var(--muted);word-break:break-word"></div>
    <button class="outline-btn" id="delKeepBtn">Remove from client (keep NAS files)</button>
    <button class="outline-btn danger" id="delFilesBtn">Delete torrent AND NAS files</button>
  </div>
</div>

<div class="backdrop sheet-mobile" id="detailModal" role="dialog" aria-modal="true" aria-labelledby="detailTitle">
  <div class="modal modal-wide">
    <div class="modal-sticky-head">
      <div class="modal-head">
        <h2 id="detailTitle" style="overflow:hidden;text-overflow:ellipsis;white-space:nowrap;padding-right:10px">Torrent Details</h2>
        <button class="icon-btn" id="closeDetailBtn" aria-label="Close">✕</button>
      </div>
      <div id="detailStatusLine" class="mono" style="font-size:12px;color:var(--muted);margin-bottom:8px"></div>
      <div class="progress-track"><div id="detailProgressFill" class="progress-fill" style="width:0%"></div></div>
    </div>
    <div class="modal-scroll-body">
      <div class="detail-bento">
        <div class="detail-tile">
          <div class="detail-tile-lbl">Peers (Active / Total)</div>
          <div id="detailPeers" class="detail-tile-val mono">0 / 0</div>
        </div>
        <div class="detail-tile">
          <div class="detail-tile-lbl">Seeders</div>
          <div id="detailSeeders" class="detail-tile-val mono">0</div>
        </div>
        <div class="detail-tile">
          <div class="detail-tile-lbl">Uploaded &amp; Ratio</div>
          <div id="detailRatio" class="detail-tile-val mono">0 B • 0.00x</div>
        </div>
        <div class="detail-tile">
          <div class="detail-tile-lbl">Pieces (Done / Total)</div>
          <div id="detailPieces" class="detail-tile-val mono">0 / 0</div>
        </div>
      </div>
      <div style="font-size:11.5px;color:var(--muted);font-weight:600;margin-top:6px">Destination Folder</div>
      <button type="button" class="detail-dest-pill mono" id="detailDestBtn">
        <span id="detailDestText">—</span>
        <span>↗</span>
      </button>
      <button type="button" class="detail-toggle-row" id="detailSeqBtn" role="switch" aria-checked="false">
        <div>
          <div style="font-size:13px;font-weight:700;color:var(--text)">Sequential Download</div>
          <div style="font-size:11.5px;color:var(--muted);margin-top:2px">Prioritize pieces in order for early playback</div>
        </div>
        <span class="tonal-switch" id="detailSeqSwitch"></span>
      </button>
      <div style="display:flex;align-items:center;justify-content:space-between;margin-bottom:6px">
        <span style="font-size:11.5px;color:var(--muted);font-weight:600">Trackers (Sanitized)</span>
        <span id="detailPrivateBadge" class="badge" style="display:none">Private</span>
      </div>
      <div id="detailTrackers" class="tracker-list mono"></div>
    </div>
    <div class="modal-sticky-foot">
      <button type="button" class="filter-pill" id="detailFilesBtn">Manage Files</button>
      <button type="button" class="filter-pill active" id="detailPauseBtn">Pause</button>
      <button type="button" class="filter-pill" id="detailDeleteBtn" style="color:var(--danger);border-color:rgba(239,68,68,0.4)">Delete</button>
    </div>
  </div>
</div>

<div class="backdrop" id="settingsModal" role="dialog" aria-modal="true" aria-labelledby="settingsModalTitle">
  <div class="modal">
    <div class="modal-head">
      <h2 id="settingsModalTitle">Settings</h2>
      <button class="icon-btn" id="closeSettingsBtn" aria-label="Close">✕</button>
    </div>
    <div style="display:flex;align-items:center;justify-content:space-between;padding:10px 12px;border:1px solid var(--border);border-radius:14px;margin-bottom:12px">
      <div>
        <div style="font-size:14px;font-weight:700">Turtle Mode (Bandwidth Cap)</div>
        <div style="font-size:12px;color:var(--muted)">Throttle download &amp; upload speeds</div>
      </div>
      <input type="checkbox" id="settingsTurtleEnabled" aria-label="Enable Turtle Mode" style="width:20px;height:20px;accent-color:var(--accent)" />
    </div>
    <div style="display:grid;grid-template-columns:1fr 1fr;gap:10px;margin-bottom:14px">
      <div>
        <label for="settingsDlMB" style="display:block;font-size:12px;color:var(--muted);margin-bottom:4px">Download Cap (MB/s)</label>
        <input type="number" step="0.1" min="0" id="settingsDlMB" placeholder="5.0" />
      </div>
      <div>
        <label for="settingsUlMB" style="display:block;font-size:12px;color:var(--muted);margin-bottom:4px">Upload Cap (MB/s)</label>
        <input type="number" step="0.1" min="0" id="settingsUlMB" placeholder="1.0" />
      </div>
    </div>
    <button type="button" class="primary-btn" id="saveSettingsBtn">Save Bandwidth Limits</button>
    <div style="display:flex;align-items:center;justify-content:space-between;gap:12px;padding:11px 13px;border:none;background:var(--chip-bg);border-radius:16px;margin-top:12px">
      <div>
        <div style="font-size:13.5px;font-weight:700">Temp Staging (.simpletorrent_tmp)</div>
        <div style="font-size:12px;color:var(--muted);margin-top:2px">Download to hidden same-volume folder and move atomically when done</div>
      </div>
      <input type="checkbox" id="settingsStagingEnabled" aria-label="Enable Temp Staging" style="width:20px;height:20px;accent-color:var(--accent);flex-shrink:0" />
    </div>
    <div class="fl-settings-card">
      <div style="display:flex;align-items:center;justify-content:space-between;gap:8px">
        <div>
          <div style="font-size:13.5px;font-weight:700">FileList Account</div>
          <div style="font-size:12px;color:var(--muted);margin-top:2px">Private tracker API browse &amp; one-tap load</div>
        </div>
        <span id="flStatusPill" class="fl-status-pill off">Not configured</span>
      </div>
      <div>
        <label for="flUsernameInput" style="display:block;font-size:12px;color:var(--muted);margin-bottom:4px">Username</label>
        <input type="text" id="flUsernameInput" placeholder="FileList username" autocomplete="off" />
      </div>
      <div>
        <label for="flPasskeyInput" style="display:block;font-size:12px;color:var(--muted);margin-bottom:4px">Passkey</label>
        <input type="password" id="flPasskeyInput" placeholder="Enter FileList passkey" autocomplete="new-password" />
      </div>
      <div id="flSettingsMsg" class="fl-settings-msg"></div>
      <button type="button" class="primary-btn" id="flSaveTestBtn">Save &amp; Test</button>
    </div>
    <div class="fl-settings-card" id="jellyfinSettingsCard">
      <div style="display:flex;align-items:center;justify-content:space-between;gap:8px">
        <div>
          <div style="font-size:13.5px;font-weight:700">Jellyfin Auto-Refresh</div>
          <div style="font-size:12px;color:var(--muted);margin-top:2px">Trigger library scans when downloads complete</div>
        </div>
        <span id="jfStatusPill" class="fl-status-pill off">Not configured</span>
      </div>
      <label for="jfEnabledInput" style="display:flex;align-items:center;justify-content:space-between;gap:10px;cursor:pointer;font-size:12.5px;font-weight:600;color:var(--ink)">
        <span>Refresh library automatically when downloads finish</span>
        <input type="checkbox" id="jfEnabledInput" style="width:20px;height:20px;accent-color:var(--accent);flex-shrink:0" />
      </label>
      <div>
        <label for="jfUrlInput" style="display:block;font-size:12px;color:var(--muted);margin-bottom:4px">Jellyfin URL</label>
        <input type="url" id="jfUrlInput" placeholder="http://192.168.1.237:8096" autocomplete="off" />
      </div>
      <div>
        <label for="jfApiKeyInput" style="display:block;font-size:12px;color:var(--muted);margin-bottom:4px">API Key</label>
        <input type="password" id="jfApiKeyInput" placeholder="Enter Jellyfin API key" autocomplete="new-password" />
      </div>
      <div id="jfSettingsMsg" class="fl-settings-msg"></div>
      <button type="button" class="primary-btn" id="jfSaveTestBtn">Save &amp; Test</button>
    </div>
    <div class="fl-settings-card" id="apiTokenCard">
      <div style="display:flex;align-items:center;justify-content:space-between;gap:8px">
        <div>
          <div style="font-size:13.5px;font-weight:700">API Connection / Token</div>
          <div style="font-size:12px;color:var(--muted);margin-top:2px">Optional X-API-Token for remote HTTPS or proxied access</div>
        </div>
        <span id="apiTokenStatusPill" class="fl-status-pill off">LAN bypass</span>
      </div>
      <div>
        <label for="apiTokenInput" style="display:block;font-size:12px;color:var(--muted);margin-bottom:4px">API Token</label>
        <input type="password" id="apiTokenInput" placeholder="Paste X-API-Token (stored locally)" autocomplete="off" />
      </div>
      <div id="apiTokenMsg" class="fl-settings-msg"></div>
      <div style="display:flex;gap:8px">
        <button type="button" class="primary-btn" id="apiTokenSaveBtn" style="flex:1">Save Token</button>
        <button type="button" class="outline-btn" id="apiTokenClearBtn" style="width:auto;padding:0 16px">Clear</button>
      </div>
    </div>
  </div>
</div>

<div class="backdrop" id="cmdPalette" role="dialog" aria-modal="true" aria-label="Command Palette">
  <div class="cmdk-box">
    <div class="cmdk-input-wrap">
      <input type="text" id="cmdkInput" class="cmdk-input" placeholder="Type a command, torrent, NAS folder, or PirateBay query..." aria-label="Command Palette search" autocomplete="off" />
    </div>
    <div id="cmdkList" class="cmdk-list"></div>
  </div>
</div>

<div id="globalDropOverlay">
  <div class="global-drop-card">
    <div style="margin-bottom:10px;color:var(--accent)"><svg width="28" height="28" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="17 8 12 3 7 8"/><line x1="12" y1="3" x2="12" y2="15"/></svg></div>
    <div style="font-size:16px;font-weight:500;margin-bottom:4px">Drop .torrent to inspect and queue</div>
    <div style="font-size:13px;color:var(--muted)">Multi-file torrents open the file selector automatically</div>
  </div>
</div>

<script>
const APP_BASE = (function() {
  var p = window.location.pathname || '/';
  if (/\.html?$/i.test(p)) p = p.replace(/\/[^/]*$/, '');
  return p.replace(/\/+$/, '');
})();
console.debug('[SimpleTorrent] APP_BASE =', APP_BASE || '/');
function apiUrl(p) { return APP_BASE + (p.startsWith('/') ? p : '/' + p); }
const API_TOKEN_STORAGE_KEY = 'qnap_torrent_api_token';
function getStoredApiToken() {
  try { return (localStorage.getItem(API_TOKEN_STORAGE_KEY) || '').trim(); } catch (e) { return ''; }
}
const _origFetch = window.fetch.bind(window);
window.fetch = function(url, opts) {
  opts = opts || {};
  const token = getStoredApiToken();
  const headers = Object.assign({}, opts.headers || {});
  if (token) headers['X-API-Token'] = token;
  opts.headers = headers;
  return _origFetch(url, opts);
};
function setConnStatus(state, label) {
  const badge = document.getElementById('connBadge');
  const dot = document.getElementById('telemetryDot') || document.querySelector('.telemetry-dot');
  const cls = state === 'ok' ? 'ok' : (state === 'auth' ? 'auth' : 'offline');
  if (badge) {
    badge.textContent = label;
    badge.className = 'badge ' + cls;
  }
  if (dot) {
    dot.className = 'telemetry-dot ' + cls;
  }
}
function isLocalHostname() {
  return /^(localhost|127\.|10\.|192\.168\.|172\.(1[6-9]|2\d|3[01])\.)/.test(window.location.hostname || '');
}
function updateApiTokenSettingsUI() {
  const tok = getStoredApiToken();
  const pill = document.getElementById('apiTokenStatusPill');
  const inp = document.getElementById('apiTokenInput');
  if (pill) {
    if (tok) {
      pill.textContent = 'Token saved';
      pill.className = 'fl-status-pill ok';
    } else {
      pill.textContent = 'LAN bypass';
      pill.className = 'fl-status-pill off';
    }
  }
  if (inp && document.activeElement !== inp) {
    inp.value = tok;
  }
}

// Theme setup: Default to Dark OLED Black
const savedTheme = localStorage.getItem('qnap_torrent_theme') || 'dark';
function applyTheme(t) {
  document.documentElement.setAttribute('data-theme', t);
  localStorage.setItem('qnap_torrent_theme', t);
  const btn = document.getElementById('themeBtn');
  if (btn) {
    btn.innerHTML = t === 'dark'
      ? '<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="5"/><path d="M12 1v2M12 21v2M4.22 4.22l1.42 1.42M18.36 18.36l1.42 1.42M1 12h2M21 12h2M4.22 19.78l1.42-1.42M18.36 5.64l1.42-1.42"/></svg>'
      : '<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z"/></svg>';
  }
}
applyTheme(savedTheme);
document.getElementById('themeBtn').onclick = () => {
  const cur = document.documentElement.getAttribute('data-theme') || 'dark';
  applyTheme(cur === 'dark' ? 'light' : 'dark');
};

let currentFilter = 'All';
let searchQuery = '';
let addDest = { category: 'Filme', destPath: '', freeSpaceBytes: 0 };
let tpbDest = { category: 'Filme', destPath: '', freeSpaceBytes: 0 };
let fsRoots = [];
let fsVolumes = [];
let fsShares = [];
let fsCategoryRoots = [];
let fsCategoriesMap = {};
let lastNasFreeBytes = 0;
let selectedFile = null;
let deleteTargetHash = null;
let allTorrents = [];
const dlHistory = new Array(30).fill(0);
const ulHistory = new Array(30).fill(0);

function esc(str) {
  return String(str == null ? '' : str)
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;');
}

function catClass(cat) {
  if (cat === 'Filme') return 'cat-Filme';
  if (cat === 'Seriale') return 'cat-Seriale';
  if (cat === 'Desene Animate') return 'cat-Desene';
  return 'cat-General';
}

function fmtSpeed(bytes) { return ((bytes || 0) / (1024 * 1024)).toFixed(1) + ' MB/s'; }

function fmtBytes(bytes) {
  if (!bytes || bytes <= 0) return '0 B';
  const units = ['B', 'KB', 'MB', 'GB', 'TB'];
  const i = Math.min(units.length - 1, Math.floor(Math.log(bytes) / Math.log(1024)));
  const val = bytes / Math.pow(1024, i);
  return (i >= 3 ? val.toFixed(2) : val.toFixed(1)) + ' ' + units[i];
}

function fmtEta(sec) {
  if (!sec || sec <= 0) return '';
  if (sec < 60) return sec + 's left';
  if (sec < 3600) return Math.floor(sec / 60) + 'm left';
  return (sec / 3600).toFixed(1) + 'h left';
}

function fmtMMSS(ms) {
  const s = Math.max(0, Math.floor(ms / 1000));
  const m = Math.floor(s / 60);
  const r = s % 60;
  return String(m).padStart(2, '0') + ':' + String(r).padStart(2, '0');
}

let toastTimer = null;
function showToast(msg, isErr, opts) {
  const el = document.getElementById('toastPill');
  if (!el) return;
  const hasAction = !!(opts && opts.actionLabel && typeof opts.onAction === 'function');
  el.innerHTML = '';
  if (hasAction) {
    const span = document.createElement('span');
    span.textContent = msg;
    const btn = document.createElement('button');
    btn.type = 'button';
    btn.className = 'toast-action-btn';
    btn.textContent = opts.actionLabel;
    btn.onclick = () => {
      if (toastTimer) clearTimeout(toastTimer);
      el.classList.remove('show', 'has-action');
      opts.onAction();
    };
    el.appendChild(span);
    el.appendChild(btn);
  } else {
    el.textContent = msg;
  }
  el.className = 'toast-pill show' + (isErr ? ' err' : '') + (hasAction ? ' has-action' : '');
  if (toastTimer) clearTimeout(toastTimer);
  const dur = (opts && opts.duration) ? opts.duration : (hasAction ? 5200 : 3200);
  toastTimer = setTimeout(() => { el.classList.remove('show', 'has-action'); }, dur);
}

function shortPathLabel(destObj, fallbackLabel) {
  if (destObj && destObj.destPath) {
    const parts = destObj.destPath.split('/').filter(Boolean);
    return parts.length ? parts[parts.length - 1] : destObj.destPath;
  }
  if (destObj && destObj.category) return destObj.category;
  return fallbackLabel || 'General';
}

function freeOf(obj) {
  if (!obj) return 0;
  return obj.free_space_bytes || obj.free_bytes || 0;
}

function getCategoryNames() {
  const seen = new Set();
  const out = [];
  const push = name => {
    const v = String(name || '').trim();
    if (!v || seen.has(v)) return;
    seen.add(v);
    out.push(v);
  };
  if (fsCategoryRoots.length) {
    fsCategoryRoots.forEach(r => push(r.category || r.label));
  }
  Object.keys(fsCategoriesMap || {}).forEach(push);
  if (!out.length && fsRoots.length) {
    fsRoots.forEach(r => {
      if (!r.kind || r.kind === 'category') push(r.category);
    });
  }
  if (!out.length) {
    return ['Filme', 'Seriale', 'Desene Animate', 'General'];
  }
  return out;
}

function freeForDest(destObj) {
  if (destObj && destObj.freeSpaceBytes > 0) return destObj.freeSpaceBytes;
  const targetPath = destObj && destObj.destPath;
  const targetCat = destObj && destObj.category;
  if (targetPath) {
    const pool = [].concat(fsCategoryRoots, fsShares, fsVolumes, fsRoots);
    let best = null;
    for (let i = 0; i < pool.length; i++) {
      const r = pool[i];
      if (!r || !r.path) continue;
      if (targetPath === r.path || targetPath.indexOf(r.path.replace(/\/+$/, '') + '/') === 0) {
        if (!best || r.path.length > best.path.length) best = r;
      }
    }
    if (best && freeOf(best) > 0) return freeOf(best);
  }
  if (targetCat) {
    const rt = fsCategoryRoots.find(r => r.category === targetCat) || fsRoots.find(r => r.category === targetCat);
    if (rt && freeOf(rt) > 0) return freeOf(rt);
  }
  return lastNasFreeBytes;
}

function updateAddDestUI() {
  const preview = document.getElementById('addDestPreview');
  const resolved = addDest.destPath || fsCategoriesMap[addDest.category] || addDest.category;
  if (preview) preview.textContent = 'Save to: ' + resolved;
  document.querySelectorAll('#catPicker .cat-choice').forEach(b => {
    b.classList.toggle('selected', !addDest.destPath && b.dataset.cat === addDest.category);
  });
}

function updateTabDestButtons() {
  const tpbBtn = document.getElementById('tpbDestBtn');
  if (tpbBtn) {
    tpbBtn.textContent = 'Save to: ' + shortPathLabel(tpbDest, 'Filme') + ' ▾';
  }
}

function renderDynamicCatPickers() {
  const list = getCategoryNames();
  if (!list.includes(addDest.category)) addDest.category = list[0];
  if (!list.includes(tpbDest.category)) tpbDest.category = list[0];

  const addPicker = document.getElementById('catPicker');
  if (addPicker) {
    addPicker.innerHTML = list.map(c =>
      '<button type="button" class="cat-pill ' + catClass(c) + ' cat-choice' + (!addDest.destPath && addDest.category === c ? ' selected' : '') + '" data-cat="' + esc(c) + '">' + esc(c) + '</button>'
    ).join('');
    addPicker.querySelectorAll('.cat-choice').forEach(btn => {
      btn.onclick = () => {
        const c = btn.dataset.cat;
        const rt = fsCategoryRoots.find(r => r.category === c) || fsRoots.find(r => r.category === c);
        addDest = { category: c, destPath: '', freeSpaceBytes: freeOf(rt) };
        updateAddDestUI();
      };
    });
  }
  updateAddDestUI();
  updateTabDestButtons();
  if (typeof renderFlLoadCatPicker === 'function') renderFlLoadCatPicker();
}

async function loadFsRoots() {
  try {
    const res = await fetch(apiUrl('/api/fs/roots'));
    if (!res.ok) return;
    const data = await res.json();
    fsRoots = Array.isArray(data.roots) ? data.roots : [];
    fsCategoriesMap = data.categories || {};
    fsVolumes = (Array.isArray(data.volumes) && data.volumes.length)
      ? data.volumes
      : fsRoots.filter(r => r.kind === 'volume');
    fsShares = (Array.isArray(data.shares) && data.shares.length)
      ? data.shares
      : fsRoots.filter(r => r.kind === 'share');
    fsCategoryRoots = (Array.isArray(data.category_roots) && data.category_roots.length)
      ? data.category_roots
      : fsRoots.filter(r => !r.kind || r.kind === 'category');
    if (Array.isArray(data.volumes)) {
      nasVolumes = data.volumes;
    } else if (fsVolumes.length) {
      nasVolumes = fsVolumes;
    }
    renderVolumeStrip();
    renderDynamicCatPickers();
    if (document.getElementById('fsBrowserModal').classList.contains('open')) {
      renderFsRootPills();
      if (fsState.view === 'ROOT') {
        const fi = document.getElementById('fsFilterInput');
        if (fi) {
          const totalCount = fsVolumes.length + fsShares.length + getResolvedCategoryShortcuts().length;
          fi.style.display = totalCount > 10 ? 'block' : 'none';
        }
        renderFsRootView();
        updateFsToolbarState();
      }
    }
  } catch (e) {}
}

const TV_TITLE_RE = /(?:^|\b)(S\d{1,2}(?:E\d{1,3}(?:-?E\d{1,3})?)?|\d{1,2}x\d{1,3})\b/i;
const YEAR_TITLE_RE = /\b(19[2-9]\d|20[0-3]\d)\b/;
const TECH_TITLE_RE = /\b(2160p|1080p|1080i|720p|480p|4K|UHD|WEB-?DL|WEBRip|Blu-?Ray|BDRip|HDRip|DVDRip|HDTV|REMUX|NF|AMZN|DSNP|ATVP|HMAX|HULU|PMTP|PCOK|DDP(?:\d(?:\.\d)?)?|DD(?:\d(?:\.\d)?)?|AAC(?:\d(?:\.\d)?)?|AC3|DTS(?:-HD)?|Atmos|TrueHD|FLAC|x264|x265|H\.?264|H\.?265|HEVC|AV1|XviD|HDR10\+?|HDR|DV|Dolby\.?Vision|10bit|8bit|PROPER|REPACK|MULTI|DUAL|RO|SUBBED|DUBBED|EXTENDED|UNRATED|IMAX)\b/i;

function cleanTorrentTitle(raw) {
  let s = String(raw || '').trim();
  if (!s) return 'Download';
  s = s.replace(/\[[^\]]*\]/g, ' ')
    .replace(/_/g, ' ')
    .replace(/(?<!\d)\.|\.(?!\d)/g, ' ')
    .replace(/\s+/g, ' ')
    .trim();

  const tvM = TV_TITLE_RE.exec(s);
  if (tvM) {
    const prefix = s.slice(0, tvM.index).replace(/^[ .\-•(]+|[ .\-•(]+$/g, '').replace(/\(\s*\)/g, '').trim();
    const rawCode = tvM[1];
    const code = (rawCode.toLowerCase().includes('x') && !rawCode.toLowerCase().startsWith('s'))
      ? rawCode.toLowerCase()
      : rawCode.toUpperCase();
    if (prefix) return prefix + ' • ' + code;
  }

  const yrM = YEAR_TITLE_RE.exec(s);
  if (yrM) {
    const prefix = s.slice(0, yrM.index).replace(/^[ .\-•(]+|[ .\-•(]+$/g, '').replace(/\(\s*\)/g, '').trim();
    if (prefix) return prefix + ' (' + yrM[1] + ')';
  }

  const techM = TECH_TITLE_RE.exec(s);
  if (techM) {
    const prefix = s.slice(0, techM.index).replace(/^[ .\-•(]+|[ .\-•(]+$/g, '').trim();
    if (prefix) return prefix;
  }

  const fb = s.replace(/-[A-Za-z0-9]{2,12}$/, '').replace(/^[ .\-]+|[ .\-]+$/g, '');
  return fb || String(raw || '').trim();
}

const CARD_BADGE_RULES = [
  [/\b(2160p|4K|UHD)\b/i, '4K'],
  [/\b1080p\b/i, '1080p'],
  [/\b720p\b/i, '720p'],
  [/\bWEB-?DL\b/i, 'WEB-DL'],
  [/\bWEBRip\b/i, 'WEBRip'],
  [/\b(Blu-?Ray|REMUX)\b/i, 'BluRay'],
  [/\b(HDR(?:10\+?)?|Dolby\.?Vision)\b/i, 'HDR'],
  [/\bAtmos\b/i, 'Atmos']
];

function extractCardTechBadges(raw) {
  if (!raw) return [];
  const out = [];
  for (let i = 0; i < CARD_BADGE_RULES.length; i++) {
    const re = CARD_BADGE_RULES[i][0];
    const lbl = CARD_BADGE_RULES[i][1];
    if (re.test(raw) && out.indexOf(lbl) === -1) {
      out.push(lbl);
      if (out.length >= 3) break;
    }
  }
  return out;
}

let sparkScrubIdx = null;
let sparkLastDl = 0;
let sparkLastUl = 0;

function splitSpeedParts(bytesPerSec) {
  const b = bytesPerSec || 0;
  if (b <= 0) return { val: '0.0', unit: 'MB/s' };
  const mb = b / (1024 * 1024);
  if (mb >= 0.1) return { val: mb.toFixed(1), unit: 'MB/s' };
  return { val: Math.round(b / 1024).toString(), unit: 'KB/s' };
}

function drawSmoothCubic(ctx, pts) {
  if (!pts.length) return;
  ctx.moveTo(pts[0].x, pts[0].y);
  for (let i = 0; i < pts.length - 1; i++) {
    const p0 = pts[i], p1 = pts[i + 1];
    const cx = (p0.x + p1.x) / 2;
    ctx.bezierCurveTo(cx, p0.y, cx, p1.y, p1.x, p1.y);
  }
}

function renderSparkline() {
  const canvas = document.getElementById('throughputCanvas');
  const box = document.getElementById('sparkBox');
  if (!canvas || !box) return;
  const rect = box.getBoundingClientRect();
  if (rect.width < 10 || rect.height < 10) return;

  const dpr = window.devicePixelRatio || 1;
  const w = rect.width;
  const h = rect.height;
  if (canvas.width !== Math.round(w * dpr) || canvas.height !== Math.round(h * dpr)) {
    canvas.width = Math.round(w * dpr);
    canvas.height = Math.round(h * dpr);
  }

  const ctx = canvas.getContext('2d');
  ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
  ctx.clearRect(0, 0, w, h);

  const cs = getComputedStyle(document.documentElement);
  const dlColor = cs.getPropertyValue('--dl-color').trim() || '#38BDF8';
  const ulColor = cs.getPropertyValue('--ul-color').trim() || '#818CF8';
  const mutedColor = cs.getPropertyValue('--muted').trim() || '#94A3B8';

  const padL = 12, padR = 12, padT = 14, padB = 16;
  const cw = Math.max(1, w - padL - padR);
  const ch = Math.max(1, h - padT - padB);
  const baseY = padT + ch;

  ctx.save();
  ctx.strokeStyle = mutedColor;
  ctx.globalAlpha = 0.14;
  ctx.lineWidth = 1;
  ctx.setLineDash([5, 6]);
  [0.25, 0.5, 0.75].forEach(frac => {
    const gy = padT + ch * frac;
    ctx.beginPath();
    ctx.moveTo(padL, gy);
    ctx.lineTo(padL + cw, gy);
    ctx.stroke();
  });
  ctx.restore();

  const peakDl = Math.max(0, ...dlHistory);
  const peakBadge = document.getElementById('sparkPeakBadge');
  if (peakBadge) {
    if (peakDl > 0) {
      peakBadge.textContent = 'PEAK ' + fmtSpeed(peakDl);
      peakBadge.classList.add('accent');
    } else {
      peakBadge.textContent = 'IDLE';
      peakBadge.classList.remove('accent');
    }
  }

  const allIdle = sparkLastDl <= 0 && sparkLastUl <= 0 && dlHistory.every(v => v <= 0) && ulHistory.every(v => v <= 0);
  if (allIdle && sparkScrubIdx === null) {
    ctx.save();
    ctx.strokeStyle = dlColor;
    ctx.globalAlpha = 0.28;
    ctx.lineWidth = 1.5;
    ctx.setLineDash([8, 6]);
    ctx.beginPath();
    ctx.moveTo(padL, baseY);
    ctx.lineTo(padL + cw, baseY);
    ctx.stroke();
    ctx.setLineDash([]);
    ctx.fillStyle = dlColor;
    ctx.globalAlpha = 0.22;
    ctx.beginPath();
    ctx.arc(padL + cw, baseY, 5, 0, Math.PI * 2);
    ctx.fill();
    ctx.globalAlpha = 0.65;
    ctx.beginPath();
    ctx.arc(padL + cw, baseY, 2.5, 0, Math.PI * 2);
    ctx.fill();
    ctx.restore();
    return;
  }

  const maxVal = Math.max(1024 * 1024, ...dlHistory, ...ulHistory);
  const stepX = cw / Math.max(1, dlHistory.length - 1);
  const dlPts = dlHistory.map((v, i) => ({ x: padL + i * stepX, y: baseY - (v / maxVal) * ch }));
  const ulPts = ulHistory.map((v, i) => ({ x: padL + i * stepX, y: baseY - (v / maxVal) * ch }));

  ctx.save();
  ctx.beginPath();
  ctx.moveTo(dlPts[0].x, baseY);
  ctx.lineTo(dlPts[0].x, dlPts[0].y);
  for (let i = 0; i < dlPts.length - 1; i++) {
    const p0 = dlPts[i], p1 = dlPts[i + 1];
    const cx = (p0.x + p1.x) / 2;
    ctx.bezierCurveTo(cx, p0.y, cx, p1.y, p1.x, p1.y);
  }
  ctx.lineTo(dlPts[dlPts.length - 1].x, baseY);
  ctx.closePath();
  const grad = ctx.createLinearGradient(0, padT, 0, baseY);
  grad.addColorStop(0, dlColor.indexOf('#') === 0 ? dlColor + '48' : 'rgba(56,189,248,0.28)');
  grad.addColorStop(1, 'rgba(0,0,0,0)');
  ctx.fillStyle = grad;
  ctx.fill();
  ctx.restore();

  ctx.save();
  ctx.strokeStyle = ulColor;
  ctx.lineWidth = 2;
  ctx.lineCap = 'round';
  ctx.lineJoin = 'round';
  ctx.beginPath();
  drawSmoothCubic(ctx, ulPts);
  ctx.stroke();
  ctx.restore();

  ctx.save();
  ctx.strokeStyle = dlColor;
  ctx.lineWidth = 2.4;
  ctx.lineCap = 'round';
  ctx.lineJoin = 'round';
  ctx.beginPath();
  drawSmoothCubic(ctx, dlPts);
  ctx.stroke();
  ctx.restore();

  if (sparkScrubIdx !== null) {
    const idx = Math.max(0, Math.min(dlPts.length - 1, sparkScrubIdx));
    const sx = dlPts[idx].x;
    const sDlY = dlPts[idx].y;
    const sUlY = ulPts[idx].y;

    ctx.save();
    ctx.strokeStyle = dlColor;
    ctx.globalAlpha = 0.65;
    ctx.lineWidth = 1.5;
    ctx.beginPath();
    ctx.moveTo(sx, padT - 4);
    ctx.lineTo(sx, baseY + 4);
    ctx.stroke();
    ctx.restore();

    ctx.fillStyle = ulColor;
    ctx.beginPath(); ctx.arc(sx, sUlY, 3.2, 0, Math.PI * 2); ctx.fill();
    ctx.fillStyle = dlColor;
    ctx.beginPath(); ctx.arc(sx, sDlY, 3.6, 0, Math.PI * 2); ctx.fill();
  } else {
    const lastDl = dlPts[dlPts.length - 1];
    const lastUl = ulPts[ulPts.length - 1];
    const pulse = (Date.now() % 1400) / 1400;
    if (sparkLastDl > 0 || sparkLastUl > 0) {
      ctx.save();
      ctx.fillStyle = dlColor;
      ctx.globalAlpha = 0.35 * (1 - pulse);
      ctx.beginPath();
      ctx.arc(lastDl.x, lastDl.y, 4 + 7 * pulse, 0, Math.PI * 2);
      ctx.fill();
      ctx.restore();
    }
    ctx.fillStyle = ulColor;
    ctx.beginPath(); ctx.arc(lastUl.x, lastUl.y, 2.8, 0, Math.PI * 2); ctx.fill();
    ctx.fillStyle = dlColor;
    ctx.beginPath(); ctx.arc(lastDl.x, lastDl.y, 3.4, 0, Math.PI * 2); ctx.fill();
  }
}

(function initSparkScrub() {
  const box = document.getElementById('sparkBox');
  const readout = document.getElementById('sparkReadout');
  if (!box || !readout) return;
  function updateScrub(clientX) {
    const rect = box.getBoundingClientRect();
    const padL = 12, padR = 12;
    const cw = Math.max(1, rect.width - padL - padR);
    const rel = Math.max(0, Math.min(cw, clientX - rect.left - padL));
    const idx = Math.round((rel / cw) * (dlHistory.length - 1));
    sparkScrubIdx = idx;
    const secAgo = dlHistory.length - 1 - idx;
    readout.textContent = 'T-' + secAgo + 's • ↓ ' + fmtSpeed(dlHistory[idx] || 0) + ' • ↑ ' + fmtSpeed(ulHistory[idx] || 0);
    readout.classList.add('visible');
    const rW = readout.offsetWidth || 160;
    const targetX = padL + (idx / Math.max(1, dlHistory.length - 1)) * cw - rW / 2;
    const clampedX = Math.max(8, Math.min(rect.width - rW - 8, targetX));
    readout.style.left = clampedX + 'px';
    renderSparkline();
  }
  box.addEventListener('pointerdown', e => updateScrub(e.clientX));
  box.addEventListener('pointermove', e => {
    if (e.pointerType === 'mouse' || e.buttons > 0) updateScrub(e.clientX);
  });
  box.addEventListener('pointerleave', () => {
    sparkScrubIdx = null;
    readout.classList.remove('visible');
    renderSparkline();
  });
  box.addEventListener('pointerup', () => {
    if (sparkScrubIdx !== null) {
      setTimeout(() => {
        sparkScrubIdx = null;
        readout.classList.remove('visible');
        renderSparkline();
      }, 900);
    }
  });
  window.addEventListener('resize', renderSparkline);
})();

function render() {
  const list = document.getElementById('torrentList');
  if (!list) return;
  const allBtn = document.querySelector('.seg-filter-btn[data-filter="All"]');
  if (allBtn) allBtn.textContent = 'All (' + allTorrents.length + ')';

  const q = searchQuery.trim().toLowerCase();
  const items = allTorrents.filter(t => {
    if (q) {
      const rawName = (t.name || '').toLowerCase();
      const cleanName = cleanTorrentTitle(t.name || '').toLowerCase();
      if (!rawName.includes(q) && !cleanName.includes(q)) return false;
    }
    if (currentFilter === 'Active') return t.status === 'Downloading' || t.status === 'Seeding';
    if (currentFilter === 'Completed') return t.status === 'Done' || (t.progress || 0) >= 100;
    if (currentFilter === 'Paused') return t.status === 'Paused';
    return true;
  });

  if (!items.length) {
    list.innerHTML = '<div class="empty">No tasks match the current view.</div>';
    return;
  }

  list.innerHTML = items.map(t => {
    const pctNum = Math.min(100, Math.max(0, t.progress || 0));
    const pct = pctNum.toFixed(1);
    const paused = t.status === 'Paused';
    const isSeeding = t.status === 'Seeding';
    const isDone = (t.status === 'Done' || pctNum >= 100) && !isSeeding;
    const eta = fmtEta(t.eta_seconds);
    const dlRate = t.download_speed != null ? t.download_speed : (t.download_rate || 0);
    const ulRate = t.upload_speed != null ? t.upload_speed : (t.upload_rate || 0);
    const totalBytes = t.total_bytes != null ? t.total_bytes : (t.size || 0);
    const selFiles = t.selected_files != null ? t.selected_files : (t.files_selected || 0);
    const totalFiles = t.file_count != null ? t.file_count : (t.files_total || 0);

    const cleanTitle = cleanTorrentTitle(t.name);
    const badges = extractCardTechBadges(t.name);
    const sizeLbl = totalBytes > 0 ? fmtBytes(totalBytes) : '';

    let statusHtml = '';
    if (isDone) {
      statusHtml = '<span class="status-pill done"><svg width="11" height="11" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"><polyline points="20 6 9 17 4 12"/></svg>Done</span>';
    } else if (paused) {
      statusHtml = '<span class="status-pill paused">Paused</span>';
    } else {
      statusHtml = '<span class="status-pct mono">' + Math.round(pctNum) + '%</span>';
    }

    const subParts = [];
    if (isDone) {
      if (sizeLbl) subParts.push(sizeLbl);
      badges.forEach(b => subParts.push(b));
      if (!subParts.length) subParts.push('Completed');
    } else if (isSeeding) {
      subParts.push('Seeding • ↑ ' + fmtSpeed(ulRate));
      if (sizeLbl) subParts.push(sizeLbl);
    } else if (paused) {
      subParts.push('Paused • ' + Math.round(pctNum) + '%');
      if (sizeLbl) subParts.push(sizeLbl);
    } else {
      subParts.push('↓ ' + fmtSpeed(dlRate));
      if (eta) subParts.push('ETA ' + eta);
      if (sizeLbl) subParts.push(sizeLbl);
    }

    const trackCls = isDone ? ' done' : '';
    const fillCls = isDone ? ' done' : (paused ? ' paused' : '');
    const subFolder = t.dest_path ? (t.dest_path.split('/').filter(Boolean).pop() || '') : '';
    const showSubFolder = subFolder && subFolder.toLowerCase() !== (t.category || '').toLowerCase();

    return '<div class="card" data-torrent-hash="' + esc(t.info_hash) + '">' +
      '<div class="card-main" onclick="if(!event.target.closest(\'button\'))window.openDetails(\'' + esc(t.info_hash) + '\')">' +
        '<div class="card-head">' +
          '<div class="card-title" title="' + esc(t.name) + '">' + esc(cleanTitle) + '</div>' +
          statusHtml +
        '</div>' +
        '<div class="card-sub mono">' + esc(subParts.join(' • ')) + '</div>' +
        '<div class="progress-track' + trackCls + '"><div class="progress-fill' + fillCls + '" style="width:' + pct + '%"></div></div>' +
        '<div class="card-foot">' +
          '<div class="card-meta">' +
            '<span class="cat-pill ' + catClass(t.category) + '">' + esc(t.category || 'General') + '</span>' +
            '<button type="button" class="files-chip mono" onclick="window.openFiles(\'' + esc(t.info_hash) + '\',\'' + esc(t.name).replace(/'/g, "\\'") + '\')">Files ' + selFiles + '/' + totalFiles + '</button>' +
            (t.sequential && !isDone ? '<span class="seq-chip mono" title="Sequential Download Mode">SEQ</span>' : '') +
            (showSubFolder ? '<span class="mono" style="font-size:11px;opacity:0.75" title="' + esc(t.dest_path) + '">' + esc(subFolder) + '</span>' : '') +
          '</div>' +
          '<div class="card-actions">' +
            '<button type="button" class="circle-btn ' + (paused ? 'btn-play' : '') + '" onclick="window.togglePause(\'' + esc(t.info_hash) + '\',' + paused + ')" title="' + (paused ? 'Resume' : 'Pause') + '">' + (paused ? '<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><polygon points="6 4 20 12 6 20 6 4"/></svg>' : '<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><rect x="6" y="4" width="4" height="16"/><rect x="14" y="4" width="4" height="16"/></svg>') + '</button>' +
            '<button type="button" class="circle-btn btn-del" onclick="window.openDelete(\'' + esc(t.info_hash) + '\',\'' + esc(t.name).replace(/'/g, "\\'") + '\')" title="Delete"><svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><polyline points="3 6 5 6 21 6"/><path d="M19 6l-1 14H6L5 6"/><path d="M10 11v6M14 11v6"/><path d="M9 6V4h6v2"/></svg></button>' +
          '</div>' +
        '</div>' +
      '</div>' +
    '</div>';
  }).join('');
}

async function refresh() {
  try {
    const res = await fetch(apiUrl('/api/torrents'));
    if (res.status === 401) {
      setConnStatus('auth', 'Auth Required');
      const telEl = document.getElementById('telemetryText');
      if (telEl && (telEl.textContent.indexOf('— free') !== -1 || telEl.textContent.indexOf('Offline') !== -1)) {
        telEl.textContent = 'TS-230 • Auth required';
      }
      return 'auth';
    }
    if (!res.ok) throw new Error('HTTP ' + res.status);
    const data = await res.json();
    allTorrents = data.torrents || [];
    const dl = data.total_download || 0;
    const ul = data.total_upload || 0;
    sparkLastDl = dl;
    sparkLastUl = ul;
    dlHistory.push(dl); dlHistory.shift();
    ulHistory.push(ul); ulHistory.shift();
    renderSparkline();

    const dlParts = splitSpeedParts(dl);
    const ulParts = splitSpeedParts(ul);
    const dlValEl = document.getElementById('dlSpeedVal');
    const dlUnitEl = document.getElementById('dlSpeedUnit');
    const ulValEl = document.getElementById('ulSpeedVal');
    const ulUnitEl = document.getElementById('ulSpeedUnit');
    if (dlValEl) dlValEl.textContent = dlParts.val;
    if (dlUnitEl) dlUnitEl.textContent = dlParts.unit;
    if (ulValEl) ulValEl.textContent = ulParts.val;
    if (ulUnitEl) ulUnitEl.textContent = ulParts.unit;
    if (data.free_space_bytes) lastNasFreeBytes = data.free_space_bytes;
    if (Array.isArray(data.volumes)) nasVolumes = data.volumes;
    if (typeof data.temp_c === 'number') nasTempC = data.temp_c;
    if (typeof data.turtle_enabled === 'boolean') {
      turtleState.enabled = data.turtle_enabled;
      if (typeof data.turtle_download_kbps === 'number') turtleState.dlKBps = data.turtle_download_kbps;
      if (typeof data.turtle_upload_kbps === 'number') turtleState.ulKBps = data.turtle_upload_kbps;
      updateTurtleUI();
    }
    if (typeof data.temp_staging_enabled === 'boolean') {
      tempStagingEnabled = data.temp_staging_enabled;
    }
    if (document.getElementById('fsBrowserModal').classList.contains('open')) {
      renderVolumeStrip();
      if (fsState.view === 'ROOT' && fsState.freeSpaceBytes <= 0 && data.free_space_bytes) {
        document.getElementById('fsFreeBadge').textContent = fmtBytes(data.free_space_bytes) + ' free';
      }
    }
    const freeStr = data.free_space_bytes ? fmtBytes(data.free_space_bytes) + ' free' : 'Online';
    const tempStr = data.temp_c ? ' • ' + data.temp_c + '°C' : '';
    document.getElementById('telemetryText').textContent = 'TS-230 • ' + freeStr + tempStr;
    setConnStatus('ok', isLocalHostname() ? 'LAN' : 'Remote');
    render();
    if (typeof syncFileListClientStates === 'function') syncFileListClientStates();
    return 'ok';
  } catch (e) {
    setConnStatus('offline', 'Offline');
    const telEl = document.getElementById('telemetryText');
    if (telEl && (telEl.textContent.indexOf('— free') !== -1 || telEl.textContent.indexOf('Auth required') !== -1)) {
      telEl.textContent = 'TS-230 • Offline';
    }
    return 'offline';
  }
}

/* =========================================================
   DUAL-MODE FULL-NAS FOLDER BROWSER (#fsBrowserModal)
   ========================================================= */
let fsState = {
  mode: 'BROWSE_ONLY',
  view: 'ROOT',
  currentPath: '',
  parent: '',
  canGoUp: false,
  rootCategory: '',
  rootPath: '',
  volume: '',
  freeSpaceBytes: 0,
  totalBytes: 0,
  dirs: [],
  files: [],
  entries: [],
  filter: '',
  highlightPath: '',
  onPick: null
};

function getResolvedCategoryShortcuts() {
  if (fsCategoryRoots.length) {
    return fsCategoryRoots.map(r => ({
      category: r.category || r.label || r.path,
      label: r.label || r.category || r.path,
      path: r.path || '',
      volume: r.volume || '',
      free_space_bytes: freeOf(r)
    })).filter(r => r.path);
  }
  const mapKeys = Object.keys(fsCategoriesMap || {});
  if (mapKeys.length) {
    return mapKeys.map(k => ({
      category: k,
      label: k,
      path: fsCategoriesMap[k],
      volume: '',
      free_space_bytes: 0
    })).filter(r => r.path);
  }
  return fsRoots.filter(r => (!r.kind || r.kind === 'category') && r.path).map(r => ({
    category: r.category || r.label || r.path,
    label: r.label || r.category || r.path,
    path: r.path,
    volume: r.volume || '',
    free_space_bytes: freeOf(r)
  }));
}

function updateFsToolbarState() {
  const isRoot = fsState.view === 'ROOT';
  const upBtn = document.getElementById('fsUpBtn');
  if (upBtn) {
    upBtn.disabled = isRoot;
    upBtn.title = isRoot ? 'At NAS Root' : (fsState.canGoUp && fsState.parent ? 'Up to parent folder' : 'Up to NAS Root');
  }
  const newBtn = document.getElementById('fsNewFolderBtn');
  if (newBtn) newBtn.disabled = isRoot || !fsState.currentPath;
  const primaryBtn = document.getElementById('fsPrimaryBtn');
  if (primaryBtn) {
    primaryBtn.textContent = fsState.mode === 'BROWSE_ONLY' ? '+ Add Torrent Here' : 'Use This Folder';
    primaryBtn.disabled = isRoot || !fsState.currentPath;
  }
  const freeBadge = document.getElementById('fsFreeBadge');
  if (freeBadge) {
    const fBytes = isRoot ? lastNasFreeBytes : fsState.freeSpaceBytes;
    if (fBytes > 0) {
      freeBadge.textContent = fmtBytes(fBytes) + ' free';
    } else {
      freeBadge.textContent = isRoot ? 'NAS Root' : '— free';
    }
  }
  const footerPath = document.getElementById('fsFooterPath');
  if (footerPath) {
    if (isRoot) {
      footerPath.textContent = 'Select a volume, shared folder, or category to browse';
    } else {
      footerPath.textContent = fsState.mode === 'BROWSE_ONLY' ? fsState.currentPath : ('Destination: ' + fsState.currentPath);
    }
  }
}

function showFsRootView() {
  fsState.view = 'ROOT';
  fsState.currentPath = '';
  fsState.parent = '';
  fsState.canGoUp = false;
  fsState.rootCategory = '';
  fsState.rootPath = '';
  fsState.volume = '';
  fsState.dirs = [];
  fsState.files = [];
  fsState.entries = [];
  fsState.filter = '';
  document.getElementById('fsMkdirBar').style.display = 'none';
  const filterInput = document.getElementById('fsFilterInput');
  if (filterInput) {
    filterInput.value = '';
    filterInput.placeholder = 'Filter volumes, shares & categories...';
    const totalCount = fsVolumes.length + fsShares.length + getResolvedCategoryShortcuts().length;
    filterInput.style.display = totalCount > 10 ? 'block' : 'none';
  }
  renderVolumeStrip();
  renderFsRootPills();
  renderFsBreadcrumbs();
  renderFsRootView();
  updateFsToolbarState();
}

function openFsBrowser(opts) {
  fsState.mode = (opts && opts.mode) || 'BROWSE_ONLY';
  fsState.onPick = (opts && opts.onPick) || null;
  fsState.filter = '';
  fsState.highlightPath = '';
  const filterInput = document.getElementById('fsFilterInput');
  if (filterInput) filterInput.value = '';
  document.getElementById('fsMkdirBar').style.display = 'none';

  document.getElementById('fsBrowserTitle').textContent =
    fsState.mode === 'BROWSE_ONLY' ? 'NAS Explorer' : 'Choose Download Folder';

  let startPath = (opts && opts.initialPath) || '';
  if (opts && opts.openRoot) {
    startPath = '';
  } else if (!startPath && opts && opts.initialCategory && fsCategoriesMap[opts.initialCategory]) {
    startPath = fsCategoriesMap[opts.initialCategory];
  }

  renderVolumeStrip();
  document.getElementById('fsBrowserModal').classList.add('open');

  if (!fsRoots.length || (!fsVolumes.length && !fsShares.length)) {
    loadFsRoots();
  }

  if (startPath) {
    loadFsDir(startPath);
  } else {
    showFsRootView();
  }
}

function renderFsRootPills() {
  const box = document.getElementById('fsRootPills');
  if (!box) return;
  const shortcuts = getResolvedCategoryShortcuts();
  let html = '<button type="button" class="filter-pill' + (fsState.view === 'ROOT' ? ' active' : '') + '" data-fs-root="1">NAS Root</button>';
  html += shortcuts.map(r => {
    const active = fsState.view === 'DIR' && (fsState.currentPath === r.path || (fsState.rootPath && fsState.rootPath === r.path));
    return '<button type="button" class="filter-pill' + (active ? ' active' : '') + '" data-fs-path="' + esc(r.path) + '">' + esc(r.category) + '</button>';
  }).join('');
  box.innerHTML = html;
}

window.fsJumpRoot = function(p) {
  if (!p) {
    showFsRootView();
    return;
  }
  loadFsDir(p);
};

function renderFsBreadcrumbs() {
  const box = document.getElementById('fsBreadcrumbs');
  if (!box) return;
  if (fsState.view === 'ROOT') {
    box.innerHTML = '<button type="button" class="fs-crumb active" data-fs-root="1">NAS Root</button>';
    return;
  }
  const cur = fsState.currentPath || '';
  const root = fsState.rootPath || '';
  const crumbs = [{ label: 'NAS Root', path: '', isRoot: true }];

  if (cur) {
    if (root && (cur === root || cur.indexOf(root.replace(/\/+$/, '') + '/') === 0)) {
      const cleanRoot = root.replace(/\/+$/, '') || '/';
      const rootLabel = fsState.rootCategory || cleanRoot.split('/').filter(Boolean).pop() || cleanRoot;
      crumbs.push({ label: rootLabel, path: cleanRoot, isRoot: false });
      const rel = cur.slice(cleanRoot.length).replace(/^\/+/, '');
      let acc = cleanRoot;
      rel.split('/').filter(Boolean).forEach(seg => {
        acc = (acc === '/' ? '' : acc) + '/' + seg;
        crumbs.push({ label: seg, path: acc, isRoot: false });
      });
    } else {
      let acc = '';
      cur.split('/').filter(Boolean).forEach(seg => {
        acc += '/' + seg;
        crumbs.push({ label: seg, path: acc, isRoot: false });
      });
    }
  }

  box.innerHTML = crumbs.map((c, idx) =>
    (idx > 0 ? '<span style="color:var(--muted)">/</span>' : '') +
    '<button type="button" class="fs-crumb' + (idx === crumbs.length - 1 ? ' active' : '') + '" ' +
      (c.isRoot ? 'data-fs-root="1"' : 'data-fs-path="' + esc(c.path) + '"') +
      ' title="' + esc(c.isRoot ? 'NAS Root' : c.path) + '">' + esc(c.label) + '</button>'
  ).join('');
}

function renderFsRootView() {
  const body = document.getElementById('fsBrowserBody');
  if (!body) return;
  const q = (fsState.filter || '').trim().toLowerCase();

  const vols = (fsVolumes.length ? fsVolumes : []).filter(v => {
    if (!q) return true;
    const hay = ((v.label || '') + ' ' + (v.path || '') + ' ' + (v.mount_hint || '') + ' ' + (v.categories || []).join(' ')).toLowerCase();
    return hay.indexOf(q) !== -1;
  });

  const shares = (fsShares.length ? fsShares : []).filter(s => {
    if (!q) return true;
    const hay = ((s.label || '') + ' ' + (s.name || '') + ' ' + (s.category || '') + ' ' + (s.path || '') + ' ' + (s.volume || '')).toLowerCase();
    return hay.indexOf(q) !== -1;
  });

  const cats = getResolvedCategoryShortcuts().filter(c => {
    if (!q) return true;
    const hay = ((c.category || '') + ' ' + (c.label || '') + ' ' + (c.path || '') + ' ' + (c.volume || '')).toLowerCase();
    return hay.indexOf(q) !== -1;
  });

  if (!vols.length && !shares.length && !cats.length) {
    if (q) {
      body.innerHTML = '<div class="empty">No volumes, shares, or categories match &quot;' + esc(q) + '&quot;.</div>';
    } else {
      body.innerHTML = '<div class="inline-banner warn"><span>No NAS storage roots returned yet.</span><button type="button" class="filter-pill active" id="fsReloadRootsBtn">Retry</button></div>';
      const rb = document.getElementById('fsReloadRootsBtn');
      if (rb) rb.onclick = () => loadFsRoots();
    }
    return;
  }

  let html = '';

  if (vols.length) {
    html += '<div><div class="fs-section-lbl"><span>Volumes (' + vols.length + ')</span></div><div class="fs-vol-grid">';
    html += vols.map(v => {
      const targetPath = v.path || (v.categories && v.categories.length && fsCategoriesMap[v.categories[0]]) || '';
      const fBytes = freeOf(v);
      const tBytes = v.total_bytes || 0;
      let pct = typeof v.used_percent === 'number' ? v.used_percent : 0;
      if (!pct && tBytes > 0 && fBytes >= 0) {
        pct = Math.max(0, Math.min(100, ((tBytes - fBytes) / tBytes) * 100));
      }
      pct = Math.min(100, Math.max(0, pct));
      const barCls = pct >= 95 ? 'crit' : (pct >= 85 ? 'warn' : '');
      const statTxt = tBytes > 0 ? (fmtBytes(fBytes) + ' free / ' + fmtBytes(tBytes)) : (fBytes > 0 ? fmtBytes(fBytes) + ' free' : 'Open volume');
      const hintTxt = v.mount_hint || v.path || '';
      const catsChips = (v.categories || []).slice(0, 4).map(c => '<span class="vol-cat-chip">' + esc(c) + '</span>').join('');
      return '<button type="button" class="fs-vol-card" data-fs-path="' + esc(targetPath) + '"' + (targetPath ? '' : ' disabled') + '>' +
        '<div class="vol-card-top">' +
          '<span class="vol-label mono">' + esc(v.label || targetPath || 'Volume') + '</span>' +
          '<span class="vol-stat mono">' + esc(statTxt) + '</span>' +
        '</div>' +
        (hintTxt ? '<div class="fs-vol-path mono">' + esc(hintTxt) + '</div>' : '') +
        (tBytes > 0 ? '<div class="vol-bar-track"><div class="vol-bar-fill ' + barCls + '" style="width:' + pct.toFixed(1) + '%"></div></div>' : '') +
        (catsChips ? '<div class="vol-cats">' + catsChips + '</div>' : '') +
      '</button>';
    }).join('');
    html += '</div></div>';
  }

  if (shares.length) {
    html += '<div><div class="fs-section-lbl"><span>Shared Folders (' + shares.length + ')</span></div><div class="fs-group-card">';
    html += shares.map(s => {
      const targetPath = s.path || s.share_path || '';
      const name = s.label || s.name || s.category || targetPath.split('/').filter(Boolean).pop() || targetPath;
      const fBytes = freeOf(s);
      return '<button type="button" class="fs-dir-row" data-fs-path="' + esc(targetPath) + '">' +
        '<svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" style="flex-shrink:0;color:var(--muted)"><path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"/></svg>' +
        '<span style="flex:1;min-width:0;display:flex;flex-direction:column;gap:2px">' +
          '<span style="font-weight:600;word-break:break-word">' + esc(name) + '</span>' +
          (targetPath ? '<span class="mono" style="font-size:11px;color:var(--muted);word-break:break-all">' + esc(targetPath) + '</span>' : '') +
        '</span>' +
        (s.volume ? '<span class="fs-meta-pill mono">' + esc(s.volume) + '</span>' : '') +
        (fBytes > 0 ? '<span class="mono" style="font-size:11px;color:var(--muted);white-space:nowrap">' + esc(fmtBytes(fBytes)) + '</span>' : '') +
        '<span style="color:var(--muted);font-size:15px">›</span>' +
      '</button>';
    }).join('');
    html += '</div></div>';
  }

  if (cats.length) {
    html += '<div><div class="fs-section-lbl"><span>Quick Categories (' + cats.length + ')</span></div><div class="fs-group-card">';
    html += cats.map(c => {
      const fBytes = freeOf(c);
      return '<button type="button" class="fs-dir-row" data-fs-path="' + esc(c.path) + '">' +
        '<span class="cat-pill ' + catClass(c.category) + '" style="flex-shrink:0">' + esc(c.category) + '</span>' +
        '<span class="mono" style="flex:1;min-width:0;font-size:11.5px;color:var(--muted);word-break:break-all">' + esc(c.path) + '</span>' +
        (c.volume ? '<span class="fs-meta-pill mono">' + esc(c.volume) + '</span>' : '') +
        (fBytes > 0 ? '<span class="mono" style="font-size:11px;color:var(--muted);white-space:nowrap">' + esc(fmtBytes(fBytes)) + '</span>' : '') +
        '<span style="color:var(--muted);font-size:15px">›</span>' +
      '</button>';
    }).join('');
    html += '</div></div>';
  }

  body.innerHTML = html;
}

function extFromName(name) {
  const idx = (name || '').lastIndexOf('.');
  if (idx <= 0 || idx === name.length - 1) return 'FILE';
  return name.slice(idx + 1).toUpperCase().slice(0, 6);
}

function renderFsEntries() {
  const body = document.getElementById('fsBrowserBody');
  if (!body) return;
  const q = (fsState.filter || '').trim().toLowerCase();
  const rawDirs = Array.isArray(fsState.dirs) ? fsState.dirs : [];
  const rawFiles = Array.isArray(fsState.files) ? fsState.files : [];
  const dirs = q ? rawDirs.filter(e => (e.name || '').toLowerCase().indexOf(q) !== -1) : rawDirs;
  const files = q ? rawFiles.filter(e => (e.name || '').toLowerCase().indexOf(q) !== -1) : rawFiles;

  if (!dirs.length && !files.length) {
    body.innerHTML = '<div class="empty">' + (q ? 'No items match &quot;' + esc(q) + '&quot;.' : 'This folder is empty.') + '</div>';
    return;
  }

  let html = '';
  if (dirs.length) {
    html += '<div><div class="fs-section-lbl"><span>Subfolders (' + dirs.length + ')</span></div><div class="fs-group-card">';
    html += dirs.map(d => {
      const cnt = typeof d.item_count === 'number' ? d.item_count : 0;
      return '<button type="button" class="fs-dir-row' + (fsState.highlightPath === d.path ? ' highlight' : '') + '" data-fs-path="' + esc(d.path) + '">' +
        '<svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" style="flex-shrink:0;color:var(--muted)"><path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"/></svg>' +
        '<span style="flex:1;min-width:0;font-weight:500;word-break:break-word">' + esc(d.name) + '</span>' +
        (d.writable === false ? '<span class="fs-meta-pill">Read-only</span>' : '') +
        '<span class="mono" style="font-size:11.5px;color:var(--muted);white-space:nowrap">' + cnt + (cnt === 1 ? ' item' : ' items') + '</span>' +
        '<span style="color:var(--muted);font-size:15px">›</span>' +
      '</button>';
    }).join('');
    html += '</div></div>';
  } else if (files.length && !q) {
    html += '<div class="fs-muted-hint">No subfolders here — existing files are listed below.</div>';
  }

  if (files.length) {
    html += '<div><div class="fs-section-lbl"><span>Files in this folder (' + files.length + ')</span></div><div class="fs-file-group">';
    html += files.map(f => {
      const ext = extFromName(f.name);
      const isMuted = ext === 'NFO' || ext === 'TXT' || ext === 'SRT' || ext === 'SUB';
      return '<div class="fs-file-row">' +
        '<span class="ext-badge' + (isMuted ? ' muted' : '') + '">' + esc(ext) + '</span>' +
        '<span style="flex:1;min-width:0;word-break:break-word">' + esc(f.name) + '</span>' +
        '<span class="mono" style="color:var(--muted);font-size:11px;white-space:nowrap">' + esc(fmtBytes(f.size_bytes)) + '</span>' +
      '</div>';
    }).join('');
    html += '</div></div>';
  }
  body.innerHTML = html;
}

async function loadFsDir(path) {
  if (!path) {
    showFsRootView();
    return;
  }
  const body = document.getElementById('fsBrowserBody');
  if (body) {
    body.innerHTML = '<div class="shimmer-row"></div><div class="shimmer-row"></div><div class="shimmer-row"></div>';
  }
  try {
    const res = await fetch(apiUrl('/api/fs/list?path=') + encodeURIComponent(path));
    if (!res.ok) {
      const errTxt = await res.text();
      if (body) {
        body.innerHTML = '<div class="inline-banner warn"><span>Failed to load folder: ' + esc(errTxt || ('HTTP ' + res.status)) + '</span><div style="display:flex;gap:6px"><button type="button" class="filter-pill" data-fs-root="1">NAS Root</button><button type="button" class="filter-pill active" data-fs-path="' + esc(path) + '">Retry</button></div></div>';
      }
      return;
    }
    const data = await res.json();
    const entries = Array.isArray(data.entries) ? data.entries : [];
    const dirs = Array.isArray(data.dirs) ? data.dirs : entries.filter(e => e.is_dir);
    const files = Array.isArray(data.files) ? data.files : entries.filter(e => !e.is_dir);

    fsState.view = 'DIR';
    fsState.currentPath = data.path || path;
    fsState.parent = data.parent || '';
    fsState.canGoUp = !!data.can_go_up;
    fsState.rootCategory = data.root_category || '';
    fsState.rootPath = data.root_path || '';
    fsState.volume = data.volume || '';
    fsState.freeSpaceBytes = freeOf(data);
    fsState.totalBytes = data.total_bytes || 0;
    fsState.dirs = dirs;
    fsState.files = files;
    fsState.entries = entries.length ? entries : dirs.concat(files);

    const filterInput = document.getElementById('fsFilterInput');
    if (filterInput) {
      filterInput.placeholder = 'Filter this folder...';
      filterInput.value = fsState.filter || '';
      filterInput.style.display = (dirs.length + files.length) > 6 ? 'block' : 'none';
    }
    renderFsRootPills();
    renderFsBreadcrumbs();
    renderFsEntries();
    updateFsToolbarState();
    if (body) body.scrollTop = 0;
  } catch (e) {
    if (body) {
      body.innerHTML = '<div class="inline-banner warn"><span>Network error reading NAS folder.</span><div style="display:flex;gap:6px"><button type="button" class="filter-pill" data-fs-root="1">NAS Root</button><button type="button" class="filter-pill active" data-fs-path="' + esc(path) + '">Retry</button></div></div>';
    }
  }
}

function handleFsDelegatedClick(e) {
  const rootBtn = e.target.closest('[data-fs-root]');
  if (rootBtn) {
    e.preventDefault();
    showFsRootView();
    return;
  }
  const pathBtn = e.target.closest('[data-fs-path]');
  if (pathBtn && !pathBtn.disabled) {
    const p = pathBtn.getAttribute('data-fs-path');
    if (p) {
      e.preventDefault();
      fsState.filter = '';
      loadFsDir(p);
    }
  }
}

document.getElementById('fsBrowserBody').addEventListener('click', handleFsDelegatedClick);
document.getElementById('fsBreadcrumbs').addEventListener('click', handleFsDelegatedClick);
document.getElementById('fsRootPills').addEventListener('click', handleFsDelegatedClick);

document.getElementById('telemetryPill').onclick = () => openFsBrowser({ mode: 'BROWSE_ONLY' });
document.getElementById('telemetryPill').onkeydown = e => { if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); openFsBrowser({ mode: 'BROWSE_ONLY' }); } };
document.getElementById('closeFsBtn').onclick = () => document.getElementById('fsBrowserModal').classList.remove('open');
document.getElementById('fsBrowserModal').addEventListener('click', e => {
  if (e.target && e.target.id === 'fsBrowserModal') {
    document.getElementById('fsBrowserModal').classList.remove('open');
  }
});
document.getElementById('fsUpBtn').onclick = () => {
  if (fsState.view === 'ROOT') return;
  fsState.filter = '';
  if (fsState.canGoUp && fsState.parent) {
    loadFsDir(fsState.parent);
  } else {
    showFsRootView();
  }
};
document.getElementById('fsFilterInput').oninput = e => {
  fsState.filter = e.target.value;
  if (fsState.view === 'ROOT') renderFsRootView();
  else renderFsEntries();
};

document.getElementById('fsNewFolderBtn').onclick = () => {
  if (fsState.view !== 'DIR' || !fsState.currentPath) return;
  const bar = document.getElementById('fsMkdirBar');
  const inp = document.getElementById('fsMkdirInput');
  bar.style.display = bar.style.display === 'none' ? 'flex' : 'none';
  if (bar.style.display === 'flex') { inp.value = ''; inp.focus(); }
};
document.getElementById('fsMkdirCancelBtn').onclick = () => { document.getElementById('fsMkdirBar').style.display = 'none'; };
document.getElementById('fsMkdirCreateBtn').onclick = async () => {
  if (fsState.view !== 'DIR' || !fsState.currentPath) return;
  const inp = document.getElementById('fsMkdirInput');
  const name = (inp.value || '').trim();
  if (!name || name === '.' || name === '..' || name.indexOf('/') !== -1 || name.indexOf('\\') !== -1) {
    showToast('Invalid folder name', true);
    return;
  }
  try {
    const res = await fetch(apiUrl('/api/fs/mkdir'), {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ parent_path: fsState.currentPath, name })
    });
    if (!res.ok) {
      const txt = await res.text();
      showToast(txt || 'Failed to create folder', true);
      return;
    }
    const created = await res.json();
    document.getElementById('fsMkdirBar').style.display = 'none';
    fsState.highlightPath = created.path || '';
    showToast('Created: ' + name);
    await loadFsDir(fsState.currentPath);
  } catch (e) {
    showToast('Network error creating folder', true);
  }
};
document.getElementById('fsMkdirInput').onkeydown = e => {
  if (e.key === 'Enter') document.getElementById('fsMkdirCreateBtn').click();
  if (e.key === 'Escape') document.getElementById('fsMkdirBar').style.display = 'none';
};

document.getElementById('fsPrimaryBtn').onclick = () => {
  if (fsState.view !== 'DIR' || !fsState.currentPath) return;
  const picked = {
    path: fsState.currentPath,
    category: fsState.rootCategory || 'General',
    freeSpaceBytes: fsState.freeSpaceBytes
  };
  document.getElementById('fsBrowserModal').classList.remove('open');
  if (fsState.mode === 'BROWSE_ONLY') {
    addDest = {
      category: picked.category,
      destPath: picked.path,
      freeSpaceBytes: picked.freeSpaceBytes
    };
    selectedFile = null;
    fileInput.value = '';
    fileLabel.textContent = 'Drop or browse .torrent files';
    magnetInput.value = '';
    updateAddDestUI();
    addModal.classList.add('open');
  } else if (fsState.onPick) {
    fsState.onPick(picked);
  }
};

/* =========================================================
   DUAL-MODE TREE MULTI-FILE SELECTOR (#filesModal)
   ========================================================= */
let filesModalState = {
  mode: 'EXISTING_TASK',
  kind: '',
  hash: null,
  title: '',
  fileObj: null,
  downloadUrl: '',
  dest: { category: 'General', destPath: '', freeSpaceBytes: 0 },
  files: [],
  initialSelectedSet: new Set(),
  collapsedFolders: new Set(),
  search: '',
  lastClickedIdx: -1,
  focusedFileIdx: -1,
  visibleOrder: [],
  isFetchingMeta: false,
  fetchStartMs: 0,
  pollTimer: null
};

function stopFilesPolling() {
  if (filesModalState.pollTimer) {
    clearInterval(filesModalState.pollTimer);
    filesModalState.pollTimer = null;
  }
}

function isJunkFile(path) {
  const low = (path || '').toLowerCase();
  const base = low.split('/').pop() || low;
  return base.endsWith('.nfo') || base.endsWith('.txt') || base.endsWith('.exe') ||
    base.indexOf('sample') !== -1 || base.indexOf('trailer') !== -1 ||
    base.indexOf('rarbg') !== -1 || low.indexOf('/screens/') !== -1;
}

function isVideoFile(path) {
  const low = (path || '').toLowerCase();
  return /\.(mkv|mp4|avi|mov|m4v|ts|webm)$/.test(low) && !isJunkFile(low);
}

function isSubtitleFile(path) {
  return /\.(srt|sub|ass|idx|vtt)$/.test((path || '').toLowerCase());
}

function computeDisplayPaths(files) {
  if (!files || !files.length) return [];
  const splits = files.map(f => (f.path || '').split('/').filter(Boolean));
  const allMulti = splits.every(s => s.length >= 2);
  let stripFirst = false;
  if (allMulti && splits.length > 0) {
    const first = splits[0][0];
    stripFirst = splits.every(s => s[0] === first);
  }
  return files.map((f, i) => {
    const segs = stripFirst ? splits[i].slice(1) : splits[i];
    return Object.assign({}, f, {
      displaySegs: segs.length ? segs : [f.path],
      displayPath: segs.length ? segs.join('/') : f.path
    });
  });
}

function buildFileTree(dispFiles, searchQ) {
  const root = { name: '', path: '', folders: {}, files: [] };
  const q = (searchQ || '').toLowerCase();
  dispFiles.forEach((f, idx) => {
    if (q && (f.displayPath || '').toLowerCase().indexOf(q) === -1) return;
    let cur = root;
    const segs = f.displaySegs;
    for (let i = 0; i < segs.length - 1; i++) {
      const seg = segs[i];
      if (!cur.folders[seg]) {
        cur.folders[seg] = {
          name: seg,
          path: cur.path ? (cur.path + '/' + seg) : seg,
          folders: {},
          files: []
        };
      }
      cur = cur.folders[seg];
    }
    cur.files.push({ file: f, idx: idx, fileName: segs[segs.length - 1] });
  });
  return root;
}

function collectFolderStats(node) {
  let total = 0, sel = 0, selBytes = 0, totalBytes = 0;
  node.files.forEach(item => {
    total++;
    totalBytes += item.file.size || 0;
    if (item.file.selected) {
      sel++;
      selBytes += item.file.size || 0;
    }
  });
  Object.keys(node.folders).forEach(k => {
    const sub = collectFolderStats(node.folders[k]);
    total += sub.total;
    sel += sub.sel;
    selBytes += sub.selBytes;
    totalBytes += sub.totalBytes;
  });
  return { total, sel, selBytes, totalBytes };
}

function collectFolderIndices(node, out) {
  node.files.forEach(item => out.push(item.idx));
  Object.keys(node.folders).forEach(k => collectFolderIndices(node.folders[k], out));
}

function updateFilesDestChip() {
  const txt = document.getElementById('filesDestText');
  const caret = document.getElementById('filesDestCaret');
  const chip = document.getElementById('filesDestChip');
  const resolved = filesModalState.dest.destPath || fsCategoriesMap[filesModalState.dest.category] || filesModalState.dest.category || 'General';
  if (txt) txt.textContent = resolved;
  if (caret) caret.style.display = filesModalState.mode === 'PRE_DOWNLOAD' ? 'inline' : 'none';
  if (chip) chip.style.cursor = filesModalState.mode === 'PRE_DOWNLOAD' ? 'pointer' : 'default';
}

function updateFilesFooter() {
  const files = filesModalState.files;
  const selCount = files.filter(f => f.selected).length;
  const selBytes = files.filter(f => f.selected).reduce((acc, f) => acc + (f.size || 0), 0);
  const sumEl = document.getElementById('filesSummary');
  if (sumEl) sumEl.textContent = 'Selected: ' + fmtBytes(selBytes) + ' (' + selCount + '/' + files.length + ')';

  const freeBytes = freeForDest(filesModalState.dest);
  const freeEl = document.getElementById('filesFreeSpace');
  if (freeEl) {
    freeEl.className = 'mono';
    if (freeBytes > 0) {
      const rem = freeBytes - selBytes;
      if (selBytes > freeBytes) {
        freeEl.className = 'mono space-red';
        freeEl.textContent = fmtBytes(freeBytes) + ' free • Not enough NAS space';
      } else if (rem < 10 * 1024 * 1024 * 1024) {
        freeEl.className = 'mono space-amber';
        freeEl.textContent = fmtBytes(freeBytes) + ' free (<10 GB left after)';
      } else {
        freeEl.textContent = fmtBytes(freeBytes) + ' free';
      }
    } else {
      freeEl.textContent = '';
    }
  }

  const cta = document.getElementById('saveFilesBtn');
  if (cta) {
    if (filesModalState.isFetchingMeta) {
      cta.style.display = 'none';
    } else {
      cta.style.display = 'inline-block';
      if (filesModalState.mode === 'PRE_DOWNLOAD') {
        cta.textContent = 'Start Download (' + selCount + ' files)';
        cta.disabled = selCount === 0;
      } else {
        cta.textContent = 'Apply Selection';
        const dirty = files.some(f => f.selected !== filesModalState.initialSelectedSet.has(f.index));
        cta.disabled = !dirty || selCount === 0;
      }
    }
  }
}

function renderFilesTree() {
  const box = document.getElementById('fileListContainer');
  if (!box) return;
  if (filesModalState.isFetchingMeta) {
    box.innerHTML = '';
    updateFilesFooter();
    return;
  }

  const disp = computeDisplayPaths(filesModalState.files);
  const tree = buildFileTree(disp, filesModalState.search);
  filesModalState.visibleOrder = [];
  const folderRefs = [];

  function renderNode(node, depth) {
    let html = '';
    const fKeys = Object.keys(node.folders).sort((a, b) => a.toLowerCase().localeCompare(b.toLowerCase()));
    fKeys.forEach(k => {
      const fNode = node.folders[k];
      const st = collectFolderStats(fNode);
      const collapsed = filesModalState.collapsedFolders.has(fNode.path);
      const fid = 'tf_' + folderRefs.length;
      const indices = [];
      collectFolderIndices(fNode, indices);
      folderRefs.push({ id: fid, indices: indices, checked: st.sel === st.total && st.total > 0, indet: st.sel > 0 && st.sel < st.total });

      html += '<div class="tree-folder-row" style="margin-left:' + (depth * 14) + 'px">' +
        '<button type="button" class="tree-caret" data-folder-path="' + esc(fNode.path) + '" onclick="window.toggleTreeFolder(this.dataset.folderPath)">' + (collapsed ? '▸' : '▾') + '</button>' +
        '<input type="checkbox" id="' + fid + '" onclick="window.onFolderCheckClick(event, \'' + fid + '\')" />' +
        '<span style="cursor:pointer;flex:1;overflow:hidden;text-overflow:ellipsis;white-space:nowrap" data-folder-path="' + esc(fNode.path) + '" onclick="window.toggleTreeFolder(this.dataset.folderPath)">' + esc(fNode.name) + '</span>' +
        '<span class="mono" style="font-size:11px;color:var(--muted)">' + st.sel + '/' + st.total + ' • ' + fmtBytes(st.selBytes) + '</span>' +
      '</div>';
      if (!collapsed) html += renderNode(fNode, depth + 1);
    });

    const sortedFiles = node.files.slice().sort((a, b) => a.fileName.toLowerCase().localeCompare(b.fileName.toLowerCase()));
    sortedFiles.forEach(item => {
      const f = item.file;
      const idx = item.idx;
      filesModalState.visibleOrder.push(idx);
      const junk = isJunkFile(f.displayPath);
      const ext = extFromName(item.fileName);
      const focused = filesModalState.focusedFileIdx === idx;
      const progHtml = filesModalState.mode === 'EXISTING_TASK'
        ? '<div class="tree-prog-cell mono"><span>' + Math.round(f.progress || 0) + '%</span><div class="tree-mini-bar"><div class="tree-mini-fill" style="width:' + Math.min(100, Math.max(0, f.progress || 0)) + '%"></div></div></div>'
        : '<div></div>';

      html += '<div class="tree-file-row' + (junk ? ' junk' : '') + (focused ? ' focused' : '') + '" style="margin-left:' + (depth * 14) + 'px" onclick="window.onFileRowClick(event, ' + idx + ')">' +
        '<div class="tree-file-main">' +
          '<input type="checkbox" ' + (f.selected ? 'checked' : '') + ' onclick="window.onFileCheckClick(event, ' + idx + ')" />' +
          '<span class="tree-file-name" title="' + esc(f.displayPath) + '">' + esc(item.fileName) + '</span>' +
          '<span class="ext-badge' + (junk ? ' muted' : '') + '">' + esc(ext) + '</span>' +
        '</div>' +
        progHtml +
        '<span class="mono" style="font-size:11.5px;color:var(--muted)">' + fmtBytes(f.size) + '</span>' +
      '</div>';
    });
    return html;
  }

  const rendered = renderNode(tree, 0);
  box.innerHTML = rendered || '<div class="empty">No files match filter.</div>';

  window._treeFolderRefs = {};
  folderRefs.forEach(ref => {
    window._treeFolderRefs[ref.id] = ref.indices;
    const cb = document.getElementById(ref.id);
    if (cb) {
      cb.checked = ref.checked;
      cb.indeterminate = ref.indet;
    }
  });
  updateFilesFooter();
}

window.toggleTreeFolder = function(folderPath) {
  if (filesModalState.collapsedFolders.has(folderPath)) {
    filesModalState.collapsedFolders.delete(folderPath);
  } else {
    filesModalState.collapsedFolders.add(folderPath);
  }
  renderFilesTree();
};

window.onFolderCheckClick = function(ev, fid) {
  ev.stopPropagation();
  const indices = (window._treeFolderRefs && window._treeFolderRefs[fid]) || [];
  const checked = ev.target.checked;
  indices.forEach(idx => {
    if (filesModalState.files[idx]) filesModalState.files[idx].selected = checked;
  });
  renderFilesTree();
};

function applyFileRangeOrSingle(idx, newVal, shiftKey) {
  if (shiftKey && filesModalState.lastClickedIdx >= 0) {
    const posA = filesModalState.visibleOrder.indexOf(filesModalState.lastClickedIdx);
    const posB = filesModalState.visibleOrder.indexOf(idx);
    if (posA !== -1 && posB !== -1) {
      const lo = Math.min(posA, posB);
      const hi = Math.max(posA, posB);
      for (let p = lo; p <= hi; p++) {
        const targetIdx = filesModalState.visibleOrder[p];
        if (filesModalState.files[targetIdx]) filesModalState.files[targetIdx].selected = newVal;
      }
      filesModalState.lastClickedIdx = idx;
      filesModalState.focusedFileIdx = idx;
      renderFilesTree();
      return;
    }
  }
  if (filesModalState.files[idx]) filesModalState.files[idx].selected = newVal;
  filesModalState.lastClickedIdx = idx;
  filesModalState.focusedFileIdx = idx;
  renderFilesTree();
}

window.onFileCheckClick = function(ev, idx) {
  ev.stopPropagation();
  applyFileRangeOrSingle(idx, ev.target.checked, ev.shiftKey);
};

window.onFileRowClick = function(ev, idx) {
  if (ev.target && ev.target.tagName === 'INPUT') return;
  const cur = filesModalState.files[idx] ? filesModalState.files[idx].selected : false;
  applyFileRangeOrSingle(idx, !cur, ev.shiftKey);
};

function showFilesTreeUI() {
  filesModalState.isFetchingMeta = false;
  document.getElementById('filesFetchPane').style.display = 'none';
  document.getElementById('filesConfirmCancel').style.display = 'none';
  document.getElementById('filesToolbar').style.display = 'flex';
  const sInp = document.getElementById('filesSearchInput');
  if (sInp) {
    sInp.value = '';
    filesModalState.search = '';
    sInp.style.display = filesModalState.files.length > 12 ? 'block' : 'none';
  }
  updateFilesDestChip();
  renderFilesTree();
}

function openPreDownloadFilesModal(opts) {
  stopFilesPolling();
  filesModalState.mode = 'PRE_DOWNLOAD';
  filesModalState.kind = opts.kind;
  filesModalState.hash = opts.hash || null;
  filesModalState.title = opts.title || 'Select Files';
  filesModalState.fileObj = opts.fileObj || null;
  filesModalState.downloadUrl = opts.downloadUrl || '';
  filesModalState.dest = Object.assign({ category: 'General', destPath: '', freeSpaceBytes: 0 }, opts.dest || {});
  filesModalState.files = opts.files || [];
  filesModalState.initialSelectedSet = new Set();
  filesModalState.collapsedFolders = new Set();
  filesModalState.lastClickedIdx = -1;
  filesModalState.focusedFileIdx = -1;

  document.getElementById('filesModalTitle').textContent = filesModalState.title;
  document.getElementById('filesStatusMeta').textContent = '';
  document.getElementById('filesModal').classList.add('open');

  if (opts.fetchingMeta) {
    filesModalState.isFetchingMeta = true;
    filesModalState.fetchStartMs = Date.now();
    document.getElementById('filesToolbar').style.display = 'none';
    document.getElementById('filesConfirmCancel').style.display = 'none';
    document.getElementById('filesEscapeHatch').style.display = 'none';
    document.getElementById('filesFetchPane').style.display = 'flex';
    document.getElementById('filesFetchStatus').textContent = 'Contacting trackers & peers…';
    document.getElementById('fileListContainer').innerHTML = '';
    updateFilesDestChip();
    updateFilesFooter();
    startStagedMagnetPolling();
  } else {
    showFilesTreeUI();
  }
}

function startStagedMagnetPolling() {
  stopFilesPolling();
  const hash = filesModalState.hash;
  if (!hash) return;

  const tick = async () => {
    const elapsed = Date.now() - filesModalState.fetchStartMs;
    if (elapsed >= 15000) {
      document.getElementById('filesEscapeHatch').style.display = 'flex';
    }
    try {
      const res = await fetch(apiUrl('/api/torrents/') + encodeURIComponent(hash) + '/files');
      if (!res.ok) return;
      const data = await res.json();
      const peers = data.peers != null ? data.peers : 0;
      if (data.name && data.name !== hash) {
        document.getElementById('filesModalTitle').textContent = data.name;
      }
      if (elapsed >= 3000 && !data.metadata_ready) {
        document.getElementById('filesFetchStatus').textContent = 'Fetching metadata • ' + peers + ' peers • ' + fmtMMSS(elapsed);
      }
      if (data.metadata_ready) {
        stopFilesPolling();
        const files = (data.files || []).map(f => ({
          index: f.index, path: f.path, size: f.size, progress: f.progress || 0, selected: true
        }));
        if (files.length <= 1) {
          await commitStagedMagnet([], true, false, data.name || filesModalState.title);
          return;
        }
        filesModalState.files = files;
        showFilesTreeUI();
      }
    } catch (e) {}
  };

  filesModalState.pollTimer = setInterval(tick, 1500);
}

async function commitStagedMagnet(excluded, start, allowBg, displayName) {
  const hash = filesModalState.hash;
  if (!hash) return;
  try {
    const res = await fetch(apiUrl('/api/torrents/') + encodeURIComponent(hash) + '/commit', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        category: filesModalState.dest.category || 'General',
        dest_path: filesModalState.dest.destPath || '',
        excluded: excluded || [],
        start: start !== false,
        allow_background_if_pending: !!allowBg
      })
    });
    if (!res.ok) {
      const txt = await res.text();
      showToast(txt || 'Commit failed', true);
      return;
    }
    stopFilesPolling();
    document.getElementById('filesModal').classList.remove('open');
    showToast('Started: ' + (displayName || filesModalState.title));
    refresh();
  } catch (e) {
    showToast('Network error starting torrent', true);
  }
}

async function cancelAndRemoveStaged() {
  stopFilesPolling();
  const hash = filesModalState.hash;
  if (hash && filesModalState.kind === 'magnet_staged') {
    try {
      await fetch(apiUrl('/api/torrents/') + encodeURIComponent(hash) + '/stage', { method: 'DELETE' });
    } catch (e) {}
  }
  document.getElementById('filesModal').classList.remove('open');
  showToast('Cancelled staged torrent');
}

window.openFiles = async function(hash, name) {
  stopFilesPolling();
  filesModalState.mode = 'EXISTING_TASK';
  filesModalState.kind = 'existing';
  filesModalState.hash = hash;
  filesModalState.title = name || 'Select Files';
  filesModalState.isFetchingMeta = false;
  filesModalState.collapsedFolders = new Set();
  filesModalState.lastClickedIdx = -1;
  filesModalState.focusedFileIdx = -1;

  const taskObj = allTorrents.find(t => t.info_hash === hash);
  filesModalState.dest = {
    category: (taskObj && taskObj.category) || 'General',
    destPath: (taskObj && taskObj.dest_path) || '',
    freeSpaceBytes: 0
  };

  document.getElementById('filesModalTitle').textContent = filesModalState.title;
  document.getElementById('filesStatusMeta').textContent = '';
  document.getElementById('filesFetchPane').style.display = 'none';
  document.getElementById('filesConfirmCancel').style.display = 'none';
  document.getElementById('filesToolbar').style.display = 'flex';
  document.getElementById('fileListContainer').innerHTML = '<div class="shimmer-row"></div><div class="shimmer-row"></div>';
  updateFilesDestChip();
  document.getElementById('filesModal').classList.add('open');

  try {
    const res = await fetch(apiUrl('/api/torrents/') + encodeURIComponent(hash) + '/files');
    if (!res.ok) {
      document.getElementById('fileListContainer').innerHTML = '<div class="empty">Metadata not ready yet.</div>';
      return;
    }
    const data = await res.json();
    if (!data.metadata_ready) {
      document.getElementById('fileListContainer').innerHTML = '<div class="empty">Metadata still downloading (' + (data.peers || 0) + ' peers)...</div>';
      return;
    }
    filesModalState.files = (data.files || []).map(f => Object.assign({}, f));
    filesModalState.initialSelectedSet = new Set(filesModalState.files.filter(f => f.selected).map(f => f.index));
    showFilesTreeUI();
  } catch (e) {
    document.getElementById('fileListContainer').innerHTML = '<div class="empty">Error loading files.</div>';
  }
};

function requestCloseFilesModal() {
  if (filesModalState.mode === 'PRE_DOWNLOAD' && filesModalState.kind === 'magnet_staged') {
    if (filesModalState.isFetchingMeta) {
      document.getElementById('filesConfirmCancel').style.display = 'flex';
      return;
    }
    cancelAndRemoveStaged();
    return;
  }
  stopFilesPolling();
  document.getElementById('filesModal').classList.remove('open');
}

document.getElementById('closeFilesBtn').onclick = requestCloseFilesModal;
document.getElementById('filesCancelBtn').onclick = requestCloseFilesModal;
document.getElementById('filesCancelDiscardBtn').onclick = cancelAndRemoveStaged;
document.getElementById('filesEscapeCancelBtn').onclick = cancelAndRemoveStaged;
document.getElementById('filesCancelBgBtn').onclick = () => commitStagedMagnet([], true, true, filesModalState.title);
document.getElementById('filesBgCommitBtn').onclick = () => commitStagedMagnet([], true, true, filesModalState.title);

document.getElementById('filesDestChip').onclick = () => {
  if (filesModalState.mode !== 'PRE_DOWNLOAD') return;
  openFsBrowser({
    mode: 'PICK_DESTINATION',
    initialPath: filesModalState.dest.destPath,
    initialCategory: filesModalState.dest.category,
    onPick: picked => {
      filesModalState.dest = { category: picked.category, destPath: picked.path, freeSpaceBytes: picked.freeSpaceBytes };
      updateFilesDestChip();
      updateFilesFooter();
    }
  });
};

document.getElementById('filesSearchInput').oninput = e => {
  filesModalState.search = e.target.value;
  renderFilesTree();
};

document.getElementById('filesSelectAllBtn').onclick = () => {
  filesModalState.files.forEach(f => { f.selected = true; });
  renderFilesTree();
};
document.getElementById('filesSelectNoneBtn').onclick = () => {
  filesModalState.files.forEach(f => { f.selected = false; });
  renderFilesTree();
};
document.getElementById('filesVideoOnlyBtn').onclick = () => {
  filesModalState.files.forEach(f => { f.selected = isVideoFile(f.path); });
  renderFilesTree();
};
document.getElementById('filesSubtitlesBtn').onclick = () => {
  const subs = filesModalState.files.filter(f => isSubtitleFile(f.path));
  const anyUnchecked = subs.some(f => !f.selected);
  subs.forEach(f => { f.selected = anyUnchecked; });
  renderFilesTree();
};

document.getElementById('saveFilesBtn').onclick = async () => {
  const excluded = filesModalState.files.filter(f => !f.selected).map(f => f.index);
  const btn = document.getElementById('saveFilesBtn');
  if (btn) btn.disabled = true;

  try {
    if (filesModalState.mode === 'EXISTING_TASK') {
      const res = await fetch(apiUrl('/api/torrents/') + encodeURIComponent(filesModalState.hash) + '/files', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ excluded })
      });
      if (res.ok) {
        document.getElementById('filesModal').classList.remove('open');
        showToast('Updated file selection');
        refresh();
      }
      return;
    }

    if (filesModalState.kind === 'torrent_file') {
      const fd = new FormData();
      fd.append('category', filesModalState.dest.category || 'General');
      if (filesModalState.dest.destPath) fd.append('dest_path', filesModalState.dest.destPath);
      fd.append('excluded', JSON.stringify(excluded));
      fd.append('torrent', filesModalState.fileObj, filesModalState.fileObj.name);
      const res = await fetch(apiUrl('/api/torrents/add'), { method: 'POST', body: fd });
      if (res.ok) {
        document.getElementById('filesModal').classList.remove('open');
        showToast('Started: ' + filesModalState.title);
        refresh();
      } else {
        showToast('Failed to add torrent', true);
      }
    } else if (filesModalState.kind === 'magnet_staged') {
      await commitStagedMagnet(excluded, true, false, filesModalState.title);
    }
  } finally {
    updateFilesFooter();
  }
};

/* Keyboard shortcuts for #filesModal & #fsBrowserModal */
document.addEventListener('keydown', e => {
  const fsOpen = document.getElementById('fsBrowserModal').classList.contains('open');
  const filesOpen = document.getElementById('filesModal').classList.contains('open');
  const tag = (document.activeElement && document.activeElement.tagName) || '';
  const typing = tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT';

  if (e.key === 'Escape') {
    if (document.getElementById('cmdPalette').classList.contains('open')) return;
    if (document.getElementById('settingsModal').classList.contains('open')) return;
    if (fsOpen) {
      e.preventDefault();
      e.stopImmediatePropagation();
      document.getElementById('fsBrowserModal').classList.remove('open');
      return;
    }
    if (document.getElementById('filelistLoadModal').classList.contains('open')) {
      e.preventDefault();
      e.stopImmediatePropagation();
      closeFileListLoadModal();
      return;
    }
    if (document.getElementById('filelistDetailsModal') && document.getElementById('filelistDetailsModal').classList.contains('open')) {
      e.preventDefault();
      e.stopImmediatePropagation();
      closeFileListDetailsModal();
      return;
    }
    if (filesOpen) {
      e.preventDefault();
      e.stopImmediatePropagation();
      requestCloseFilesModal();
      return;
    }
  }
  if (!filesOpen || fsOpen || typing) return;

  if (e.key === '/') {
    const sInp = document.getElementById('filesSearchInput');
    if (sInp && sInp.style.display !== 'none') {
      e.preventDefault();
      sInp.focus();
    }
  } else if (e.key === ' ' && filesModalState.focusedFileIdx >= 0 && !filesModalState.isFetchingMeta) {
    e.preventDefault();
    const cur = filesModalState.files[filesModalState.focusedFileIdx];
    if (cur) applyFileRangeOrSingle(filesModalState.focusedFileIdx, !cur.selected, e.shiftKey);
  } else if (e.key === 'Enter' && (e.ctrlKey || e.metaKey)) {
    const cta = document.getElementById('saveFilesBtn');
    if (cta && !cta.disabled && cta.style.display !== 'none') {
      e.preventDefault();
      cta.click();
    }
  }
});

/* =========================================================
   TPB SEARCH & MAGNET STAGING
   ========================================================= */
let activeTpbCat = '';
let cachedTpbResults = [];

window.setTpbCat = function(cat, btn) {
  activeTpbCat = cat || '';
  document.querySelectorAll('#tpbCatFilters .filter-pill').forEach(b => b.classList.remove('active'));
  if (btn) btn.classList.add('active');
  const q = (document.getElementById('tpbSearchInput')?.value || '').trim();
  if (q) window.searchTpb();
};

window.searchTpb = async function() {
  const input = document.getElementById('tpbSearchInput');
  const box = document.getElementById('tpbResultsList');
  const btn = document.getElementById('tpbSearchBtn');
  const q = (input ? input.value : '').trim();
  if (!q) { if (input) input.focus(); return; }
  if (btn) { btn.disabled = true; btn.textContent = 'Searching...'; }
  if (box) box.innerHTML = '<div class="empty">Searching ThePirateBay for "' + esc(q) + '"...</div>';
  try {
    const res = await fetch(apiUrl('/api/tpb/search?q=') + encodeURIComponent(q) + '&cat=' + encodeURIComponent(activeTpbCat));
    if (!res.ok) {
      const errTxt = await res.text();
      if (box) box.innerHTML = '<div class="empty">Search failed (' + res.status + '): ' + esc(errTxt) + '</div>';
      return;
    }
    const data = await res.json();
    cachedTpbResults = data.results || [];
    if (!cachedTpbResults.length) {
      if (box) box.innerHTML = '<div class="empty">No results found on ThePirateBay for "' + esc(q) + '".</div>';
      return;
    }
    box.innerHTML = cachedTpbResults.map((item, idx) => {
      const dt = item.added ? new Date(item.added * 1000).toLocaleDateString() : '';
      return '<div class="card">' +
        '<div class="card-main">' +
          '<div class="card-title">' + esc(item.name) + '</div>' +
          '<div class="card-meta mono">' +
            '<span class="cat-pill">' + esc(item.category) + '</span>' +
            '<span>' + fmtBytes(item.size) + '</span>' +
            '<span style="color:var(--mint-ink);font-weight:600">SE: ' + item.seeders + '</span>' +
            '<span>LE: ' + item.leechers + '</span>' +
            (item.uploader ? '<span>by ' + esc(item.uploader) + '</span>' : '') +
            (dt ? '<span>' + esc(dt) + '</span>' : '') +
          '</div>' +
        '</div>' +
        '<div class="card-actions">' +
          '<button type="button" class="filter-pill active" onclick="window.queueTpbResult(' + idx + ', this)">Download</button>' +
        '</div>' +
      '</div>';
    }).join('');
  } catch (e) {
    if (box) box.innerHTML = '<div class="empty">Network error searching ThePirateBay.</div>';
  } finally {
    if (btn) { btn.disabled = false; btn.textContent = 'Search'; }
  }
};

async function startMagnetStagingFlow(magnet, destObj, fallbackTitle) {
  try {
    const res = await fetch(apiUrl('/api/torrents/stage'), {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        magnet: magnet,
        category: (destObj && destObj.category) || 'General',
        dest_path: (destObj && destObj.destPath) || ''
      })
    });
    if (res.status === 409) {
      showToast('Torrent already exists', true);
      return false;
    }
    if (!res.ok) {
      const txt = await res.text();
      showToast(txt || 'Failed to stage magnet', true);
      return false;
    }
    const staged = await res.json();
    if (staged.metadata_ready) {
      const files = (staged.files || []).map(f => ({
        index: f.index, path: f.path, size: f.size, progress: 0, selected: true
      }));
      if (files.length <= 1) {
        filesModalState.hash = staged.info_hash;
        filesModalState.dest = destObj;
        filesModalState.title = staged.name || fallbackTitle || 'Torrent';
        await commitStagedMagnet([], true, false, filesModalState.title);
        return true;
      }
      openPreDownloadFilesModal({
        kind: 'magnet_staged',
        hash: staged.info_hash,
        title: staged.name || fallbackTitle || 'Magnet Torrent',
        dest: destObj,
        files: files,
        fetchingMeta: false
      });
      return true;
    }
    openPreDownloadFilesModal({
      kind: 'magnet_staged',
      hash: staged.info_hash,
      title: staged.name || fallbackTitle || 'Magnet Torrent',
      dest: destObj,
      files: [],
      fetchingMeta: true
    });
    return true;
  } catch (e) {
    showToast('Network error staging magnet', true);
    return false;
  }
}

window.queueTpbResult = async function(idx, btn) {
  const item = cachedTpbResults[idx];
  if (!item || !item.magnet) return;
  const targetDest = {
    category: tpbDest.category || 'Filme',
    destPath: tpbDest.destPath || fsCategoriesMap[tpbDest.category || 'Filme'] || '',
    freeSpaceBytes: freeForDest(tpbDest)
  };
  if (btn) { btn.disabled = true; btn.textContent = 'Staging...'; }
  await startMagnetStagingFlow(item.magnet, targetDest, item.name);
  if (btn) { btn.disabled = false; btn.textContent = 'Download'; }
};

document.getElementById('tpbDestBtn').onclick = () => {
  openFsBrowser({
    mode: 'PICK_DESTINATION',
    initialPath: tpbDest.destPath,
    initialCategory: tpbDest.category || 'Filme',
    onPick: picked => {
      tpbDest = { category: picked.category, destPath: picked.path, freeSpaceBytes: picked.freeSpaceBytes };
      updateTabDestButtons();
    }
  });
};

document.querySelectorAll('.oneui-tab').forEach(btn => {
  btn.onclick = () => {
    document.querySelectorAll('.oneui-tab').forEach(b => b.classList.remove('active'));
    btn.classList.add('active');
    const idx = parseInt(btn.dataset.idx || '0', 10);
    const thumb = document.getElementById('dockThumb');
    if (thumb) thumb.style.transform = 'translateX(' + (idx * 100) + '%)';
    const tab = btn.dataset.tab;
    document.getElementById('tasksView').style.display = tab === 'tasks' ? 'block' : 'none';
    document.getElementById('tpbView').style.display = tab === 'tpb' ? 'block' : 'none';
    if (tab === 'tpb') {
      if (!flSettingsLoaded) {
        loadFileListSettings(true);
      } else {
        updateBrowseSourceUI();
        if (activeBrowseSource === 'filelist' && fileListSettings.configured && !flResults.length) {
          window.fetchFileList(true);
        }
      }
      const inp = document.getElementById(activeBrowseSource === 'filelist' ? 'flSearchInput' : 'tpbSearchInput');
      if (inp && window.matchMedia && window.matchMedia('(pointer: fine)').matches) {
        try { inp.focus({ preventScroll: true }); } catch (ignore) { inp.focus(); }
      }
    }
  };
});

/* =========================================================
   FILELIST BROWSE, SETTINGS & ONE-TAP LOAD
   ========================================================= */
let fileListSettings = { username: '', has_passkey: false, configured: false };
let flSettingsLoaded = false;
let activeBrowseSource = 'tpb';
let flActiveCat = '';
let flActiveCatLabel = '';
let flSortMode = '';
let flFreeleechOnly = false;
let flSaveCatOverride = '';
let flSeqEnabled = false;
let flResults = [];
let flDetailsState = { idx: -1, item: null, reqSeq: 0 };
let flLoadedIds = new Set();
let flDebounceTimer = null;
let flSearchSeq = 0;

function updateBrowseSourceUI() {
  const thumb = document.getElementById('browseSourceThumb');
  const flPanel = document.getElementById('fileListPanel');
  const tpbPanel = document.getElementById('tpbPanel');
  document.querySelectorAll('.browse-source-btn').forEach(b => {
    b.classList.toggle('active', b.dataset.src === activeBrowseSource);
  });
  if (thumb) {
    thumb.style.transform = activeBrowseSource === 'filelist' ? 'translateX(0%)' : 'translateX(100%)';
  }
  if (flPanel) flPanel.style.display = activeBrowseSource === 'filelist' ? 'block' : 'none';
  if (tpbPanel) tpbPanel.style.display = activeBrowseSource === 'tpb' ? 'block' : 'none';
}

function updateFileListSettingsUI() {
  const pill = document.getElementById('flStatusPill');
  const uInp = document.getElementById('flUsernameInput');
  const pInp = document.getElementById('flPasskeyInput');
  if (pill) {
    pill.textContent = fileListSettings.configured ? 'Connected' : 'Not configured';
    pill.className = 'fl-status-pill ' + (fileListSettings.configured ? 'ok' : 'off');
  }
  if (uInp && document.activeElement !== uInp) {
    uInp.value = fileListSettings.username || '';
  }
  if (pInp) {
    pInp.placeholder = fileListSettings.has_passkey ? 'Leave blank to keep saved passkey' : 'Enter FileList passkey';
  }
}

async function loadFileListSettings(autoSwitchSource) {
  try {
    const res = await fetch(apiUrl('/api/settings/filelist'));
    if (res.ok) {
      const data = await res.json();
      fileListSettings = {
        username: data.username || '',
        has_passkey: !!data.has_passkey,
        configured: !!data.configured
      };
      flSettingsLoaded = true;
      updateFileListSettingsUI();
      if (autoSwitchSource) {
        activeBrowseSource = fileListSettings.configured ? 'filelist' : 'tpb';
      }
      updateBrowseSourceUI();
      if (activeBrowseSource === 'filelist' && document.getElementById('tpbView').style.display !== 'none') {
        if (fileListSettings.configured) {
          window.fetchFileList(true);
        } else {
          renderFileListEmptyUnconfigured();
        }
      }
    }
  } catch (e) {
    flSettingsLoaded = true;
    updateBrowseSourceUI();
  }
}

function renderFileListEmptyUnconfigured() {
  const box = document.getElementById('flResultsList');
  if (!box) return;
  box.innerHTML = '<div class="empty">' +
    '<div style="font-size:15px;font-weight:700;color:var(--ink);margin-bottom:6px">FileList Not Configured</div>' +
    '<div style="margin-bottom:14px">Add your FileList username and passkey in Settings to browse releases and load torrents in one tap.</div>' +
    '<button type="button" class="primary-btn" style="width:auto;padding:9px 20px" onclick="document.getElementById(\'openSettingsBtn\').click()">Open Settings</button>' +
  '</div>';
}

window.setBrowseSource = function(srcName) {
  activeBrowseSource = srcName === 'filelist' ? 'filelist' : 'tpb';
  updateBrowseSourceUI();
  if (activeBrowseSource === 'filelist') {
    if (!flSettingsLoaded) {
      loadFileListSettings(false);
    } else if (!fileListSettings.configured) {
      renderFileListEmptyUnconfigured();
    } else if (!flResults.length) {
      window.fetchFileList(true);
    }
  }
};

window.onFileListQueryInput = function() {
  if (flDebounceTimer) clearTimeout(flDebounceTimer);
  flDebounceTimer = setTimeout(() => {
    window.fetchFileList(true);
  }, 700);
};

window.toggleFlFreeleech = function() {
  flFreeleechOnly = !flFreeleechOnly;
  const chip = document.getElementById('flFreeleechChip');
  if (chip) chip.classList.toggle('active', flFreeleechOnly);
  window.fetchFileList(true);
};

window.setFlCat = function(cat, btn) {
  flActiveCat = cat || '';
  flActiveCatLabel = (cat && btn) ? btn.textContent.trim() : '';
  document.querySelectorAll('#flCatFilters [data-flcat]').forEach(b => b.classList.remove('active'));
  if (btn) btn.classList.add('active');
  updateFlActiveCatChip();
  window.fetchFileList(true);
};

window.toggleFlCategoryFilter = function(catName, ev) {
  if (ev && ev.stopPropagation) ev.stopPropagation();
  const clean = String(catName || '').trim();
  if (!clean) return;
  if (flActiveCat && flActiveCat.toLowerCase() === clean.toLowerCase()) {
    window.clearFlCategoryFilter();
    return;
  }
  flActiveCat = clean;
  flActiveCatLabel = clean;
  document.querySelectorAll('#flCatFilters [data-flcat]').forEach(b => b.classList.remove('active'));
  updateFlActiveCatChip(true);
  window.fetchFileList(true);
};

window.clearFlCategoryFilter = function() {
  flActiveCat = '';
  flActiveCatLabel = '';
  document.querySelectorAll('#flCatFilters [data-flcat]').forEach(b => {
    b.classList.toggle('active', (b.getAttribute('data-flcat') || '') === '');
  });
  updateFlActiveCatChip();
  window.fetchFileList(true);
};

window.onFlSortChange = function(val) {
  flSortMode = val || '';
  renderFileListResults();
};

function updateFlActiveCatChip(pulse) {
  const bar = document.getElementById('flActiveCatBar');
  if (!bar) return;
  if (!flActiveCat) {
    bar.classList.remove('visible');
    bar.innerHTML = '';
    return;
  }
  const label = flActiveCatLabel || flActiveCat;
  const m = resolveFlCategoryMeta(label);
  bar.classList.add('visible');
  bar.innerHTML = '<button type="button" class="fl-active-cat-chip' + (pulse ? ' pulse' : '') + '" onclick="window.clearFlCategoryFilter()" title="Clear category filter">' +
    '<img src="' + apiUrl('/assets/cat/' + m.key + '.png?v=245') + '" alt="">' +
    '<span>' + esc(label) + '</span>' +
    '<span class="fl-chip-x">✕</span>' +
  '</button>';
  if (pulse) {
    try { bar.scrollIntoView({ behavior: 'smooth', block: 'nearest' }); } catch (ignore) {}
  }
}

window.setFlSaveCat = function(cat, btn) {
  flSaveCatOverride = cat || '';
  document.querySelectorAll('[data-flsave]').forEach(b => b.classList.remove('active'));
  if (btn) btn.classList.add('active');
};

window.toggleFlSeq = function() {
  flSeqEnabled = !flSeqEnabled;
  const btn = document.getElementById('flSeqToggle');
  if (btn) btn.classList.toggle('active', flSeqEnabled);
};

function suggestCategoryForFileList(rawCat) {
  if (flSaveCatOverride) return flSaveCatOverride;
  const c = String(rawCat || '').toLowerCase();
  if (c.includes('filme') || c.includes('movie')) return 'Filme';
  if (c.includes('seriale') || c.includes('tv')) return 'Seriale';
  if (c.includes('desene') || c.includes('animat')) return 'Desene Animate';
  return 'General';
}

window.fetchFileList = async function(force) {
  const box = document.getElementById('flResultsList');
  if (!box) return;
  if (!fileListSettings.configured) {
    renderFileListEmptyUnconfigured();
    return;
  }
  if (flDebounceTimer) {
    clearTimeout(flDebounceTimer);
    flDebounceTimer = null;
  }
  const seq = ++flSearchSeq;
  const q = (document.getElementById('flSearchInput')?.value || '').trim();
  const params = new URLSearchParams();
  if (q) {
    params.set('mode', 'search');
    params.set('q', q);
  } else {
    params.set('mode', 'latest');
  }
  params.set('limit', '50');
  if (flActiveCat) params.set('category', flActiveCat);
  if (flFreeleechOnly) params.set('freeleech', '1');
  if (force || !flResults.length) {
    box.innerHTML = '<div class="empty">Loading FileList releases...</div>';
  }
  try {
    const res = await fetch(apiUrl('/api/filelist/browse?') + params.toString());
    if (seq !== flSearchSeq) return;
    if (!res.ok) {
      let msg = 'HTTP ' + res.status;
      try {
        const errData = await res.json();
        if (errData && errData.error) msg = errData.error;
      } catch (ignore) {}
      box.innerHTML = '<div class="empty">FileList error: ' + esc(msg) + '</div>';
      return;
    }
    const items = await res.json();
    flResults = Array.isArray(items) ? items : [];
    renderFileListResults();
  } catch (e) {
    if (seq !== flSearchSeq) return;
    box.innerHTML = '<div class="empty">Network error reaching FileList.</div>';
  }
};

function buildFlPerkBadgesHtml(item) {
  const badges = [];
  if (item.freeleech) badges.push('<span class="fl-badge fl-badge-fl">FL</span>');
  if (item.doubleup) badges.push('<span class="fl-badge fl-badge-2x">2x</span>');
  if (item.internal) badges.push('<span class="fl-badge fl-badge-int">INT</span>');
  return badges.join('');
}

function buildFlTechBadgesHtml(item) {
  const tech = extractCardTechBadges(item.name || '');
  return tech.slice(0, 4).map(t => '<span class="fl-badge fl-badge-tech">' + esc(t) + '</span>').join('');
}

function resolveFlCategoryMeta(cat) {
  const c = String(cat || 'Misc').trim().toLowerCase();
  if (c.indexOf('4k blu-ray') >= 0 || c.indexOf('4k bluray') >= 0 || c.indexOf('4k bd') >= 0 || (c.indexOf('4k') >= 0 && (c.indexOf('blu-ray') >= 0 || c.indexOf('bluray') >= 0))) {
    return { key: 'movies_4k_bd', shortLabel: '4K BD', accentHex: '#7C3AED' };
  }
  if (c.indexOf('rodubbed') >= 0 || c.indexOf('ro dubbed') >= 0 || c.indexOf('4k-ro') >= 0 || c.indexOf('audio ro') >= 0 || c.indexOf('dublat') >= 0) {
    return { key: 'ro_dubbed', shortLabel: 'RO', accentHex: '#DC2626' };
  }
  if (c.indexOf('seriale 4k') >= 0 || c.indexOf('tv-series 4k') >= 0 || c.indexOf('tv series 4k') >= 0 || (c.indexOf('tv') >= 0 && c.indexOf('4k') >= 0)) {
    return { key: 'series_4k', shortLabel: 'TV 4K', accentHex: '#059669' };
  }
  if (c.indexOf('seriale hd') >= 0 || c.indexOf('tv-series hd') >= 0 || c.indexOf('tv series hd') >= 0 || (c.indexOf('tv') >= 0 && c.indexOf('hd') >= 0)) {
    return { key: 'series_hd', shortLabel: 'TV HD', accentHex: '#0D9488' };
  }
  if (c.indexOf('seriale sd') >= 0 || c.indexOf('tv-series sd') >= 0 || c.indexOf('tv series sd') >= 0 || c.indexOf('seriale') >= 0 || c.indexOf('tv-series') >= 0 || c.indexOf('tv series') >= 0) {
    return { key: 'series_sd', shortLabel: 'TV SD', accentHex: '#0F766E' };
  }
  if (c.indexOf('hd-ro') >= 0 || c.indexOf('hd ro') >= 0) {
    return { key: 'movies_hd_ro', shortLabel: 'HD-RO', accentHex: '#0284C7' };
  }
  if (c.indexOf('dvd-ro') >= 0 || c.indexOf('dvd ro') >= 0) {
    return { key: 'movies_dvd_ro', shortLabel: 'DVD-RO', accentHex: '#475569' };
  }
  if (c.indexOf('4k') >= 0) {
    return { key: 'movies_4k', shortLabel: '4K', accentHex: '#5B4BFF' };
  }
  if (c.indexOf('blu-ray') >= 0 || c.indexOf('bluray') >= 0 || c.indexOf('bdrip') >= 0 || c.indexOf('remux') >= 0) {
    return { key: 'movies_bd', shortLabel: 'BLU-RAY', accentHex: '#1D4ED8' };
  }
  if (c.indexOf('3d') >= 0) {
    return { key: 'movies_3d', shortLabel: '3D', accentHex: '#2563EB' };
  }
  if (c.indexOf('dvd') >= 0) {
    return { key: 'movies_dvd', shortLabel: 'DVD', accentHex: '#64748B' };
  }
  if (c.indexOf('filme hd') >= 0 || c.indexOf('movies hd') >= 0 || c.indexOf('movie hd') >= 0 || c.indexOf('film hd') >= 0) {
    return { key: 'movies_hd', shortLabel: 'HD', accentHex: '#0284C7' };
  }
  if (c.indexOf('filme sd') >= 0 || c.indexOf('movies sd') >= 0 || c.indexOf('movie sd') >= 0 || c.indexOf('filme') >= 0 || c.indexOf('movie') >= 0) {
    return { key: 'movies_sd', shortLabel: 'SD', accentHex: '#64748B' };
  }
  if (c.indexOf('k-drama') >= 0 || c.indexOf('kdrama') >= 0 || c.indexOf('asian') >= 0) {
    return { key: 'kdrama', shortLabel: 'K-DRAMA', accentHex: '#E11D48' };
  }
  if (c.indexOf('anime') >= 0) {
    return { key: 'anime', shortLabel: 'ANIME', accentHex: '#D97706' };
  }
  if (c.indexOf('desene') >= 0 || c.indexOf('animat') >= 0 || c.indexOf('toon') >= 0) {
    return { key: 'animation', shortLabel: 'TOON', accentHex: '#EA580C' };
  }
  if (c.indexOf('console') >= 0 || c.indexOf('ps4') >= 0 || c.indexOf('ps5') >= 0 || c.indexOf('xbox') >= 0 || c.indexOf('switch') >= 0) {
    return { key: 'games_console', shortLabel: 'CONSOLE', accentHex: '#E11D48' };
  }
  if (c.indexOf('jocuri') >= 0 || c.indexOf('game') >= 0) {
    return { key: 'games_pc', shortLabel: 'PC', accentHex: '#DC2626' };
  }
  if (c.indexOf('linux') >= 0) {
    return { key: 'linux', shortLabel: 'LINUX', accentHex: '#7E22CE' };
  }
  if (c.indexOf('mobile') >= 0 || c.indexOf('android') >= 0 || c.indexOf('ios') >= 0) {
    return { key: 'mobile', shortLabel: 'MOBILE', accentHex: '#9333EA' };
  }
  if (c.indexOf('programe') >= 0 || c.indexOf('soft') >= 0 || c.indexOf('app') >= 0) {
    return { key: 'software', shortLabel: 'APPS', accentHex: '#6D28D9' };
  }
  if (c.indexOf('videoclip') >= 0 || c.indexOf('music video') >= 0) {
    return { key: 'music_video', shortLabel: 'VIDEO', accentHex: '#DB2777' };
  }
  if (c.indexOf('flac') >= 0) {
    return { key: 'flac', shortLabel: 'FLAC', accentHex: '#C026D3' };
  }
  if (c.indexOf('audio') >= 0 || c.indexOf('music') >= 0 || c.indexOf('mp3') >= 0) {
    return { key: 'audio', shortLabel: 'AUDIO', accentHex: '#A21CAF' };
  }
  if (c.indexOf('doc') >= 0) {
    return { key: 'docs', shortLabel: 'DOCS', accentHex: '#0F766E' };
  }
  if (c.indexOf('sport') >= 0) {
    return { key: 'sport', shortLabel: 'SPORT', accentHex: '#16A34A' };
  }
  if (c.indexOf('xxx') >= 0 || c.indexOf('18+') >= 0 || c.indexOf('adult') >= 0) {
    return { key: 'xxx', shortLabel: '18+', accentHex: '#991B1B' };
  }
  return { key: 'misc', shortLabel: 'MISC', accentHex: '#64748B' };
}

function fmtFlNum(n) {
  const v = Number(n) || 0;
  return v.toLocaleString('en-US');
}

function normalizeTorrentMatchName(s) {
  return String(s || '')
    .toLowerCase()
    .replace(/\.torrent$/i, '')
    .replace(/[._\-]+/g, ' ')
    .replace(/\s+/g, ' ')
    .trim();
}

function findActiveTorrentForFlItem(item) {
  if (!item) return null;
  const target = normalizeTorrentMatchName(item.name || '');
  if (target && Array.isArray(allTorrents)) {
    for (let i = 0; i < allTorrents.length; i++) {
      const t = allTorrents[i];
      if (t && normalizeTorrentMatchName(t.name || '') === target) {
        return { torrent: t, inClient: true, matchedBy: 'active' };
      }
    }
  }
  if (item.id && flLoadedIds.has(item.id)) {
    return { torrent: null, inClient: true, matchedBy: 'session' };
  }
  return null;
}

window.jumpToDownloadsTorrent = function(hash, name) {
  const detModal = document.getElementById('filelistDetailsModal');
  if (detModal && detModal.classList.contains('open')) closeFileListDetailsModal();
  const loadModal = document.getElementById('filelistLoadModal');
  if (loadModal && loadModal.classList.contains('open')) closeFileListLoadModal(true);

  const tasksTab = document.querySelector('.oneui-tab[data-tab="tasks"]');
  if (tasksTab && !tasksTab.classList.contains('active')) tasksTab.click();

  let targetTorrent = null;
  if (Array.isArray(allTorrents)) {
    if (hash) targetTorrent = allTorrents.find(t => t && t.info_hash === hash) || null;
    if (!targetTorrent && name) {
      const norm = normalizeTorrentMatchName(name);
      if (norm) targetTorrent = allTorrents.find(t => t && normalizeTorrentMatchName(t.name || '') === norm) || null;
    }
  }
  if (targetTorrent) {
    if (currentFilter !== 'All') {
      currentFilter = 'All';
      document.querySelectorAll('.seg-filter-btn').forEach(b => {
        b.classList.toggle('active', b.getAttribute('data-filter') === 'All');
      });
    }
    if (searchQuery) {
      searchQuery = '';
      const si = document.getElementById('searchInput');
      if (si) si.value = '';
    }
    render();
    setTimeout(() => {
      const cards = document.querySelectorAll('#torrentList [data-torrent-hash]');
      for (let i = 0; i < cards.length; i++) {
        if (cards[i].getAttribute('data-torrent-hash') === targetTorrent.info_hash) {
          const el = cards[i];
          try { el.scrollIntoView({ behavior: 'smooth', block: 'center' }); } catch (ignore) {}
          el.classList.remove('torrent-highlight-pulse');
          void el.offsetWidth;
          el.classList.add('torrent-highlight-pulse');
          setTimeout(() => el.classList.remove('torrent-highlight-pulse'), 2800);
          break;
        }
      }
    }, 60);
  }
};

function syncFileListClientStates() {
  if (Array.isArray(flResults) && flResults.length) {
    const dlIcon = '<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="7 10 12 15 17 10"/><line x1="12" y1="15" x2="12" y2="3"/></svg>';
    document.querySelectorAll('#flResultsList [data-fl-load-idx]').forEach(btn => {
      const idx = parseInt(btn.getAttribute('data-fl-load-idx'), 10);
      const item = flResults[idx];
      if (!item) return;
      const match = findActiveTorrentForFlItem(item);
      if (match) {
        btn.disabled = false;
        btn.classList.add('loaded');
        const h = match.torrent ? match.torrent.info_hash : '';
        btn.setAttribute('data-fl-jump-hash', h);
        btn.setAttribute('data-fl-jump-name', item.name || '');
        btn.title = 'Already in client — click to view in Downloads';
        btn.innerHTML = '✓ In Client';
      } else if (btn.classList.contains('loaded')) {
        btn.disabled = false;
        btn.classList.remove('loaded');
        btn.removeAttribute('data-fl-jump-hash');
        btn.removeAttribute('data-fl-jump-name');
        btn.title = '';
        btn.innerHTML = dlIcon + '<span>Load</span>';
      }
    });
  }
  const detModal = document.getElementById('filelistDetailsModal');
  const detBtn = document.getElementById('flDetLoadBtn');
  if (detModal && detModal.classList.contains('open') && detBtn && flDetailsState.item) {
    const match = findActiveTorrentForFlItem(flDetailsState.item);
    detBtn.disabled = false;
    if (match) {
      detBtn.classList.add('loaded');
      detBtn.setAttribute('data-fl-jump-hash', match.torrent ? match.torrent.info_hash : '');
      detBtn.setAttribute('data-fl-jump-name', flDetailsState.item.name || '');
      detBtn.textContent = '✓ In Client';
    } else {
      detBtn.classList.remove('loaded');
      detBtn.removeAttribute('data-fl-jump-hash');
      detBtn.removeAttribute('data-fl-jump-name');
      detBtn.textContent = 'Load Torrent';
    }
  }
}

function renderFlCategoryPill(cat, interactive) {
  const raw = String(cat || 'Misc').trim();
  const m = resolveFlCategoryMeta(raw);
  const bg = m.accentHex + '1F';
  const bd = m.accentHex + '4D';
  const attr = interactive ? ' role="button" tabindex="0" data-fl-filter-cat="' + esc(raw) + '" title="Filter category: ' + esc(raw) + '"' : '';
  const funnel = interactive ? '<svg class="fl-pill-filter-ico" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><polygon points="22 3 2 3 10 12.46 10 19 14 21 14 12.46 22 3"/></svg>' : '';
  return '<span class="fl-cat-pill"' + attr + ' style="background:' + bg + ';border-color:' + bd + ';color:' + m.accentHex + '">' + funnel + esc(raw) + '</span>';
}

function renderFlCategoryTile(cat, extraClass, interactive) {
  const raw = String(cat || 'Misc').trim();
  const m = resolveFlCategoryMeta(raw);
  const cls = ['fl-cat-col'];
  if (extraClass) cls.push(extraClass);
  const attr = interactive ? ' role="button" tabindex="0" data-fl-filter-cat="' + esc(raw) + '" title="Filter category: ' + esc(raw) + '"' : '';
  return '<div class="' + cls.join(' ') + '"' + attr + ' aria-label="' + esc(raw) + '">' +
    '<img class="fl-cat-img" src="' + apiUrl('/assets/cat/' + m.key + '.png?v=245') + '" width="48" height="48" loading="lazy" alt="">' +
    '<span class="fl-cat-caption" style="color:' + m.accentHex + '">' + esc(m.shortLabel) + '</span>' +
  '</div>';
}

function getSortedFlItems() {
  const indexed = flResults.map((item, idx) => ({ item, idx }));
  if (flSortMode === 'downloads') {
    indexed.sort((a, b) => (b.item.times_completed || 0) - (a.item.times_completed || 0));
  } else if (flSortMode === 'seeders') {
    indexed.sort((a, b) => (b.item.seeders || 0) - (a.item.seeders || 0));
  } else if (flSortMode === 'size') {
    indexed.sort((a, b) => (b.item.size_bytes || 0) - (a.item.size_bytes || 0));
  } else if (flSortMode === 'newest') {
    indexed.sort((a, b) => String(b.item.upload_date || '').localeCompare(String(a.item.upload_date || '')));
  }
  return indexed;
}

function renderFileListResults() {
  const box = document.getElementById('flResultsList');
  if (!box) return;
  if (!flResults.length) {
    box.innerHTML = '<div class="empty">No matching FileList torrents found.</div>';
    return;
  }
  const dlIcon = '<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="7 10 12 15 17 10"/><line x1="12" y1="15" x2="12" y2="3"/></svg>';
  box.innerHTML = getSortedFlItems().map(({ item, idx }) => {
    const clean = cleanTorrentTitle(item.name || '');
    const match = findActiveTorrentForFlItem(item);
    const loaded = !!match;
    const jumpHash = (match && match.torrent) ? match.torrent.info_hash : '';
    const jumpAttr = loaded ? (' data-fl-jump-hash="' + esc(jumpHash) + '" data-fl-jump-name="' + esc(item.name || '') + '" title="Already in client — click to view in Downloads"') : '';
    const perksHtml = buildFlPerkBadgesHtml(item);
    const techHtml = buildFlTechBadgesHtml(item);
    const subDesc = String(item.small_description || '').trim();
    const filesHtml = (item.files > 0) ? '<span class="fl-meta-extra" title="Files">' + fmtFlNum(item.files) + ' files</span>' : '';
    const commHtml = (item.comments > 0) ? '<span class="fl-meta-extra" title="Comments">' + fmtFlNum(item.comments) + ' comments</span>' : '';
    const imdbVal = String(item.imdb || '').trim();
    const imdbHtml = imdbVal ? '<span class="fl-badge fl-badge-tech" title="IMDb ID">' + esc(imdbVal) + '</span>' : '';
    return '<div class="card" data-fl-card-idx="' + idx + '" style="cursor:pointer">' +
      '<div class="fl-result-main">' +
        renderFlCategoryTile(item.category, '', true) +
        '<div class="fl-result-body">' +
          '<div class="fl-result-title-row">' +
            '<div class="fl-result-title">' + esc(clean) + '</div>' +
            (perksHtml ? '<div class="fl-result-perks">' + perksHtml + '</div>' : '') +
          '</div>' +
          '<div class="fl-result-raw mono">' + esc(item.name || '') + '</div>' +
          (subDesc ? '<div class="fl-result-subdesc">' + esc(subDesc) + '</div>' : '') +
          '<div class="fl-result-meta">' +
            renderFlCategoryPill(item.category, true) +
            '<span class="fl-meta-size">' + fmtBytes(item.size_bytes || 0) + '</span>' +
            '<span class="fl-meta-seed">↑ ' + fmtFlNum(item.seeders || 0) + '</span>' +
            '<span class="fl-meta-leech">↓ ' + fmtFlNum(item.leechers || 0) + '</span>' +
            '<span class="fl-meta-dl" title="Completed downloads">✓ ' + fmtFlNum(item.times_completed || 0) + '</span>' +
            filesHtml +
            commHtml +
            imdbHtml +
            techHtml +
          '</div>' +
        '</div>' +
      '</div>' +
      '<div class="fl-result-action">' +
        '<button type="button" class="fl-load-btn' + (loaded ? ' loaded' : '') + '" data-fl-load-idx="' + idx + '"' + jumpAttr + '>' +
          (loaded ? '✓ In Client' : dlIcon + '<span>Load</span>') +
        '</button>' +
      '</div>' +
    '</div>';
  }).join('');
}

function closeFileListDetailsModal() {
  const modal = document.getElementById('filelistDetailsModal');
  if (modal) modal.classList.remove('open');
}

function renderFlDetailsSkeleton() {
  return '<div class="fl-det-skel" style="width:92%"></div>' +
    '<div class="fl-det-skel" style="width:84%"></div>' +
    '<div class="fl-det-skel" style="width:68%"></div>';
}

window.openFileListDetailsModal = async function(idx) {
  const item = flResults[idx];
  if (!item) return;
  const seq = ++flDetailsState.reqSeq;
  flDetailsState.idx = idx;
  flDetailsState.item = item;

  const modal = document.getElementById('filelistDetailsModal');
  const titleEl = document.getElementById('flDetTitle');
  const rawEl = document.getElementById('flDetRaw');
  const catLbl = document.getElementById('flDetCatLabel');
  const srcBadge = document.getElementById('flDetSourceBadge');
  const mediaSlot = document.getElementById('flDetMediaSlot');
  const backdropEl = document.getElementById('flDetBackdrop');
  const badgesEl = document.getElementById('flDetBadges');
  const statsEl = document.getElementById('flDetStats');
  const bodyEl = document.getElementById('flDetBody');
  const flLink = document.getElementById('flDetFileListLink');
  const extLink = document.getElementById('flDetExternalLink');
  const loadBtn = document.getElementById('flDetLoadBtn');

  titleEl.textContent = cleanTorrentTitle(item.name || '');
  rawEl.textContent = item.name || '';
  catLbl.textContent = item.category || 'Details';
  srcBadge.style.display = 'none';
  backdropEl.style.backgroundImage = '';
  mediaSlot.innerHTML = renderFlCategoryTile(item.category, 'modal-tile', false);
  badgesEl.innerHTML = renderFlCategoryPill(item.category, false) + buildFlPerkBadgesHtml(item);
  extLink.style.display = 'none';
  flLink.href = 'https://filelist.io/details.php?id=' + encodeURIComponent(item.id || '');
  const match = findActiveTorrentForFlItem(item);
  loadBtn.disabled = false;
  if (match) {
    loadBtn.classList.add('loaded');
    loadBtn.setAttribute('data-fl-jump-hash', match.torrent ? match.torrent.info_hash : '');
    loadBtn.setAttribute('data-fl-jump-name', item.name || '');
    loadBtn.textContent = '✓ In Client';
  } else {
    loadBtn.classList.remove('loaded');
    loadBtn.removeAttribute('data-fl-jump-hash');
    loadBtn.removeAttribute('data-fl-jump-name');
    loadBtn.textContent = 'Load Torrent';
  }

  const statParts = [
    '<span>' + esc(fmtBytes(item.size_bytes || 0)) + '</span>',
    '<span class="fl-meta-seed">↑ ' + fmtFlNum(item.seeders || 0) + '</span>',
    '<span class="fl-meta-leech">↓ ' + fmtFlNum(item.leechers || 0) + '</span>',
    '<span class="fl-meta-dl">✓ ' + fmtFlNum(item.times_completed || 0) + '</span>'
  ];
  if (item.files > 0) statParts.push('<span>' + fmtFlNum(item.files) + ' files</span>');
  if (item.comments > 0) statParts.push('<span>' + fmtFlNum(item.comments) + ' comments</span>');
  if (item.upload_date) statParts.push('<span style="color:var(--muted)">' + esc(item.upload_date) + '</span>');
  if (item.small_description) statParts.push('<span style="color:var(--muted)">' + esc(item.small_description) + '</span>');
  statsEl.innerHTML = statParts.join('');
  bodyEl.innerHTML = renderFlDetailsSkeleton();
  modal.classList.add('open');

  const qs = new URLSearchParams();
  if (item.id) qs.set('id', String(item.id));
  if (item.name) qs.set('name', item.name);
  if (item.category) qs.set('category', item.category);
  if (item.imdb) qs.set('imdb', item.imdb);

  try {
    const res = await fetch(apiUrl('/api/filelist/details?') + qs.toString());
    if (seq !== flDetailsState.reqSeq) return;
    if (!res.ok) throw new Error('HTTP ' + res.status);
    const d = await res.json();
    if (seq !== flDetailsState.reqSeq) return;

    if (d.title) titleEl.textContent = d.title + (d.year ? ' (' + d.year + ')' : '');
    if (d.source) {
      srcBadge.textContent = String(d.source).toUpperCase();
      srcBadge.style.display = 'inline-flex';
    }
    if (d.backdrop) backdropEl.style.backgroundImage = 'url("' + esc(d.backdrop) + '")';
    if (d.poster) {
      const isWide = d.source === 'steam';
      mediaSlot.innerHTML = '<img class="fl-det-poster' + (isWide ? ' wide' : '') + '" src="' + esc(d.poster) + '" alt="">';
    }
    let badgeHtml = renderFlCategoryPill(item.category, false) + buildFlPerkBadgesHtml(item);
    if (d.rating) badgeHtml += '<span class="fl-det-rating">★ ' + esc(d.rating) + '</span>';
    if (Array.isArray(d.genres)) {
      badgeHtml += d.genres.slice(0, 5).map(g => '<span class="fl-det-genre">' + esc(g) + '</span>').join('');
    }
    badgesEl.innerHTML = badgeHtml;

    if (d.external_url) {
      extLink.href = d.external_url;
      extLink.style.display = 'inline-flex';
    }
    if (d.filelist_url) flLink.href = d.filelist_url;

    let bodyHtml = '';
    if (d.description) bodyHtml += '<div class="fl-det-desc">' + esc(d.description) + '</div>';
    if (Array.isArray(d.screenshots) && d.screenshots.length) {
      bodyHtml += '<div class="fl-det-shots">' + d.screenshots.slice(0, 3).map(u => '<img src="' + esc(u) + '" loading="lazy" alt="">').join('') + '</div>';
    }
    if (Array.isArray(d.specs) && d.specs.length) {
      bodyHtml += '<div class="fl-det-specs">' + d.specs.map(s => '<div class="fl-det-spec"><div class="fl-det-spec-lbl">' + esc(s.label || '') + '</div><div class="fl-det-spec-val">' + esc(s.value || '') + '</div></div>').join('') + '</div>';
    }
    if (!bodyHtml) bodyHtml = '<div style="font-size:13px;color:var(--muted)">No additional metadata found for this release.</div>';
    bodyEl.innerHTML = bodyHtml;
  } catch (err) {
    if (seq !== flDetailsState.reqSeq) return;
    bodyEl.innerHTML = '<div style="font-size:13px;color:var(--muted)">Could not fetch extra metadata right now.</div>';
  }
};

document.getElementById('closeFlDetBtn').onclick = closeFileListDetailsModal;
document.getElementById('filelistDetailsModal').addEventListener('click', e => {
  if (e.target && e.target.id === 'filelistDetailsModal') closeFileListDetailsModal();
});
document.getElementById('flDetLoadBtn').onclick = function() {
  if (this.classList.contains('loaded')) {
    window.jumpToDownloadsTorrent(this.getAttribute('data-fl-jump-hash') || '', this.getAttribute('data-fl-jump-name') || '');
    return;
  }
  const idx = flDetailsState.idx;
  closeFileListDetailsModal();
  if (idx >= 0) window.openFileListLoadModal(idx, { fromDetails: true });
};

document.getElementById('flResultsList').addEventListener('click', e => {
  const catBtn = e.target.closest('[data-fl-filter-cat]');
  if (catBtn) {
    e.stopPropagation();
    window.toggleFlCategoryFilter(catBtn.getAttribute('data-fl-filter-cat'), e);
    return;
  }
  const loadBtn = e.target.closest('[data-fl-load-idx]');
  if (loadBtn) {
    e.stopPropagation();
    if (loadBtn.disabled) return;
    if (loadBtn.classList.contains('loaded')) {
      window.jumpToDownloadsTorrent(loadBtn.getAttribute('data-fl-jump-hash') || '', loadBtn.getAttribute('data-fl-jump-name') || '');
      return;
    }
    const idx = parseInt(loadBtn.getAttribute('data-fl-load-idx'), 10);
    window.openFileListLoadModal(idx);
    return;
  }
  const card = e.target.closest('[data-fl-card-idx]');
  if (card) {
    const idx = parseInt(card.getAttribute('data-fl-card-idx'), 10);
    window.openFileListDetailsModal(idx);
  }
});

let flLoadState = {
  item: null,
  idx: -1,
  category: 'General',
  customDestPath: '',
  freeSpaceBytes: 0,
  sequential: false,
  loading: false,
  spaceOverride: false,
  returnToDetailsIdx: -1
};

function renderFlLoadCatPicker() {
  const box = document.getElementById('flLoadCatPicker');
  if (!box) return;
  const list = getCategoryNames();
  box.innerHTML = list.map(c =>
    '<button type="button" class="cat-pill ' + catClass(c) + ' cat-choice' + (flLoadState.category === c ? ' selected' : '') + '" data-flload-cat="' + esc(c) + '">' + esc(c) + '</button>'
  ).join('');
}

function updateFlLoadModalUI() {
  const activePath = flLoadState.customDestPath || fsCategoriesMap[flLoadState.category] || flLoadState.category || '';
  const pathEl = document.getElementById('flLoadPathText');
  if (pathEl) pathEl.textContent = activePath || '—';

  const metaEl = document.getElementById('flLoadPathMeta');
  if (metaEl) metaEl.style.display = flLoadState.customDestPath ? 'flex' : 'none';

  const fb = freeForDest({
    category: flLoadState.category,
    destPath: flLoadState.customDestPath || fsCategoriesMap[flLoadState.category] || '',
    freeSpaceBytes: flLoadState.customDestPath ? flLoadState.freeSpaceBytes : 0
  });
  const freeEl = document.getElementById('flLoadFreeHint');
  if (freeEl) {
    freeEl.textContent = fb > 0 ? (fmtBytes(fb) + ' free') : '';
  }

  const itemSize = (flLoadState.item && (flLoadState.item.size_bytes || flLoadState.item.size)) || 0;
  const alertEl = document.getElementById('flLoadSpaceAlert');
  const overrideWrap = document.getElementById('flLoadSpaceOverrideWrap');
  const overrideChk = document.getElementById('flLoadSpaceOverride');
  let spaceBlocked = false;
  if (fb > 0 && itemSize > 0) {
    if (itemSize > fb) {
      const deficit = itemSize - fb;
      if (alertEl) {
        alertEl.className = 'fl-space-alert critical';
        alertEl.textContent = 'Not enough disk space — short by ' + fmtBytes(deficit);
        alertEl.style.display = 'flex';
      }
      if (overrideWrap) overrideWrap.style.display = 'flex';
      if (overrideChk) overrideChk.checked = !!flLoadState.spaceOverride;
      spaceBlocked = !flLoadState.spaceOverride;
    } else if ((fb - itemSize) < Math.max(fb * 0.10, 2 * 1024 * 1024 * 1024)) {
      const rem = fb - itemSize;
      if (alertEl) {
        alertEl.className = 'fl-space-alert warn';
        alertEl.textContent = 'Low disk space — only ' + fmtBytes(rem) + ' will remain after download';
        alertEl.style.display = 'flex';
      }
      if (overrideWrap) overrideWrap.style.display = 'none';
      if (overrideChk) overrideChk.checked = false;
    } else {
      if (alertEl) { alertEl.style.display = 'none'; alertEl.textContent = ''; }
      if (overrideWrap) overrideWrap.style.display = 'none';
      if (overrideChk) overrideChk.checked = false;
    }
  } else {
    if (alertEl) { alertEl.style.display = 'none'; alertEl.textContent = ''; }
    if (overrideWrap) overrideWrap.style.display = 'none';
    if (overrideChk) overrideChk.checked = false;
  }

  document.querySelectorAll('#flLoadCatPicker .cat-choice').forEach(b => {
    b.classList.toggle('selected', b.getAttribute('data-flload-cat') === flLoadState.category);
  });

  const seqBtn = document.getElementById('flLoadSeqBtn');
  const seqSw = document.getElementById('flLoadSeqSwitch');
  if (seqBtn) seqBtn.setAttribute('aria-checked', flLoadState.sequential ? 'true' : 'false');
  if (seqSw) seqSw.classList.toggle('on', !!flLoadState.sequential);

  const confirmBtn = document.getElementById('flLoadConfirmBtn');
  const cancelBtn = document.getElementById('flLoadCancelBtn');
  const browseBtn = document.getElementById('flLoadBrowseBtn');
  if (confirmBtn) {
    confirmBtn.disabled = flLoadState.loading || spaceBlocked;
    confirmBtn.innerHTML = flLoadState.loading
      ? '<span class="fl-spinner"></span><span>Loading...</span>'
      : 'Download Here';
  }
  if (cancelBtn) cancelBtn.disabled = flLoadState.loading;
  if (browseBtn) browseBtn.disabled = flLoadState.loading;
}

function setFlLoadError(msg) {
  const errEl = document.getElementById('flLoadError');
  if (!errEl) return;
  if (msg) {
    errEl.textContent = msg;
    errEl.style.display = 'block';
  } else {
    errEl.textContent = '';
    errEl.style.display = 'none';
  }
}

window.openFileListLoadModal = function(idx, opts) {
  const item = flResults[idx];
  if (!item || !item.id) return;
  if (findActiveTorrentForFlItem(item)) return;

  const suggested = suggestCategoryForFileList(item.category);
  flLoadState = {
    item: item,
    idx: idx,
    category: suggested,
    customDestPath: '',
    freeSpaceBytes: 0,
    sequential: !!flSeqEnabled,
    loading: false,
    spaceOverride: false,
    returnToDetailsIdx: (opts && opts.fromDetails) ? idx : -1
  };

  const loadTileEl = document.getElementById('flLoadCatTile');
  if (loadTileEl) loadTileEl.innerHTML = renderFlCategoryTile(item.category, 'modal-tile');
  document.getElementById('flLoadTitle').textContent = cleanTorrentTitle(item.name || '');
  document.getElementById('flLoadRaw').textContent = item.name || '';
  document.getElementById('flLoadStats').innerHTML =
    renderFlCategoryPill(item.category) +
    '<span>' + esc(fmtBytes(item.size_bytes || 0)) + '</span>' +
    '<span style="color:var(--mint-ink);font-weight:700">↑ ' + (item.seeders || 0) + '</span>' +
    '<span>↓ ' + (item.leechers || 0) + '</span>' +
    (buildFlPerkBadgesHtml(item) + buildFlTechBadgesHtml(item));

  setFlLoadError('');
  renderFlLoadCatPicker();
  updateFlLoadModalUI();
  document.getElementById('filelistLoadModal').classList.add('open');
};

window.loadFileListItem = function(idx) {
  window.openFileListLoadModal(idx);
};

function closeFileListLoadModal(skipReturn) {
  if (flLoadState.loading) return;
  const retIdx = (!skipReturn && flLoadState.returnToDetailsIdx >= 0) ? flLoadState.returnToDetailsIdx : -1;
  flLoadState.returnToDetailsIdx = -1;
  document.getElementById('filelistLoadModal').classList.remove('open');
  if (retIdx >= 0 && typeof window.openFileListDetailsModal === 'function') {
    window.openFileListDetailsModal(retIdx);
  }
}

document.getElementById('closeFlLoadBtn').onclick = () => closeFileListLoadModal(false);
document.getElementById('flLoadCancelBtn').onclick = () => closeFileListLoadModal(false);
document.getElementById('filelistLoadModal').addEventListener('click', e => {
  if (e.target && e.target.id === 'filelistLoadModal') closeFileListLoadModal(false);
});

const flSpaceChk = document.getElementById('flLoadSpaceOverride');
if (flSpaceChk) {
  flSpaceChk.addEventListener('change', e => {
    flLoadState.spaceOverride = !!e.target.checked;
    updateFlLoadModalUI();
  });
}

document.getElementById('flLoadCatPicker').addEventListener('click', e => {
  const btn = e.target.closest('[data-flload-cat]');
  if (!btn || flLoadState.loading) return;
  flLoadState.category = btn.getAttribute('data-flload-cat') || 'General';
  if (!flLoadState.customDestPath) {
    flLoadState.freeSpaceBytes = 0;
  }
  flLoadState.spaceOverride = false;
  setFlLoadError('');
  updateFlLoadModalUI();
});

document.getElementById('flLoadResetPathBtn').onclick = () => {
  if (flLoadState.loading) return;
  flLoadState.customDestPath = '';
  flLoadState.freeSpaceBytes = 0;
  flLoadState.spaceOverride = false;
  setFlLoadError('');
  updateFlLoadModalUI();
};

document.getElementById('flLoadSeqBtn').onclick = () => {
  if (flLoadState.loading) return;
  flLoadState.sequential = !flLoadState.sequential;
  updateFlLoadModalUI();
};

document.getElementById('flLoadBrowseBtn').onclick = () => {
  if (flLoadState.loading) return;
  const activePath = flLoadState.customDestPath || fsCategoriesMap[flLoadState.category] || '';
  openFsBrowser({
    mode: 'PICK_DESTINATION',
    initialPath: activePath,
    initialCategory: flLoadState.category,
    onPick: picked => {
      if (picked && picked.path) {
        flLoadState.customDestPath = picked.path;
        flLoadState.freeSpaceBytes = picked.freeSpaceBytes || 0;
        flLoadState.spaceOverride = false;
        const cats = getCategoryNames();
        if (picked.category && cats.indexOf(picked.category) !== -1) {
          flLoadState.category = picked.category;
        }
        setFlLoadError('');
        updateFlLoadModalUI();
      }
    }
  });
};

document.getElementById('flLoadConfirmBtn').onclick = async () => {
  const item = flLoadState.item;
  if (!item || !item.id || flLoadState.loading) return;
  const destPath = flLoadState.customDestPath || fsCategoriesMap[flLoadState.category] || '';
  flLoadState.loading = true;
  setFlLoadError('');
  updateFlLoadModalUI();

  try {
    const res = await fetch(apiUrl('/api/filelist/load'), {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        id: item.id,
        category: flLoadState.category,
        dest_path: destPath,
        sequential: !!flLoadState.sequential
      })
    });
    if (!res.ok) {
      let msg = 'Load failed (' + res.status + ')';
      try {
        const rawErr = await res.text();
        if (rawErr) {
          try {
            const errData = JSON.parse(rawErr);
            if (errData && errData.error) msg = errData.error;
            else msg = rawErr;
          } catch (ignoreJson) {
            msg = rawErr;
          }
        }
      } catch (ignoreRead) {}
      flLoadState.loading = false;
      setFlLoadError(msg);
      updateFlLoadModalUI();
      return;
    }

    flLoadedIds.add(item.id);
    const btn = document.querySelector('#flResultsList [data-fl-load-idx="' + flLoadState.idx + '"]');
    if (btn) {
      btn.disabled = false;
      btn.classList.add('loaded');
      btn.setAttribute('data-fl-jump-hash', '');
      btn.setAttribute('data-fl-jump-name', item.name || '');
      btn.title = 'Already in client — click to view in Downloads';
      btn.textContent = '✓ In Client';
    }
    const labelDest = destPath ? (destPath.split('/').filter(Boolean).pop() || destPath) : flLoadState.category;
    flLoadState.loading = false;
    closeFileListLoadModal(true);
    const loadedName = item.name || '';
    showToast('Loaded to ' + labelDest + ': ' + cleanTorrentTitle(loadedName), false, {
      actionLabel: 'View in Downloads',
      onAction: () => window.jumpToDownloadsTorrent('', loadedName)
    });
    refresh();
  } catch (e) {
    flLoadState.loading = false;
    setFlLoadError('Network error loading torrent. Please try again.');
    updateFlLoadModalUI();
  }
};

loadFileListSettings(true);

window.togglePause = async function(hash, currentlyPaused) {
  const action = currentlyPaused ? 'resume' : 'pause';
  await fetch(apiUrl('/api/torrents/') + encodeURIComponent(hash) + '/' + action, { method: 'POST' });
  refresh();
};

window.openDelete = function(hash, name) {
  deleteTargetHash = hash;
  document.getElementById('delName').textContent = name;
  document.getElementById('delModal').classList.add('open');
};

document.getElementById('closeDelBtn').onclick = () => document.getElementById('delModal').classList.remove('open');
document.getElementById('delKeepBtn').onclick = async () => {
  if (!deleteTargetHash) return;
  await fetch(apiUrl('/api/torrents/') + encodeURIComponent(deleteTargetHash) + '/delete?files=false', { method: 'POST' });
  document.getElementById('delModal').classList.remove('open');
  refresh();
};
document.getElementById('delFilesBtn').onclick = async () => {
  if (!deleteTargetHash) return;
  await fetch(apiUrl('/api/torrents/') + encodeURIComponent(deleteTargetHash) + '/delete?files=true', { method: 'POST' });
  document.getElementById('delModal').classList.remove('open');
  refresh();
};

(function initInlineTaskSearch() {
  const toggleBtn = document.getElementById('taskSearchToggle');
  const wrap = document.getElementById('taskSearchWrap');
  const input = document.getElementById('searchInput');
  const clearBtn = document.getElementById('taskSearchClear');
  if (!toggleBtn || !wrap || !input || !clearBtn) return;

  function syncToggleState() {
    const isOpen = wrap.classList.contains('open');
    toggleBtn.classList.toggle('active', isOpen || searchQuery.trim().length > 0);
    toggleBtn.setAttribute('aria-expanded', isOpen ? 'true' : 'false');
  }

  function closeSearch(clearText) {
    wrap.classList.remove('open');
    if (clearText && (searchQuery || input.value)) {
      searchQuery = '';
      input.value = '';
      render();
    }
    input.blur();
    syncToggleState();
  }

  toggleBtn.onclick = () => {
    if (wrap.classList.contains('open')) {
      closeSearch(true);
    } else {
      wrap.classList.add('open');
      syncToggleState();
      setTimeout(() => input.focus(), 60);
    }
  };

  input.oninput = e => {
    searchQuery = e.target.value;
    syncToggleState();
    render();
  };

  input.onkeydown = e => {
    if (e.key === 'Escape') {
      e.preventDefault();
      closeSearch(true);
    }
  };

  clearBtn.onclick = () => {
    if (input.value) {
      searchQuery = '';
      input.value = '';
      syncToggleState();
      render();
      input.focus();
    } else {
      closeSearch(false);
    }
  };
})();

document.querySelectorAll('#filters .seg-filter-btn').forEach(btn => {
  btn.onclick = () => {
    document.querySelectorAll('#filters .seg-filter-btn').forEach(b => b.classList.remove('active'));
    btn.classList.add('active');
    const idx = parseInt(btn.dataset.idx || '0', 10);
    const thumb = document.getElementById('filterThumb');
    if (thumb) thumb.style.transform = 'translateX(' + (idx * 100) + '%)';
    currentFilter = btn.dataset.filter;
    render();
  };
});

const addModal = document.getElementById('addModal');
const dropzone = document.getElementById('dropzone');
const fileInput = document.getElementById('fileInput');
const fileLabel = document.getElementById('fileLabel');
const magnetInput = document.getElementById('magnetInput');
const bulkMagnetBadge = document.getElementById('bulkMagnetBadge');

function extractMagnets(text) {
  const raw = (text || '').match(/magnet:\?[^\s"'<>]+/gi) || [];
  const seen = new Set();
  const out = [];
  for (let i = 0; i < raw.length; i++) {
    const cleaned = raw[i].replace(/[.,;)]+$/, '');
    if (!cleaned) continue;
    const btihMatch = cleaned.match(/xt=urn:btih:([^&]+)/i);
    const key = btihMatch ? btihMatch[1].toLowerCase() : cleaned.toLowerCase();
    if (!seen.has(key)) {
      seen.add(key);
      out.push(cleaned);
    }
  }
  return out;
}

function updateBulkMagnetUI() {
  const btn = document.getElementById('submitAddBtn');
  const magnets = extractMagnets(magnetInput ? magnetInput.value : '');
  if (bulkMagnetBadge) {
    if (!selectedFile && magnets.length >= 2) {
      bulkMagnetBadge.textContent = magnets.length + ' magnets detected';
      bulkMagnetBadge.style.display = 'inline-flex';
    } else {
      bulkMagnetBadge.style.display = 'none';
    }
  }
  if (btn && !btn.disabled) {
    btn.textContent = (!selectedFile && magnets.length >= 2) ? ('Add ' + magnets.length + ' Torrents') : 'Continue';
  }
}

if (magnetInput) {
  magnetInput.addEventListener('input', updateBulkMagnetUI);
}

document.getElementById('openAddBtn').onclick = () => {
  selectedFile = null;
  fileInput.value = '';
  fileLabel.textContent = 'Drop or browse .torrent files';
  magnetInput.value = '';
  updateBulkMagnetUI();
  updateAddDestUI();
  addModal.classList.add('open');
};
document.getElementById('closeAddBtn').onclick = () => addModal.classList.remove('open');
document.getElementById('addBrowseBtn').onclick = () => {
  openFsBrowser({
    mode: 'PICK_DESTINATION',
    initialPath: addDest.destPath,
    initialCategory: addDest.category,
    onPick: picked => {
      addDest = { category: picked.category, destPath: picked.path, freeSpaceBytes: picked.freeSpaceBytes };
      updateAddDestUI();
    }
  });
};

dropzone.onclick = () => fileInput.click();
fileInput.onchange = () => {
  if (fileInput.files && fileInput.files[0]) {
    selectedFile = fileInput.files[0];
    fileLabel.textContent = selectedFile.name;
  }
};
dropzone.ondragover = e => { e.preventDefault(); dropzone.classList.add('drag'); };
dropzone.ondragleave = () => dropzone.classList.remove('drag');
dropzone.ondrop = e => {
  e.preventDefault();
  dropzone.classList.remove('drag');
  if (e.dataTransfer.files && e.dataTransfer.files[0]) {
    selectedFile = e.dataTransfer.files[0];
    fileLabel.textContent = selectedFile.name;
  }
};

document.getElementById('submitAddBtn').onclick = async () => {
  const btn = document.getElementById('submitAddBtn');
  const destCopy = Object.assign({}, addDest);
  if (!destCopy.destPath && fsCategoriesMap[destCopy.category]) {
    destCopy.destPath = fsCategoriesMap[destCopy.category];
  }

  if (selectedFile) {
    if (btn) { btn.disabled = true; btn.textContent = 'Inspecting...'; }
    try {
      const inspectFd = new FormData();
      inspectFd.append('torrent', selectedFile, selectedFile.name);
      const iRes = await fetch(apiUrl('/api/torrents/inspect'), { method: 'POST', body: inspectFd });
      if (iRes.ok) {
        const info = await iRes.json();
        if ((info.file_count || 0) > 1) {
          addModal.classList.remove('open');
          openPreDownloadFilesModal({
            kind: 'torrent_file',
            title: info.name || selectedFile.name,
            fileObj: selectedFile,
            dest: destCopy,
            files: (info.files || []).map(f => ({ index: f.index, path: f.path, size: f.size, progress: 0, selected: true }))
          });
          return;
        }
      }
      const fd = new FormData();
      fd.append('category', destCopy.category || 'General');
      if (destCopy.destPath) fd.append('dest_path', destCopy.destPath);
      fd.append('torrent', selectedFile, selectedFile.name);
      const res = await fetch(apiUrl('/api/torrents/add'), { method: 'POST', body: fd });
      if (res.ok) {
        addModal.classList.remove('open');
        showToast('Started: ' + selectedFile.name);
        refresh();
      } else {
        showToast('Failed to add torrent', true);
      }
    } finally {
      if (btn) { btn.disabled = false; btn.textContent = 'Continue'; }
    }
    return;
  }

  const rawVal = (magnetInput.value || '').trim();
  if (!rawVal) return;
  const magnets = extractMagnets(rawVal);

  if (magnets.length >= 2) {
    let added = 0;
    let failed = 0;
    if (btn) btn.disabled = true;
    try {
      for (let i = 0; i < magnets.length; i++) {
        if (btn) btn.textContent = 'Adding ' + (i + 1) + '/' + magnets.length + '...';
        try {
          const fd = new FormData();
          fd.append('category', destCopy.category || 'General');
          if (destCopy.destPath) fd.append('dest_path', destCopy.destPath);
          fd.append('magnet', magnets[i]);
          const res = await fetch(apiUrl('/api/torrents/add'), { method: 'POST', body: fd });
          if (res.ok) added++;
          else failed++;
        } catch (_) {
          failed++;
        }
      }
      addModal.classList.remove('open');
      magnetInput.value = '';
      refresh();
      if (failed === 0) {
        showToast('Added ' + added + '/' + magnets.length + ' torrents');
      } else {
        showToast('Added ' + added + '/' + magnets.length + ' (' + failed + ' failed)', added === 0);
      }
    } finally {
      if (btn) btn.disabled = false;
      updateBulkMagnetUI();
    }
    return;
  }

  const singleMag = magnets.length === 1 ? magnets[0] : rawVal;
  if (btn) { btn.disabled = true; btn.textContent = 'Staging...'; }
  try {
    addModal.classList.remove('open');
    await startMagnetStagingFlow(singleMag, destCopy, 'Magnet Torrent');
  } finally {
    if (btn) btn.disabled = false;
    updateBulkMagnetUI();
  }
};


/* =========================================================
   PREMIUM 3: TURTLE MODE, VOLUMES, INSPECTOR, DROP, CMD+K
   ========================================================= */
let turtleState = { enabled: false, dlKBps: 5120, ulKBps: 1024 };
let tempStagingEnabled = true;
let nasVolumes = [];
let nasTempC = 0;

function updateTurtleUI() {
  const btn = document.getElementById('turtleBtn');
  const txt = document.getElementById('turtleBtnText');
  if (!btn || !txt) return;
  if (turtleState.enabled) {
    btn.classList.add('active');
    const mb = (turtleState.dlKBps / 1024);
    txt.textContent = turtleState.dlKBps > 0 ? (mb >= 1 ? mb.toFixed(0) : mb.toFixed(1)) + ' MB/s' : 'On';
  } else {
    btn.classList.remove('active');
    txt.textContent = 'Off';
  }
}

async function postTurtleSettings(enabled, dlKBps, ulKBps) {
  const res = await fetch(apiUrl('/api/settings/limits'), {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({
      turtle_enabled: enabled,
      turtle_download_kbps: dlKBps,
      turtle_upload_kbps: ulKBps
    })
  });
  if (!res.ok) {
    showToast('Failed to update bandwidth limits', true);
    return false;
  }
  const d = await res.json();
  turtleState.enabled = !!d.turtle_enabled;
  turtleState.dlKBps = d.turtle_download_kbps || 0;
  turtleState.ulKBps = d.turtle_upload_kbps || 0;
  updateTurtleUI();
  return true;
}

document.getElementById('turtleBtn').onclick = async () => {
  const next = !turtleState.enabled;
  const ok = await postTurtleSettings(next, turtleState.dlKBps, turtleState.ulKBps);
  if (ok) showToast(next ? 'Turtle Mode ON (' + (turtleState.dlKBps / 1024).toFixed(1) + ' MB/s)' : 'Turtle Mode OFF');
};

document.getElementById('openSettingsBtn').onclick = () => {
  document.getElementById('settingsTurtleEnabled').checked = !!turtleState.enabled;
  document.getElementById('settingsDlMB').value = (turtleState.dlKBps / 1024).toFixed(1);
  document.getElementById('settingsUlMB').value = (turtleState.ulKBps / 1024).toFixed(1);
  const stgEl = document.getElementById('settingsStagingEnabled');
  if (stgEl) stgEl.checked = !!tempStagingEnabled;
  const flMsg = document.getElementById('flSettingsMsg');
  if (flMsg) { flMsg.textContent = ''; flMsg.className = 'fl-settings-msg'; }
  const flPass = document.getElementById('flPasskeyInput');
  if (flPass) flPass.value = '';
  const jfMsg = document.getElementById('jfSettingsMsg');
  if (jfMsg) { jfMsg.textContent = ''; jfMsg.className = 'fl-settings-msg'; }
  const jfKey = document.getElementById('jfApiKeyInput');
  if (jfKey) jfKey.value = '';
  const tokMsg = document.getElementById('apiTokenMsg');
  if (tokMsg) { tokMsg.textContent = ''; tokMsg.className = 'fl-settings-msg'; }
  updateApiTokenSettingsUI();
  updateFileListSettingsUI();
  updateJellyfinSettingsUI();
  loadFileListSettings(false);
  loadJellyfinSettings();
  document.getElementById('settingsModal').classList.add('open');
};
document.getElementById('apiTokenSaveBtn').onclick = async () => {
  const btn = document.getElementById('apiTokenSaveBtn');
  const msg = document.getElementById('apiTokenMsg');
  const inp = document.getElementById('apiTokenInput');
  const tok = (inp && inp.value ? inp.value : '').trim();
  try {
    if (tok) localStorage.setItem(API_TOKEN_STORAGE_KEY, tok);
    else localStorage.removeItem(API_TOKEN_STORAGE_KEY);
  } catch (e) {}
  updateApiTokenSettingsUI();
  btn.disabled = true;
  btn.textContent = 'Checking...';
  if (msg) { msg.textContent = ''; msg.className = 'fl-settings-msg'; }
  try {
    const state = await refresh();
    if (state === 'ok') {
      if (msg) { msg.textContent = tok ? 'Token saved & connected' : 'Connected over LAN'; msg.className = 'fl-settings-msg ok'; }
      showToast(tok ? 'API token saved' : 'Using LAN access');
      loadFsRoots();
      loadFileListSettings(false);
    } else if (state === 'auth') {
      if (msg) { msg.textContent = 'Invalid or missing API token (HTTP 401)'; msg.className = 'fl-settings-msg err'; }
      showToast('Authentication failed (401)', true);
    } else {
      if (msg) { msg.textContent = 'Server unreachable'; msg.className = 'fl-settings-msg err'; }
      showToast('Server unreachable', true);
    }
  } finally {
    btn.disabled = false;
    btn.textContent = 'Save Token';
  }
};
document.getElementById('apiTokenClearBtn').onclick = async () => {
  const inp = document.getElementById('apiTokenInput');
  const msg = document.getElementById('apiTokenMsg');
  if (inp) inp.value = '';
  try { localStorage.removeItem(API_TOKEN_STORAGE_KEY); } catch (e) {}
  updateApiTokenSettingsUI();
  const state = await refresh();
  if (state === 'ok') {
    if (msg) { msg.textContent = 'Token cleared (LAN access active)'; msg.className = 'fl-settings-msg ok'; }
    showToast('API token cleared');
    loadFsRoots();
    loadFileListSettings(false);
  } else if (state === 'auth') {
    if (msg) { msg.textContent = 'Token cleared (auth required on this connection)'; msg.className = 'fl-settings-msg err'; }
    showToast('Token cleared — auth required', true);
  } else {
    if (msg) { msg.textContent = 'Token cleared'; msg.className = 'fl-settings-msg'; }
  }
};
document.getElementById('flSaveTestBtn').onclick = async () => {
  const btn = document.getElementById('flSaveTestBtn');
  const msg = document.getElementById('flSettingsMsg');
  const username = (document.getElementById('flUsernameInput')?.value || '').trim();
  const passkey = (document.getElementById('flPasskeyInput')?.value || '').trim();
  btn.disabled = true;
  btn.textContent = 'Saving & Testing...';
  if (msg) { msg.textContent = ''; msg.className = 'fl-settings-msg'; }
  try {
    const saveUrl = apiUrl('/api/settings/filelist');
    const saveRes = await fetch(saveUrl, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ username: username, passkey: passkey })
    });
    const saveData = await saveRes.json().catch(() => ({}));
    if (!saveRes.ok) {
      throw new Error(saveData.error || ('Save failed (' + saveRes.status + ' ' + saveUrl + ')'));
    }
    fileListSettings = {
      username: saveData.username || '',
      has_passkey: !!saveData.has_passkey,
      configured: !!saveData.configured
    };
    flSettingsLoaded = true;
    const passEl = document.getElementById('flPasskeyInput');
    if (passEl) passEl.value = '';
    updateFileListSettingsUI();
    if (!fileListSettings.configured) {
      if (msg) { msg.textContent = 'Credentials cleared'; msg.className = 'fl-settings-msg'; }
      showToast('FileList credentials cleared');
      return;
    }
    const testUrl = apiUrl('/api/filelist/browse?mode=latest&limit=5');
    const testRes = await fetch(testUrl);
    if (!testRes.ok) {
      const testErr = await testRes.json().catch(() => ({}));
      throw new Error(testErr.error || ('Connection test failed (' + testRes.status + ' ' + testUrl + ')'));
    }
    if (msg) { msg.textContent = 'Connected to FileList'; msg.className = 'fl-settings-msg ok'; }
    showToast('Connected to FileList');
    if (activeBrowseSource === 'filelist') {
      window.fetchFileList(true);
    }
  } catch (err) {
    const errText = err && err.message ? err.message : 'Connection failed';
    if (msg) { msg.textContent = errText; msg.className = 'fl-settings-msg err'; }
    showToast(errText, true);
  } finally {
    btn.disabled = false;
    btn.textContent = 'Save & Test';
  }
};
let jellyfinSettings = { enabled: false, url: '', has_api_key: false, configured: false };

function updateJellyfinSettingsUI() {
  const pill = document.getElementById('jfStatusPill');
  const enEl = document.getElementById('jfEnabledInput');
  const urlEl = document.getElementById('jfUrlInput');
  const keyEl = document.getElementById('jfApiKeyInput');
  const configured = !!jellyfinSettings.configured;
  const active = configured && !!jellyfinSettings.enabled;
  if (pill) {
    pill.textContent = active ? 'Connected' : (configured ? 'Disabled' : 'Not configured');
    pill.className = 'fl-status-pill ' + (active ? 'ok' : 'off');
  }
  if (enEl && document.activeElement !== enEl) {
    enEl.checked = !!jellyfinSettings.enabled;
  }
  if (urlEl && document.activeElement !== urlEl) {
    urlEl.value = jellyfinSettings.url || '';
  }
  if (keyEl) {
    keyEl.placeholder = jellyfinSettings.has_api_key ? 'Leave blank to keep saved key' : 'Enter Jellyfin API key';
  }
}

async function loadJellyfinSettings() {
  try {
    const res = await fetch(apiUrl('/api/settings/jellyfin'));
    if (res.ok) {
      const data = await res.json();
      jellyfinSettings = {
        enabled: !!data.enabled,
        url: data.url || '',
        has_api_key: !!data.has_api_key,
        configured: !!data.configured || (!!data.url && !!data.has_api_key)
      };
      updateJellyfinSettingsUI();
    }
  } catch (e) {}
}

document.getElementById('jfSaveTestBtn').onclick = async () => {
  const btn = document.getElementById('jfSaveTestBtn');
  const msg = document.getElementById('jfSettingsMsg');
  const enabled = !!document.getElementById('jfEnabledInput')?.checked;
  const url = (document.getElementById('jfUrlInput')?.value || '').trim();
  const apiKey = (document.getElementById('jfApiKeyInput')?.value || '').trim();
  btn.disabled = true;
  btn.textContent = 'Saving & Testing...';
  if (msg) { msg.textContent = ''; msg.className = 'fl-settings-msg'; }
  try {
    const saveUrl = apiUrl('/api/settings/jellyfin');
    const saveRes = await fetch(saveUrl, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ enabled: enabled, url: url, api_key: apiKey })
    });
    const saveData = await saveRes.json().catch(() => ({}));
    if (!saveRes.ok) {
      throw new Error(saveData.error || ('Save failed (' + saveRes.status + ' ' + saveUrl + ')'));
    }
    jellyfinSettings = {
      enabled: saveData.enabled !== undefined ? !!saveData.enabled : enabled,
      url: saveData.url !== undefined ? (saveData.url || '') : url,
      has_api_key: saveData.has_api_key !== undefined ? !!saveData.has_api_key : (!!apiKey || jellyfinSettings.has_api_key),
      configured: saveData.configured !== undefined ? !!saveData.configured : (!!(saveData.url || url) && !!(saveData.has_api_key || apiKey || jellyfinSettings.has_api_key))
    };
    const keyEl = document.getElementById('jfApiKeyInput');
    if (keyEl) keyEl.value = '';
    updateJellyfinSettingsUI();

    const testUrl = apiUrl('/api/settings/jellyfin/test');
    const testRes = await fetch(testUrl, { method: 'POST' });
    const testData = await testRes.json().catch(() => ({}));
    if (!testRes.ok) {
      throw new Error(testData.error || ('Connection test failed (' + testRes.status + ' ' + testUrl + ')'));
    }
    const label = [testData.server_name || '', testData.version || ''].filter(Boolean).join(' ');
    const okText = label ? ('Connected: ' + label) : 'Connected to Jellyfin';
    if (msg) { msg.textContent = okText; msg.className = 'fl-settings-msg ok'; }
    showToast(okText);
  } catch (err) {
    const errText = err && err.message ? err.message : 'Connection failed';
    if (msg) { msg.textContent = errText; msg.className = 'fl-settings-msg err'; }
    showToast(errText, true);
  } finally {
    btn.disabled = false;
    btn.textContent = 'Save & Test';
  }
};

document.getElementById('settingsStagingEnabled').onchange = async (e) => {
  const next = !!e.target.checked;
  try {
    const res = await fetch(apiUrl('/api/settings/staging'), {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ temp_staging_enabled: next })
    });
    if (!res.ok) throw new Error('HTTP ' + res.status);
    const d = await res.json();
    tempStagingEnabled = !!d.temp_staging_enabled;
    e.target.checked = tempStagingEnabled;
    showToast(tempStagingEnabled ? 'Temp Staging enabled' : 'Temp Staging disabled');
  } catch (err) {
    e.target.checked = !!tempStagingEnabled;
    showToast('Failed to update Temp Staging', true);
  }
};
document.getElementById('closeSettingsBtn').onclick = () => document.getElementById('settingsModal').classList.remove('open');
document.getElementById('saveSettingsBtn').onclick = async () => {
  const en = document.getElementById('settingsTurtleEnabled').checked;
  const dlMB = parseFloat(document.getElementById('settingsDlMB').value || '0');
  const ulMB = parseFloat(document.getElementById('settingsUlMB').value || '0');
  const dlKBps = Math.max(0, Math.round((isNaN(dlMB) ? 0 : dlMB) * 1024));
  const ulKBps = Math.max(0, Math.round((isNaN(ulMB) ? 0 : ulMB) * 1024));
  if (await postTurtleSettings(en, dlKBps, ulKBps)) {
    document.getElementById('settingsModal').classList.remove('open');
    showToast('Bandwidth limits saved');
  }
};

function renderVolumeStrip() {
  const chip = document.getElementById('fsTempChip');
  if (chip) {
    if (nasTempC > 0) {
      chip.style.display = 'inline-flex';
      chip.className = 'temp-chip mono ' + (nasTempC > 68 ? 'hot' : (nasTempC >= 55 ? 'warm' : 'cool'));
      chip.textContent = nasTempC + '°C';
    } else {
      chip.style.display = 'none';
    }
  }
}

window.jumpToVolume = function(idx) {
  const v = nasVolumes[idx];
  if (!v) return;
  if (v.path) {
    loadFsDir(v.path);
    return;
  }
  if (!v.categories || !v.categories.length) return;
  const firstCat = v.categories[0];
  const rootPath = fsCategoriesMap[firstCat];
  if (rootPath) loadFsDir(rootPath);
};

let detailCurrent = null;
document.getElementById('closeDetailBtn').onclick = () => document.getElementById('detailModal').classList.remove('open');

window.openDetails = async function(hash) {
  const modal = document.getElementById('detailModal');
  document.getElementById('detailTitle').textContent = 'Loading...';
  document.getElementById('detailTrackers').innerHTML = '';
  modal.classList.add('open');
  try {
    const res = await fetch(apiUrl('/api/torrents/') + encodeURIComponent(hash) + '/details');
    if (!res.ok) throw new Error('HTTP ' + res.status);
    const d = await res.json();
    detailCurrent = d;
    document.getElementById('detailTitle').textContent = d.name || hash;
    const pct = Math.min(100, Math.max(0, d.progress || 0)).toFixed(1);
    const parts = [d.status, pct + '%'];
    if (d.download_speed > 0) parts.push('↓ ' + fmtSpeed(d.download_speed));
    if (d.upload_speed > 0) parts.push('↑ ' + fmtSpeed(d.upload_speed));
    if (d.eta_seconds > 0 && d.status !== 'Paused') parts.push(fmtEta(d.eta_seconds));
    document.getElementById('detailStatusLine').textContent = parts.join(' • ');
    document.getElementById('detailProgressFill').style.width = pct + '%';
    document.getElementById('detailPeers').textContent = (d.active_peers || 0) + ' / ' + (d.total_peers || 0);
    document.getElementById('detailSeeders').textContent = String(d.connected_seeders || 0);
    document.getElementById('detailRatio').textContent = fmtBytes(d.bytes_written_data || 0) + ' • ' + (d.share_ratio || 0).toFixed(2) + 'x';
    document.getElementById('detailPieces').textContent = (d.pieces_completed || 0) + ' / ' + (d.num_pieces || 0);
    document.getElementById('detailDestText').textContent = d.dest_path || '—';
    const seqOn = !!d.sequential;
    const seqBtn = document.getElementById('detailSeqBtn');
    const seqSw = document.getElementById('detailSeqSwitch');
    if (seqBtn) seqBtn.setAttribute('aria-checked', seqOn ? 'true' : 'false');
    if (seqSw) seqSw.classList.toggle('on', seqOn);
    document.getElementById('detailPrivateBadge').style.display = d.private ? 'inline-flex' : 'none';
    const trackers = d.trackers || [];
    document.getElementById('detailTrackers').innerHTML = trackers.length
      ? trackers.map(tr => '<div class="tracker-row">' + esc(tr) + '</div>').join('')
      : '<div class="tracker-row">No trackers reported</div>';
    const pBtn = document.getElementById('detailPauseBtn');
    pBtn.textContent = d.status === 'Paused' ? 'Resume' : 'Pause';
  } catch (e) {
    showToast('Failed to load torrent details', true);
    modal.classList.remove('open');
  }
};

document.getElementById('detailSeqBtn').onclick = async () => {
  if (!detailCurrent) return;
  const hash = detailCurrent.info_hash;
  const next = !detailCurrent.sequential;
  const seqBtn = document.getElementById('detailSeqBtn');
  const seqSw = document.getElementById('detailSeqSwitch');
  detailCurrent.sequential = next;
  if (seqBtn) seqBtn.setAttribute('aria-checked', next ? 'true' : 'false');
  if (seqSw) seqSw.classList.toggle('on', next);
  try {
    const res = await fetch(apiUrl('/api/torrents/' + encodeURIComponent(hash) + '/sequential'), {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ sequential: next })
    });
    if (!res.ok) throw new Error('HTTP ' + res.status);
    const d = await res.json();
    const confirmed = !!d.sequential;
    detailCurrent.sequential = confirmed;
    if (seqBtn) seqBtn.setAttribute('aria-checked', confirmed ? 'true' : 'false');
    if (seqSw) seqSw.classList.toggle('on', confirmed);
    const idx = allTorrents.findIndex(x => x.info_hash === hash);
    if (idx >= 0) {
      allTorrents[idx].sequential = confirmed;
      render();
    }
    showToast(confirmed ? 'Sequential mode enabled' : 'Sequential mode disabled');
  } catch (err) {
    detailCurrent.sequential = !next;
    if (seqBtn) seqBtn.setAttribute('aria-checked', !next ? 'true' : 'false');
    if (seqSw) seqSw.classList.toggle('on', !next);
    showToast('Failed to toggle sequential mode', true);
  }
};

document.getElementById('detailDestBtn').onclick = () => {
  if (!detailCurrent || !detailCurrent.dest_path) return;
  const d = detailCurrent;
  document.getElementById('detailModal').classList.remove('open');
  openFsBrowser({
    mode: 'BROWSE_ONLY',
    initialPath: d.dest_path,
    initialCategory: d.category || 'General'
  });
};
document.getElementById('detailFilesBtn').onclick = () => {
  if (!detailCurrent) return;
  const d = detailCurrent;
  document.getElementById('detailModal').classList.remove('open');
  window.openFiles(d.info_hash, d.name);
};
document.getElementById('detailPauseBtn').onclick = async () => {
  if (!detailCurrent) return;
  const isPaused = detailCurrent.status === 'Paused';
  await window.togglePause(detailCurrent.info_hash, isPaused);
  window.openDetails(detailCurrent.info_hash);
};
document.getElementById('detailDeleteBtn').onclick = () => {
  if (!detailCurrent) return;
  const d = detailCurrent;
  document.getElementById('detailModal').classList.remove('open');
  window.openDelete(d.info_hash, d.name);
};

/* Full-Window .torrent Drag-and-Drop */
let globalDragDepth = 0;
const globalDropOverlay = document.getElementById('globalDropOverlay');

window.addEventListener('dragenter', e => {
  if (!e.dataTransfer || !Array.from(e.dataTransfer.types || []).includes('Files')) return;
  globalDragDepth++;
  globalDropOverlay.classList.add('open');
});
window.addEventListener('dragover', e => {
  if (!e.dataTransfer || !Array.from(e.dataTransfer.types || []).includes('Files')) return;
  e.preventDefault();
});
window.addEventListener('dragleave', () => {
  if (globalDragDepth > 0) globalDragDepth--;
  if (globalDragDepth === 0) globalDropOverlay.classList.remove('open');
});
window.addEventListener('drop', async e => {
  globalDragDepth = 0;
  globalDropOverlay.classList.remove('open');
  if (!e.dataTransfer || !e.dataTransfer.files || !e.dataTransfer.files.length) return;
  if (e.target && e.target.closest && e.target.closest('#dropzone')) return;
  e.preventDefault();
  const file = e.dataTransfer.files[0];
  if (!file.name.toLowerCase().endsWith('.torrent')) {
    showToast('Please drop a .torrent file', true);
    return;
  }
  const destCopy = Object.assign({}, addDest);
  if (!destCopy.destPath && fsCategoriesMap[destCopy.category]) {
    destCopy.destPath = fsCategoriesMap[destCopy.category];
  }
  const inspectFd = new FormData();
  inspectFd.append('torrent', file, file.name);
  const iRes = await fetch(apiUrl('/api/torrents/inspect'), { method: 'POST', body: inspectFd });
  if (iRes.ok) {
    const info = await iRes.json();
    if ((info.file_count || 0) > 1) {
      openPreDownloadFilesModal({
        kind: 'torrent_file',
        title: info.name || file.name,
        fileObj: file,
        dest: destCopy,
        files: (info.files || []).map(f => ({ index: f.index, path: f.path, size: f.size, progress: 0, selected: true }))
      });
      return;
    }
  }
  const fd = new FormData();
  fd.append('category', destCopy.category || 'General');
  if (destCopy.destPath) fd.append('dest_path', destCopy.destPath);
  fd.append('torrent', file, file.name);
  const res = await fetch(apiUrl('/api/torrents/add'), { method: 'POST', body: fd });
  if (res.ok) {
    showToast('Started: ' + file.name);
    refresh();
  } else {
    showToast('Failed to add torrent', true);
  }
});

/* Cmd/Ctrl + K Command Palette */
let cmdkItems = [];
let cmdkActiveIdx = 0;

function openCmdPalette() {
  const modal = document.getElementById('cmdPalette');
  const inp = document.getElementById('cmdkInput');
  inp.value = '';
  cmdkActiveIdx = 0;
  renderCmdkList('');
  modal.classList.add('open');
  setTimeout(() => inp.focus(), 20);
}
function closeCmdPalette() {
  document.getElementById('cmdPalette').classList.remove('open');
}

function buildCmdkActions(query) {
  const q = (query || '').trim().toLowerCase();
  const actions = [
    {
      label: 'Toggle Turtle Mode (Currently ' + (turtleState.enabled ? 'ON' : 'OFF') + ')',
      sub: 'Bandwidth limit',
      run: () => document.getElementById('turtleBtn').click()
    },
    {
      label: 'Pause All Active Torrents',
      sub: 'Bulk action',
      run: async () => {
        const r = await fetch(apiUrl('/api/torrents/pause-all'), { method: 'POST' });
        const d = await r.json();
        showToast('Paused ' + (d.affected || 0) + ' torrent(s)');
        refresh();
      }
    },
    {
      label: 'Resume All Paused Torrents',
      sub: 'Bulk action',
      run: async () => {
        const r = await fetch(apiUrl('/api/torrents/resume-all'), { method: 'POST' });
        const d = await r.json();
        showToast('Resumed ' + (d.affected || 0) + ' torrent(s)');
        refresh();
      }
    },
    {
      label: 'Open NAS Explorer',
      sub: 'Browse folders',
      run: () => openFsBrowser({ mode: 'BROWSE_ONLY' })
    },
    {
      label: 'Add Torrent / Magnet',
      sub: 'Queue download',
      run: () => document.getElementById('openAddBtn').click()
    },
    {
      label: 'Open Settings',
      sub: 'Turtle caps & config',
      run: () => document.getElementById('openSettingsBtn').click()
    }
  ];

  Object.keys(fsCategoriesMap || {}).sort().forEach(cat => {
    actions.push({
      label: 'Browse ' + cat,
      sub: fsCategoriesMap[cat],
      run: () => openFsBrowser({ mode: 'BROWSE_ONLY', initialPath: fsCategoriesMap[cat], initialCategory: cat })
    });
  });

  (allTorrents || []).forEach(t => {
    actions.push({
      label: t.name || t.info_hash,
      sub: (t.status || '') + ' • ' + fmtBytes(t.total_bytes || 0),
      run: () => window.openDetails(t.info_hash)
    });
  });

  let filtered = q ? actions.filter(a => a.label.toLowerCase().includes(q) || a.sub.toLowerCase().includes(q)) : actions;
  if (q) {
    filtered = filtered.concat([{
      label: 'Search PirateBay for "' + query.trim() + '"',
      sub: 'Switch to PirateBay tab',
      run: () => {
        const tpbTab = document.querySelector('.oneui-tab[data-tab="tpb"]');
        if (tpbTab) tpbTab.click();
        const inp = document.getElementById('tpbSearchInput');
        if (inp) inp.value = query.trim();
        window.searchTpb();
      }
    }]);
  }
  return filtered.slice(0, 15);
}

function renderCmdkList(query) {
  cmdkItems = buildCmdkActions(query);
  if (cmdkActiveIdx >= cmdkItems.length) cmdkActiveIdx = Math.max(0, cmdkItems.length - 1);
  const list = document.getElementById('cmdkList');
  list.innerHTML = cmdkItems.map((it, idx) =>
    '<button type="button" class="cmdk-item ' + (idx === cmdkActiveIdx ? 'active' : '') + '" data-cmdk-idx="' + idx + '">' +
      '<span>' + esc(it.label) + '</span>' +
      '<span class="cmdk-sub mono">' + esc(it.sub) + '</span>' +
    '</button>'
  ).join('');
  list.querySelectorAll('.cmdk-item').forEach(btn => {
    btn.onclick = () => {
      const i = parseInt(btn.dataset.cmdkIdx, 10);
      closeCmdPalette();
      if (cmdkItems[i]) cmdkItems[i].run();
    };
  });
}

document.getElementById('cmdkBtn').onclick = openCmdPalette;
document.getElementById('cmdPalette').onclick = e => {
  if (e.target && e.target.id === 'cmdPalette') closeCmdPalette();
};
document.getElementById('cmdkInput').oninput = e => {
  cmdkActiveIdx = 0;
  renderCmdkList(e.target.value);
};
document.getElementById('cmdkInput').onkeydown = e => {
  if (e.key === 'ArrowDown') {
    e.preventDefault();
    if (cmdkItems.length) {
      cmdkActiveIdx = (cmdkActiveIdx + 1) % cmdkItems.length;
      renderCmdkList(e.target.value);
    }
  } else if (e.key === 'ArrowUp') {
    e.preventDefault();
    if (cmdkItems.length) {
      cmdkActiveIdx = (cmdkActiveIdx - 1 + cmdkItems.length) % cmdkItems.length;
      renderCmdkList(e.target.value);
    }
  } else if (e.key === 'Enter') {
    e.preventDefault();
    const item = cmdkItems[cmdkActiveIdx];
    closeCmdPalette();
    if (item) item.run();
  } else if (e.key === 'Escape') {
    e.preventDefault();
    closeCmdPalette();
  }
};

document.addEventListener('keydown', e => {
  if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
    e.preventDefault();
    const modal = document.getElementById('cmdPalette');
    if (modal.classList.contains('open')) closeCmdPalette();
    else openCmdPalette();
  } else if (e.key === 'Escape') {
    if (document.getElementById('cmdPalette').classList.contains('open')) closeCmdPalette();
    else if (document.getElementById('settingsModal').classList.contains('open')) document.getElementById('settingsModal').classList.remove('open');
    else if (document.getElementById('detailModal').classList.contains('open')) document.getElementById('detailModal').classList.remove('open');
    else if (document.getElementById('delModal').classList.contains('open')) document.getElementById('delModal').classList.remove('open');
    else if (document.getElementById('addModal').classList.contains('open')) document.getElementById('addModal').classList.remove('open');
  }
});

loadFsRoots();
renderSparkline();
refresh();
setInterval(refresh, 2500);
</script>
</body>
</html>`
