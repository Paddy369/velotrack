#!/usr/bin/env bash
set -euo pipefail

API_URL="${API_URL:-http://localhost:8080}"
MODE="${1:-demo}"

python3 - "${API_URL}" "${MODE}" <<'EOF'
import json
import sys
import urllib.error
import urllib.request

api_url = sys.argv[1].rstrip("/")
mode = sys.argv[2]
delete_all = mode == "--all"
rides_only = mode == "--rides-only"

DEMO_RIDE_TITLES = {
    "Isar South Home Loop (Baseline)",
    "Isar South Home Loop (November PR)",
    "Kesselberg Pass & Walchensee Climb",
    "Perlacher Forst Gravel Loop",
    "English Garden Tempo Run",
    "Wallberg Ridge Trail Hike",
}

DEMO_BIKE_NAMES = {
    "Canyon Endurace CF 7",
    "Cube Nuroad C:62",
}


def api_get(path: str) -> dict:
    with urllib.request.urlopen(f"{api_url}{path}", timeout=15) as resp:
        return json.loads(resp.read().decode("utf-8"))


def api_delete(path: str) -> None:
    req = urllib.request.Request(f"{api_url}{path}", method="DELETE")
    with urllib.request.urlopen(req, timeout=15):
        pass


try:
    api_get("/healthz")
except urllib.error.URLError as exc:
    sys.exit(f"Core API is not reachable at {api_url}: {exc}")

rides = api_get("/api/v1/rides?limit=200").get("rides") or []
removed_rides = 0
for r in rides:
    if delete_all or rides_only or r.get("title") in DEMO_RIDE_TITLES:
        api_delete(f"/api/v1/rides/{r['id']}")
        print(f"Removed ride: {r.get('title')} ({r['id']})")
        removed_rides += 1

removed_bikes = 0
if not rides_only:
    bikes = api_get("/api/v1/bikes").get("bikes") or []
    for b in bikes:
        if delete_all or b.get("name") in DEMO_BIKE_NAMES:
            api_delete(f"/api/v1/bikes/{b['id']}")
            print(f"Removed bike: {b.get('name')} ({b['id']})")
            removed_bikes += 1

scope = "all" if (delete_all or rides_only) else "demo"
print(f"\nDone: removed {removed_rides} {scope} ride(s) and {removed_bikes} bike(s).")
EOF
