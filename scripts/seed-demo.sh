#!/usr/bin/env bash
set -euo pipefail

API_URL="${API_URL:-http://localhost:8080}"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
DEMO_DIR="${SCRIPT_DIR}/../demo-data"

echo "Checking Core API at ${API_URL}..."
curl -sf "${API_URL}/healthz" >/dev/null || {
  echo "Core API is not reachable at ${API_URL}. Start it with: docker compose up"
  exit 1
}

extract_id() {
  grep -o '"id":"[^"]*"' | head -n1 | cut -d'"' -f4
}

echo "Creating demo bikes in Garage..."
ROAD_BIKE_ID=$(curl -sf -X POST "${API_URL}/api/v1/bikes" \
  -H "Content-Type: application/json" \
  -d '{"name":"Canyon Endurace CF 7","brand":"Canyon","model":"Endurace CF 7","bike_type":"road","weight_kg":8.2}' \
  | extract_id)

GRAVEL_BIKE_ID=$(curl -sf -X POST "${API_URL}/api/v1/bikes" \
  -H "Content-Type: application/json" \
  -d '{"name":"Cube Nuroad C:62","brand":"Cube","model":"Nuroad C:62 Pro","bike_type":"gravel","weight_kg":9.1}' \
  | extract_id)

echo "  Road bike:   ${ROAD_BIKE_ID}"
echo "  Gravel bike: ${GRAVEL_BIKE_ID}"

upload() {
  local file="$1"
  local desc="$2"
  local bike_id="${3:-}"
  echo "Uploading $(basename "${file}")..."
  if [[ -n "${bike_id}" ]]; then
    curl -sf -X POST "${API_URL}/api/v1/rides" \
      -F "file=@${file}" \
      -F "description=${desc}" \
      -F "bike_id=${bike_id}" >/dev/null
  else
    curl -sf -X POST "${API_URL}/api/v1/rides" \
      -F "file=@${file}" \
      -F "description=${desc}" >/dev/null
  fi
}

upload "${DEMO_DIR}/01_isar_home_loop_baseline.gpx" \
  "Steady Z2/Z3 morning spin with a 1-minute stop at Pullach crossing." \
  "${ROAD_BIKE_ID}"

upload "${DEMO_DIR}/02_isar_home_loop_pr.gpx" \
  "Threshold effort on the same Isar home loop — compare against the October baseline." \
  "${ROAD_BIKE_ID}"

upload "${DEMO_DIR}/03_kesselberg_alps_climb.gpx" \
  "Kesselberg Pass climb up to Walchensee with coffee stop at the summit and fast descent." \
  "${ROAD_BIKE_ID}"

upload "${DEMO_DIR}/04_perlacher_forst_gravel.gpx" \
  "Recorded on OnePlus Watch 2 (Wear OS) with optical HR only, sharing the Isar south corridor." \
  "${GRAVEL_BIKE_ID}"

upload "${DEMO_DIR}/05_english_garden_run.gpx" \
  "Sunday tempo run through the English Garden recorded on OnePlus Watch 2."

upload "${DEMO_DIR}/06_wallberg_ridge_hike.gpx" \
  "Steep ridge trail hike above Tegernsee with a 5-minute summit break."

echo ""
echo "Demo dataset loaded! Open http://localhost:3080 (or Jaeger at http://localhost:16686)."
