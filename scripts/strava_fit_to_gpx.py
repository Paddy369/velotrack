#!/usr/bin/env python3
"""
Convert Garmin/Strava .fit / .fit.gz activity files (or a full Strava export folder
with activities.csv) into GPX 1.1 files compatible with VeloTrack.

Zero third-party dependencies (Python 3 standard library only).

Examples:
  python3 scripts/strava_fit_to_gpx.py my-data/strava_data --out imported-gpx
  python3 scripts/strava_fit_to_gpx.py my-data/strava_data --type cycling --out imported-gpx
  python3 scripts/strava_fit_to_gpx.py my-data/strava_data --out imported-gpx --upload http://localhost:8080
"""

from __future__ import annotations

import argparse
import bisect
import csv
import gzip
import json
import re
import sqlite3
import struct
import sys
import urllib.error
import urllib.request
import uuid
from datetime import datetime, timezone
from pathlib import Path
from xml.sax.saxutils import escape

FIT_EPOCH_OFFSET = 631065600  # 1989-12-31T00:00:00Z
SEMICIRCLE_TO_DEG = 180.0 / (2**31)

# Base type number (lower 5 bits) -> (struct char, byte width, invalid sentinel)
BASE_TYPES: dict[int, tuple[str, int, int | None]] = {
    0: ("B", 1, 0xFF),          # enum
    1: ("b", 1, 0x7F),          # sint8
    2: ("B", 1, 0xFF),          # uint8
    3: ("h", 2, 0x7FFF),        # sint16
    4: ("H", 2, 0xFFFF),        # uint16
    5: ("i", 4, 0x7FFFFFFF),    # sint32
    6: ("I", 4, 0xFFFFFFFF),    # uint32
    7: ("s", 1, None),          # string
    8: ("f", 4, None),          # float32
    9: ("d", 8, None),          # float64
    10: ("B", 1, 0x00),         # uint8z
    11: ("H", 2, 0x0000),       # uint16z
    12: ("I", 4, 0x00000000),   # uint32z
    13: ("B", 1, None),         # byte
    14: ("q", 8, 0x7FFFFFFFFFFFFFFF),
    15: ("Q", 8, 0xFFFFFFFFFFFFFFFF),
    16: ("Q", 8, 0x0000000000000000),
}


def decode_fit_records(raw: bytes) -> list[dict]:
    """Parse global message 20 (record) messages from a FIT binary payload."""
    records: list[dict] = []
    pos = 0
    total = len(raw)

    while pos + 12 <= total:
        hdr_size = raw[pos]
        if hdr_size < 12 or pos + hdr_size > total:
            break
        if raw[pos + 8 : pos + 12] != b".FIT":
            break
        data_size = struct.unpack_from("<I", raw, pos + 4)[0]
        data_start = pos + hdr_size
        data_end = min(data_start + data_size, total)

        defs: dict[int, tuple[str, int, list[tuple[int, int, int]], int]] = {}
        last_timestamp = 0
        cursor = data_start

        while cursor < data_end:
            rec_hdr = raw[cursor]
            cursor += 1

            if rec_hdr & 0x80:
                # Compressed timestamp data message
                local_id = (rec_hdr >> 5) & 0x03
                time_offset = rec_hdr & 0x1F
                if local_id not in defs:
                    break
                if time_offset >= (last_timestamp & 0x1F):
                    last_timestamp = (last_timestamp & ~0x1F) + time_offset
                else:
                    last_timestamp = (last_timestamp & ~0x1F) + 0x20 + time_offset
                cursor, rec = _read_data_msg(raw, cursor, defs[local_id], last_timestamp)
                if rec is not None:
                    records.append(rec)
                continue

            local_id = rec_hdr & 0x0F
            is_def = (rec_hdr & 0x40) != 0
            has_dev = (rec_hdr & 0x20) != 0

            if is_def:
                if cursor + 5 > data_end:
                    break
                arch = raw[cursor + 1]
                endian = ">" if arch == 1 else "<"
                global_msg = struct.unpack_from(endian + "H", raw, cursor + 2)[0]
                num_fields = raw[cursor + 4]
                cursor += 5

                fields: list[tuple[int, int, int]] = []
                for _ in range(num_fields):
                    if cursor + 3 > data_end:
                        break
                    fnum, fsize, btype = raw[cursor], raw[cursor + 1], raw[cursor + 2] & 0x1F
                    fields.append((fnum, fsize, btype))
                    cursor += 3

                dev_bytes = 0
                if has_dev and cursor < data_end:
                    num_dev = raw[cursor]
                    cursor += 1
                    for _ in range(num_dev):
                        if cursor + 3 > data_end:
                            break
                        dev_bytes += raw[cursor + 1]
                        cursor += 3

                defs[local_id] = (endian, global_msg, fields, dev_bytes)
            else:
                if local_id not in defs:
                    break
                cursor, rec = _read_data_msg(raw, cursor, defs[local_id], last_timestamp)
                if rec is not None:
                    if "timestamp" in rec:
                        last_timestamp = rec["timestamp"]
                    records.append(rec)

        # Advance past 2-byte CRC in case of chained FIT file
        pos = data_end + 2

    return records


