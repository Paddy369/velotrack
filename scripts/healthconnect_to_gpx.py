#!/usr/bin/env python3
"""
Inspect and convert an Android Health Connect export (.db or .zip) into GPX 1.1
files compatible with VeloTrack (including OnePlus Watch / OHealth exports).

Examples:
  python3 scripts/healthconnect_to_gpx.py path/to/health_connect_export.db --inspect
  python3 scripts/healthconnect_to_gpx.py path/to/health_connect_export.db --out imported-gpx
  python3 scripts/healthconnect_to_gpx.py path/to/health_connect_export.db --upload http://localhost:8080
"""

from __future__ import annotations

import argparse
import bisect
import os
import re
import sqlite3
import sys
import tempfile
import urllib.error
import urllib.request
import uuid
import zipfile
from datetime import datetime, timezone
from pathlib import Path
from xml.sax.saxutils import escape

# Android Framework android.health.connect.datatypes.ExerciseSessionType values
# stored in Health Connect's internal SQLite export.
FRAMEWORK_EXERCISE_TYPES: dict[int, tuple[str, str]] = {
    0: ("Other Workout", "other"),
    4: ("Cycling", "cycling"),
    5: ("Stationary Cycling", "cycling"),
    21: ("Hiking", "hiking"),
    33: ("Running", "running"),
    34: ("Treadmill Running", "running"),
    53: ("Walking", "hiking"),
    # Common additional types
    1: ("Badminton", "other"),
    10: ("Elliptical", "other"),
    26: ("Paddling", "other"),
    31: ("Rowing", "other"),
    36: ("Skiing", "other"),
    38: ("Snowboarding", "other"),
    41: ("Strength Training", "other"),
    44: ("Swimming (Open Water)", "other"),
    45: ("Swimming (Pool)", "other"),
}


def open_db(input_path: Path) -> tuple[sqlite3.Connection, Path | None]:
    if input_path.suffix.lower() == ".zip":
        with zipfile.ZipFile(input_path, "r") as zf:
            db_members = [n for n in zf.namelist() if n.endswith(".db")]
            if not db_members:
                raise SystemExit(f"No .db file found inside {input_path}")
            tmp = tempfile.NamedTemporaryFile(suffix=".db", delete=False)
            tmp.write(zf.read(db_members[0]))
            tmp.close()
            return sqlite3.connect(tmp.name), Path(tmp.name)
    return sqlite3.connect(str(input_path)), None


def list_tables(conn: sqlite3.Connection) -> set[str]:
    rows = conn.execute("SELECT name FROM sqlite_master WHERE type='table'").fetchall()
    return {r[0] for r in rows}


def table_columns(conn: sqlite3.Connection, table: str) -> list[str]:
    return [r[1] for r in conn.execute(f'PRAGMA table_info("{table}")').fetchall()]


def pick_col(cols: list[str], candidates: list[str]) -> str | None:
    lower_map = {c.lower(): c for c in cols}
    for cand in candidates:
        if cand.lower() in lower_map:
            return lower_map[cand.lower()]
    return None


def to_epoch_ms(val: int | float | None) -> int:
    if val is None:
        return 0
    v = int(val)
    return v if v > 10_000_000_000 else v * 1000


def fmt_iso_utc(epoch_ms: int) -> str:
    dt = datetime.fromtimestamp(epoch_ms / 1000.0, tz=timezone.utc)
    return dt.strftime("%Y-%m-%dT%H:%M:%SZ")


def fmt_local_date(epoch_ms: int) -> str:
    dt = datetime.fromtimestamp(epoch_ms / 1000.0, tz=timezone.utc)
    return dt.strftime("%Y-%m-%d %H:%M UTC")


def slugify(text: str) -> str:
    s = re.sub(r"[^a-zA-Z0-9]+", "_", text.strip().lower()).strip("_")
    return s or "activity"


def load_lookup(conn: sqlite3.Connection, tables: set[str], table: str, key_cands: list[str], val_cands: list[str]) -> dict[int, str]:
    if table not in tables:
        return {}
    cols = table_columns(conn, table)
    k = pick_col(cols, key_cands)
    v = pick_col(cols, val_cands)
    if not k or not v:
        return {}
    out: dict[int, str] = {}
    for row in conn.execute(f'SELECT "{k}", "{v}" FROM "{table}"'):
        if row[0] is not None and row[1]:
            out[int(row[0])] = str(row[1])
    return out


def load_series(
    conn: sqlite3.Connection,
    tables: set[str],
    table_candidates: list[str],
    time_candidates: list[str],
    val_candidates: list[str],
    start_ms: int,
    end_ms: int,
) -> tuple[list[int], list[float]]:
    target = next((t for t in table_candidates if t in tables), None)
    if not target:
        return [], []
    cols = table_columns(conn, target)
    tcol = pick_col(cols, time_candidates)
    vcol = pick_col(cols, val_candidates)
    if not tcol or not vcol:
        return [], []

    rows = conn.execute(
        f'SELECT "{tcol}", "{vcol}" FROM "{target}" WHERE "{tcol}" BETWEEN ? AND ? ORDER BY "{tcol}" ASC',
        (start_ms - 10_000, end_ms + 10_000),
    ).fetchall()
    times = [to_epoch_ms(r[0]) for r in rows if r[0] is not None and r[1] is not None]
    vals = [float(r[1]) for r in rows if r[0] is not None and r[1] is not None]
    return times, vals


def nearest_value(times: list[int], vals: list[float], target_ms: int, max_gap_ms: int = 10_000) -> float | None:
    if not times:
        return None
    idx = bisect.bisect_left(times, target_ms)
    best_val = None
    best_gap = max_gap_ms + 1
    for cand in (idx - 1, idx):
        if 0 <= cand < len(times):
            gap = abs(times[cand] - target_ms)
            if gap < best_gap:
                best_gap = gap
                best_val = vals[cand]
    return best_val if best_gap <= max_gap_ms else None