def _read_data_msg(
    raw: bytes,
    cursor: int,
    defn: tuple[str, int, list[tuple[int, int, int]], int],
    fallback_ts: int,
) -> tuple[int, dict | None]:
    endian, global_msg, fields, dev_bytes = defn
    want_fields = global_msg == 20  # FIT "record" message
    rec: dict = {}

    for fnum, fsize, btype in fields:
        if cursor + fsize > len(raw):
            return len(raw), None
        if want_fields and fnum in (0, 1, 2, 3, 4, 7, 78, 253):
            spec = BASE_TYPES.get(btype)
            if spec is not None:
                ch, width, invalid = spec
                if fsize == width and ch != "s":
                    val = struct.unpack_from(endian + ch, raw, cursor)[0]
                    if invalid is None or val != invalid:
                        if fnum == 253:
                            rec["timestamp"] = val
                        elif fnum == 0:
                            rec["lat"] = val * SEMICIRCLE_TO_DEG
                        elif fnum == 1:
                            rec["lon"] = val * SEMICIRCLE_TO_DEG
                        elif fnum == 2 and "ele" not in rec:
                            rec["ele"] = val / 5.0 - 500.0
                        elif fnum == 78:
                            rec["ele"] = val / 5.0 - 500.0
                        elif fnum == 3:
                            rec["hr"] = val
                        elif fnum == 4:
                            rec["cad"] = val
                        elif fnum == 7:
                            rec["power"] = val
        cursor += fsize

    cursor += dev_bytes
    if not want_fields:
        return cursor, None

    if "timestamp" not in rec and fallback_ts > 0:
        rec["timestamp"] = fallback_ts

    if "lat" in rec and "lon" in rec and "timestamp" in rec:
        if -90.0 <= rec["lat"] <= 90.0 and -180.0 <= rec["lon"] <= 180.0:
            return cursor, rec
    return cursor, None


def read_fit_bytes(path: Path) -> bytes:
    if path.suffix.lower() == ".gz":
        with gzip.open(path, "rb") as f:
            return f.read()
    return path.read_bytes()


def normalize_type(raw: str) -> str:
    s = raw.strip().lower()
    if any(k in s for k in ("ride", "cycl", "bik")):
        return "cycling"
    if "run" in s:
        return "running"
    if any(k in s for k in ("hik", "walk")):
        return "hiking"
    return "other"


def slugify(text: str) -> str:
    return re.sub(r"[^a-zA-Z0-9]+", "_", text.strip().lower()).strip("_") or "activity"


def write_gpx(out_path: Path, name: str, activity_type: str, creator: str, points: list[dict]) -> None:
    def fmt_ts(fit_ts: int) -> str:
        dt = datetime.fromtimestamp(fit_ts + FIT_EPOCH_OFFSET, tz=timezone.utc)
        return dt.strftime("%Y-%m-%dT%H:%M:%SZ")

    lines = [
        '<?xml version="1.0" encoding="UTF-8"?>',
        f'<gpx version="1.1" creator="{escape(creator)}"',
        '  xmlns="http://www.topografix.com/GPX/1/1"',
        '  xmlns:gpxtpx="http://www.garmin.com/xmlschemas/TrackPointExtension/v1">',
        "  <metadata>",
        f"    <name>{escape(name)}</name>",
        f"    <time>{fmt_ts(points[0]['timestamp'])}</time>",
        "  </metadata>",
        "  <trk>",
        f"    <name>{escape(name)}</name>",
        f"    <type>{escape(activity_type)}</type>",
        "    <trkseg>",
    ]

    for pt in points:
        lines.append(f'      <trkpt lat="{pt["lat"]:.6f}" lon="{pt["lon"]:.6f}">')
        if "ele" in pt and -500.0 < pt["ele"] < 9000.0:
            lines.append(f'        <ele>{pt["ele"]:.1f}</ele>')
        lines.append(f'        <time>{fmt_ts(pt["timestamp"])}</time>')
        if any(k in pt for k in ("hr", "cad", "power")):
            lines.append("        <extensions>")
            if "power" in pt and pt["power"] > 0:
                lines.append(f'          <power>{pt["power"]}</power>')
            if "hr" in pt or "cad" in pt:
                lines.append("          <gpxtpx:TrackPointExtension>")
                if "hr" in pt and pt["hr"] > 0:
                    lines.append(f'            <gpxtpx:hr>{pt["hr"]}</gpxtpx:hr>')
                if "cad" in pt:
                    lines.append(f'            <gpxtpx:cad>{pt["cad"]}</gpxtpx:cad>')
                lines.append("          </gpxtpx:TrackPointExtension>")
            lines.append("        </extensions>")
        lines.append("      </trkpt>")

    lines += ["    </trkseg>", "  </trk>", "</gpx>", ""]
    out_path.write_text("\n".join(lines), encoding="utf-8")


def resolve_bike_id(api_url: str, bike_selector: str) -> tuple[str, str]:
    """Resolve a bike ID from VeloTrack's Garage ('auto', bike name, or UUID)."""
    sel = bike_selector.strip()
    if not sel or sel.lower() == "none":
        return "", ""

    with urllib.request.urlopen(f"{api_url.rstrip('/')}/api/v1/bikes", timeout=15) as resp:
        data = json.loads(resp.read().decode("utf-8"))
    bikes = data.get("bikes") or []
    if not bikes:
        return "", ""

    if sel.lower() == "auto":
        if len(bikes) == 1:
            return bikes[0]["id"], bikes[0]["name"]
        print(
            f"Multiple bikes found in Garage ({', '.join(b['name'] for b in bikes)}). "
            "Pass --bike \"<name>\" to attach cycling rides to a specific bike.",
            file=sys.stderr,
        )
        return "", ""

    for b in bikes:
        if b["id"] == sel or sel.lower() in b["name"].lower():
            return b["id"], b["name"]

    print(f"No bike matching {sel!r} found in Garage; uploading rides without a bike.", file=sys.stderr)
    return "", ""


def upload_to_velotrack(
    api_url: str, gpx_path: Path, title: str, activity_type: str, desc: str, bike_id: str = ""
) -> None:
    boundary = f"----VeloTrack{uuid.uuid4().hex}"
    parts: list[bytes] = []

    def add_field(k: str, v: str) -> None:
        if not v:
            return
        parts.append(
            f"--{boundary}\r\n"
            f'Content-Disposition: form-data; name="{k}"\r\n\r\n'
            f"{v}\r\n".encode("utf-8")
        )

    add_field("title", title)
    add_field("activity_type", activity_type)
    add_field("description", desc)
    if bike_id and activity_type == "cycling":
        add_field("bike_id", bike_id)

    parts.append(
        (
            f"--{boundary}\r\n"
            f'Content-Disposition: form-data; name="file"; filename="{gpx_path.name}"\r\n'
            f"Content-Type: application/gpx+xml\r\n\r\n"
        ).encode("utf-8")
        + gpx_path.read_bytes()
        + b"\r\n"
    )
    parts.append(f"--{boundary}--\r\n".encode("utf-8"))
    body = b"".join(parts)

    req = urllib.request.Request(
        f"{api_url.rstrip('/')}/api/v1/rides",
        data=body,
        method="POST",
        headers={"Content-Type": f"multipart/form-data; boundary={boundary}"},
    )
    with urllib.request.urlopen(req, timeout=30) as resp:
        if resp.status not in (200, 201):
            raise RuntimeError(f"HTTP {resp.status}")


def collect_inputs(src: Path) -> list[dict]:
    if src.is_file():
        return [{"path": src, "name": src.stem.replace(".fit", ""), "type": "cycling", "desc": ""}]

    csv_path = src / "activities.csv"
    items: list[dict] = []
    if csv_path.exists():
        with csv_path.open(newline="", encoding="utf-8") as f:
            for row in csv.DictReader(f):
                rel = (row.get("Filename") or "").strip()
                if not rel:
                    continue
                fp = src / rel
                if not fp.exists():
                    continue
                items.append(
                    {
                        "path": fp,
                        "name": (row.get("Activity Name") or "").strip() or fp.stem,
                        "type": normalize_type(row.get("Activity Type") or "other"),
                        "desc": (row.get("Activity Description") or "").strip(),
                    }
                )
        return items

    for fp in sorted(src.rglob("*.fit*")):
        if fp.is_file():
            items.append({"path": fp, "name": fp.stem.replace(".fit", ""), "type": "cycling", "desc": ""})
    return items


def load_health_connect_hr(db_path: Path, start_unix: int, end_unix: int) -> tuple[list[int], list[int]]:
    """Load heart rate samples (epoch_ms, bpm) from Health Connect SQLite for a time window."""
    conn = sqlite3.connect(str(db_path))
    try:
        rows = conn.execute(
            "SELECT epoch_millis, beats_per_minute FROM heart_rate_record_series_table "
            "WHERE epoch_millis BETWEEN ? AND ? ORDER BY epoch_millis ASC",
            ((start_unix - 10) * 1000, (end_unix + 10) * 1000),
        ).fetchall()
    except sqlite3.Error:
        return [], []
    finally:
        conn.close()

    times = [int(r[0]) for r in rows if r[0] is not None and r[1] is not None]
    bpms = [int(r[1]) for r in rows if r[0] is not None and r[1] is not None]
    return times, bpms