def inspect_database(conn: sqlite3.Connection, tables: set[str]) -> None:
    print("=== Non-empty tables ===")
    for t in sorted(tables):
        try:
            cnt = conn.execute(f'SELECT COUNT(*) FROM "{t}"').fetchone()[0]
        except sqlite3.Error:
            continue
        if cnt > 0:
            print(f"  {t}: {cnt} rows")

    session_table = next((t for t in ["exercise_session_record_table"] if t in tables), None)
    route_table = next((t for t in ["exercise_route_table", "exercise_route_record_table"] if t in tables), None)
    if not session_table:
        print("\nNo exercise_session_record_table found in this database.")
        return

    sessions = fetch_sessions(conn, tables, session_table, route_table)
    print(f"\n=== Exercise sessions ({len(sessions)} found) ===")
    if not sessions:
        return

    with_routes = sum(1 for s in sessions if s["route_points"] >= 2)
    print(f"Sessions with GPS routes: {with_routes}/{len(sessions)}\n")
    for s in sessions:
        dur_min = max(0, (s["end_ms"] - s["start_ms"]) // 60000)
        print(
            f"  [id={s['id']}] {fmt_local_date(s['start_ms'])} | "
            f"{s['type_label']} (code={s['type_code']} -> {s['activity_type']}) | "
            f"{dur_min} min | {s['route_points']} GPS pts | "
            f"title={s['title']!r} | src={s['creator']}"
        )

    if with_routes == 0:
        print(
            "\nNote: No GPS route points were found in exercise_route_table.\n"
            "In OHealth / Health Connect, verify that 'Exercise routes' write permission is enabled,\n"
            "or sync OHealth -> Strava and export GPX from Strava for older rides."
        )


def fetch_sessions(
    conn: sqlite3.Connection,
    tables: set[str],
    session_table: str,
    route_table: str | None,
) -> list[dict]:
    cols = table_columns(conn, session_table)
    id_col = pick_col(cols, ["row_id", "id", "uuid"])
    start_col = pick_col(cols, ["start_time", "start_epoch_millis"])
    end_col = pick_col(cols, ["end_time", "end_epoch_millis"])
    type_col = pick_col(cols, ["exercise_type"])
    title_col = pick_col(cols, ["title"])
    notes_col = pick_col(cols, ["notes"])
    app_col = pick_col(cols, ["app_info_id"])
    dev_col = pick_col(cols, ["device_info_id"])

    if not id_col or not start_col or not end_col:
        raise SystemExit(f"Unexpected columns in {session_table}: {cols}")

    app_map = load_lookup(conn, tables, "application_info_table", ["row_id", "id"], ["app_name", "package_name"])
    dev_map = load_lookup(conn, tables, "device_info_table", ["row_id", "id"], ["model", "manufacturer"])

    route_counts: dict[str, int] = {}
    if route_table:
        rcols = table_columns(conn, route_table)
        fk_col = pick_col(rcols, ["parent_key", "exercise_session_id", "session_id"])
        if fk_col:
            for fk, cnt in conn.execute(f'SELECT "{fk_col}", COUNT(*) FROM "{route_table}" GROUP BY "{fk_col}"'):
                route_counts[str(fk)] = cnt

    select_parts = [
        f'"{id_col}"',
        f'"{start_col}"',
        f'"{end_col}"',
        f'"{type_col}"' if type_col else "0",
        f'"{title_col}"' if title_col else "NULL",
        f'"{notes_col}"' if notes_col else "NULL",
        f'"{app_col}"' if app_col else "NULL",
        f'"{dev_col}"' if dev_col else "NULL",
    ]
    sql = f'SELECT {", ".join(select_parts)} FROM "{session_table}" ORDER BY "{start_col}" ASC'

    sessions: list[dict] = []
    for row in conn.execute(sql).fetchall():
        sid, st, en, etype, title, notes, app_id, dev_id = row
        code = int(etype) if etype is not None else 0
        label, act_type = FRAMEWORK_EXERCISE_TYPES.get(code, (f"Workout #{code}", "other"))
        dev = dev_map.get(int(dev_id)) if dev_id is not None else None
        app = app_map.get(int(app_id)) if app_id is not None else None
        creator = " / ".join(x for x in (dev, app) if x) or "Health Connect (Wear OS)"
        sessions.append(
            {
                "id": sid,
                "start_ms": to_epoch_ms(st),
                "end_ms": to_epoch_ms(en),
                "type_code": code,
                "type_label": label,
                "activity_type": act_type,
                "title": (title or "").strip(),
                "notes": (notes or "").strip(),
                "creator": creator,
                "route_points": route_counts.get(str(sid), 0),
            }
        )
    return sessions


def export_session_gpx(
    conn: sqlite3.Connection,
    tables: set[str],
    route_table: str,
    session: dict,
    out_dir: Path,
) -> Path | None:
    rcols = table_columns(conn, route_table)
    fk_col = pick_col(rcols, ["parent_key", "exercise_session_id", "session_id"])
    t_col = pick_col(rcols, ["timestamp_millis", "epoch_millis", "time", "timestamp"])
    lat_col = pick_col(rcols, ["latitude", "lat"])
    lon_col = pick_col(rcols, ["longitude", "lon", "lng"])
    alt_col = pick_col(rcols, ["altitude", "elevation"])

    if not all((fk_col, t_col, lat_col, lon_col)):
        raise SystemExit(f"Unexpected columns in {route_table}: {rcols}")

    alt_expr = f'"{alt_col}"' if alt_col else "NULL"
    rows = conn.execute(
        f'SELECT "{t_col}", "{lat_col}", "{lon_col}", {alt_expr} '
        f'FROM "{route_table}" WHERE "{fk_col}" = ? ORDER BY "{t_col}" ASC',
        (session["id"],),
    ).fetchall()

    points = [
        (to_epoch_ms(r[0]), float(r[1]), float(r[2]), float(r[3]) if r[3] is not None else None)
        for r in rows
        if r[0] is not None and r[1] is not None and r[2] is not None
    ]
    if len(points) < 2:
        return None

    hr_t, hr_v = load_series(
        conn,
        tables,
        ["heart_rate_record_series_table"],
        ["epoch_millis", "time"],
        ["beats_per_minute", "bpm"],
        session["start_ms"],
        session["end_ms"],
    )
    cad_t, cad_v = load_series(
        conn,
        tables,
        ["cycling_pedaling_cadence_record_series_table"],
        ["epoch_millis", "time"],
        ["rpm", "revolutions_per_minute"],
        session["start_ms"],
        session["end_ms"],
    )
    pwr_t, pwr_v = load_series(
        conn,
        tables,
        ["power_record_series_table"],
        ["epoch_millis", "time"],
        ["power", "watts"],
        session["start_ms"],
        session["end_ms"],
    )

    dt_start = datetime.fromtimestamp(session["start_ms"] / 1000.0, tz=timezone.utc)
    date_prefix = dt_start.strftime("%Y-%m-%d_%H%M")
    name = session["title"] or f"{session['type_label']} {dt_start.strftime('%Y-%m-%d')}"
    filename = f"{date_prefix}_{slugify(session['activity_type'])}_{session['id']}.gpx"
    out_path = out_dir / filename

    lines = [
        '<?xml version="1.0" encoding="UTF-8"?>',
        f'<gpx version="1.1" creator="{escape(session["creator"])}"',
        '  xmlns="http://www.topografix.com/GPX/1/1"',
        '  xmlns:gpxtpx="http://www.garmin.com/xmlschemas/TrackPointExtension/v1">',
        "  <metadata>",
        f"    <name>{escape(name)}</name>",
        f"    <time>{fmt_iso_utc(points[0][0])}</time>",
        "  </metadata>",
        "  <trk>",
        f"    <name>{escape(name)}</name>",
        f"    <type>{escape(session['activity_type'])}</type>",
        "    <trkseg>",
    ]

    for ts_ms, lat, lon, alt in points:
        hr = nearest_value(hr_t, hr_v, ts_ms)
        cad = nearest_value(cad_t, cad_v, ts_ms)
        pwr = nearest_value(pwr_t, pwr_v, ts_ms)

        lines.append(f'      <trkpt lat="{lat:.6f}" lon="{lon:.6f}">')
        if alt is not None and -500.0 < alt < 9000.0:
            lines.append(f"        <ele>{alt:.1f}</ele>")
        lines.append(f"        <time>{fmt_iso_utc(ts_ms)}</time>")

        if hr is not None or cad is not None or pwr is not None:
            lines.append("        <extensions>")
            if pwr is not None and pwr > 0:
                lines.append(f"          <power>{int(round(pwr))}</power>")
            if hr is not None or cad is not None:
                lines.append("          <gpxtpx:TrackPointExtension>")
                if hr is not None and hr > 0:
                    lines.append(f"            <gpxtpx:hr>{int(round(hr))}</gpxtpx:hr>")
                if cad is not None and cad >= 0:
                    lines.append(f"            <gpxtpx:cad>{int(round(cad))}</gpxtpx:cad>")
                lines.append("          </gpxtpx:TrackPointExtension>")
            lines.append("        </extensions>")
        lines.append("      </trkpt>")

    lines += ["    </trkseg>", "  </trk>", "</gpx>", ""]
    out_path.write_text("\n".join(lines), encoding="utf-8")
    return out_path


def upload_to_velotrack(api_url: str, gpx_path: Path, title: str, activity_type: str, notes: str) -> None:
    boundary = f"----VeloTrack{uuid.uuid4().hex}"
    parts: list[bytes] = []

    def add_field(name: str, value: str) -> None:
        if not value:
            return
        parts.append(
            f"--{boundary}\r\n"
            f'Content-Disposition: form-data; name="{name}"\r\n\r\n'
            f"{value}\r\n".encode("utf-8")
        )

    add_field("title", title)
    add_field("activity_type", activity_type)
    add_field("description", notes)

    gpx_bytes = gpx_path.read_bytes()
    parts.append(
        (
            f"--{boundary}\r\n"
            f'Content-Disposition: form-data; name="file"; filename="{gpx_path.name}"\r\n'
            f"Content-Type: application/gpx+xml\r\n\r\n"
        ).encode("utf-8")
        + gpx_bytes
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


def main() -> None:
    parser = argparse.ArgumentParser(description="Convert Android Health Connect SQLite export to GPX files.")
    parser.add_argument("db_path", type=Path, help="Path to health_connect_export.db or Health Connect .zip")
    parser.add_argument("--inspect", action="store_true", help="Inspect tables and sessions without exporting files")
    parser.add_argument("--out", type=Path, default=Path("imported-gpx"), help="Output directory for GPX files")
    parser.add_argument("--type", choices=["cycling", "running", "hiking", "other"], help="Only export one activity type")
    parser.add_argument("--upload", metavar="API_URL", help="Upload exported GPX files directly to VeloTrack (e.g. http://localhost:8080)")
    args = parser.parse_args()

    if not args.db_path.exists():
        raise SystemExit(f"File not found: {args.db_path}")

    conn, tmp_path = open_db(args.db_path)
    try:
        tables = list_tables(conn)
        if args.inspect:
            inspect_database(conn, tables)
            return

        session_table = next((t for t in ["exercise_session_record_table"] if t in tables), None)
        route_table = next((t for t in ["exercise_route_table", "exercise_route_record_table"] if t in tables), None)
        if not session_table or not route_table:
            inspect_database(conn, tables)
            raise SystemExit("\nRequired exercise_session_record_table / exercise_route_table not found.")

        sessions = fetch_sessions(conn, tables, session_table, route_table)
        args.out.mkdir(parents=True, exist_ok=True)

        exported = 0
        for s in sessions:
            if args.type and s["activity_type"] != args.type:
                continue
            if s["route_points"] < 2:
                continue

            gpx_path = export_session_gpx(conn, tables, route_table, s, args.out)
            if not gpx_path:
                continue
            exported += 1
            print(f"Exported {gpx_path} ({s['activity_type']}, {s['route_points']} pts)")

            if args.upload:
                try:
                    upload_to_velotrack(args.upload, gpx_path, s["title"], s["activity_type"], s["notes"])
                    print(f"  -> uploaded to {args.upload}")
                except (urllib.error.URLError, RuntimeError) as exc:
                    print(f"  -> upload failed: {exc}", file=sys.stderr)

        print(f"\nDone: exported {exported} GPX track(s) to {args.out}/")
        if exported == 0:
            print("Run with --inspect to see all sessions and whether GPS routes were included in the export.")
    finally:
        conn.close()
        if tmp_path and tmp_path.exists():
            os.unlink(tmp_path)


if __name__ == "__main__":
    main()