def merge_hr_samples(points: list[dict], hr_times_ms: list[int], hr_bpms: list[int], max_gap_ms: int = 10_000) -> int:
    if not hr_times_ms:
        return 0
    matched = 0
    for pt in points:
        if "hr" in pt and pt["hr"] > 0:
            continue
        target_ms = (pt["timestamp"] + FIT_EPOCH_OFFSET) * 1000
        idx = bisect.bisect_left(hr_times_ms, target_ms)
        best_bpm = None
        best_gap = max_gap_ms + 1
        for cand in (idx - 1, idx):
            if 0 <= cand < len(hr_times_ms):
                gap = abs(hr_times_ms[cand] - target_ms)
                if gap < best_gap:
                    best_gap = gap
                    best_bpm = hr_bpms[cand]
        if best_bpm is not None and best_bpm > 0:
            pt["hr"] = best_bpm
            matched += 1
    return matched


def main() -> None:
    parser = argparse.ArgumentParser(description="Convert Strava/Garmin .fit(.gz) exports to GPX 1.1.")
    parser.add_argument("source", type=Path, help="Strava export folder or single .fit / .fit.gz file")
    parser.add_argument("--out", type=Path, default=Path("imported-gpx"), help="Output directory for GPX files")
    parser.add_argument("--health-db", type=Path, help="Optional Health Connect .db to merge 1-second heart rate samples")
    parser.add_argument("--type", choices=["cycling", "running", "hiking", "other"], help="Filter by activity type")
    parser.add_argument("--upload", metavar="API_URL", help="Upload converted GPX files directly to VeloTrack")
    parser.add_argument(
        "--bike",
        default="auto",
        help="Bike name, UUID, 'auto' (default: attach cycling rides if 1 bike in Garage), or 'none'",
    )
    args = parser.parse_args()

    items = collect_inputs(args.source)
    args.out.mkdir(parents=True, exist_ok=True)

    bike_id, bike_name = "", ""
    if args.upload:
        try:
            bike_id, bike_name = resolve_bike_id(args.upload, args.bike)
            if bike_id:
                print(f"Attaching cycling activities to bike: {bike_name} ({bike_id})")
        except urllib.error.URLError as exc:
            print(f"Warning: could not fetch bikes from {args.upload}: {exc}", file=sys.stderr)

    exported = 0
    skipped_no_gps = 0
    for item in items:
        if args.type and item["type"] != args.type:
            continue

        fp: Path = item["path"]
        raw = read_fit_bytes(fp)
        points = decode_fit_records(raw)
        if len(points) < 2:
            skipped_no_gps += 1
            continue

        if args.health_db and args.health_db.exists():
            start_unix = points[0]["timestamp"] + FIT_EPOCH_OFFSET
            end_unix = points[-1]["timestamp"] + FIT_EPOCH_OFFSET
            hr_t, hr_v = load_health_connect_hr(args.health_db, start_unix, end_unix)
            merge_hr_samples(points, hr_t, hr_v)

        dt_start = datetime.fromtimestamp(points[0]["timestamp"] + FIT_EPOCH_OFFSET, tz=timezone.utc)
        out_name = f"{dt_start.strftime('%Y-%m-%d_%H%M')}_{item['type']}_{slugify(item['name'])}.gpx"
        out_path = args.out / out_name

        write_gpx(out_path, item["name"], item["type"], "OnePlus Watch 2 (Strava FIT + Health Connect)", points)
        exported += 1
        has_ele = any("ele" in p for p in points)
        hr_pts = sum(1 for p in points if p.get("hr", 0) > 0)
        print(
            f"Exported {out_path.name:52s} | {item['type']:7s} | "
            f"{len(points):5d} pts | ele={'yes' if has_ele else 'no ':3s} | hr={hr_pts:5d}"
        )

        if args.upload:
            try:
                upload_to_velotrack(args.upload, out_path, item["name"], item["type"], item["desc"], bike_id)
                attached = f" [bike: {bike_name}]" if bike_id and item["type"] == "cycling" else ""
                print(f"  -> uploaded to {args.upload}{attached}")
            except (urllib.error.URLError, RuntimeError) as exc:
                print(f"  -> upload failed: {exc}", file=sys.stderr)

    print(f"\nDone: converted {exported} GPS track(s) to {args.out}/ ({skipped_no_gps} indoor/no-GPS activities skipped)")


if __name__ == "__main__":
    main()
