# VeloTrack — Project Guide

VeloTrack is a self-hosted GPX activity and cycling analyzer built as a full-stack Go + Vue 3 application. It ingests `.gpx` tracks from bike computers (Garmin, Wahoo, Komoot, Strava) and Wear OS smartwatches (OnePlus Watch 2 via OHealth / Strava FIT + Health Connect), stores raw uploads in S3-compatible object storage, computes track metrics in a stateless gRPC worker, and renders interactive maps and training charts in the browser.

---

## 1. Using the Application

### Starting the Stack

```bash
docker compose up --build
```

Services exposed locally:

| Service | URL | Notes |
| --- | --- | --- |
| Web UI (Vue 3 / Nginx) | `http://localhost:3080` | Override port with `WEB_PORT=xxxx` |
| Core REST API (Go) | `http://localhost:8080` | Health endpoint at `/healthz` |
| Telemetry gRPC (Go) | `localhost:50051` | Reflection & gRPC health enabled |
| MinIO S3 / Console | `http://localhost:9000` / `:9001` | Credentials: `velotrack` / `velotrack123` |
| Jaeger Tracing UI | `http://localhost:16686` | Receives OTLP gRPC on `:4317` |
| PostgreSQL 16 | `localhost:5432` | DB/user/pass: `velotrack` |

### Core Workflows

- **Activities Dashboard (`/`)**: Shows aggregate distance, elevation gain, and moving time across activities. Filter by title search, activity type (`cycling`, `running`, `hiking`), or minimum distance. Use **Upload GPX** to drag-and-drop a `.gpx` file and optionally assign it to a bike.
- **Activity Detail (`/rides/:id`)**:
  - **Map**: OpenStreetMap via Leaflet with three route shading modes — **Grade (%)** (blue descent, green flat, yellow/orange/red climbs), **Speed (km/h)**, or **Solid**.
  - **Synchronized Profile**: Apache ECharts plots elevation, speed, and (when present) heart rate along distance. Hovering along the chart moves a live marker to the corresponding coordinate on the map.
  - **Climbs**: Automatically lists detected climbs (`>= 500 m`, `>= 4%` average gradient) with category rating (`Climb`, `Cat 4` through `HC`), start/end km, elevation gain, average grade, and max grade.
  - **Sensor Zones**: When GPX extensions include heart rate or power, displays 5-zone time-in-zone distribution bars alongside avg/max HR, cadence, and wattage.
  - **Kilometer Splits**: Per-kilometer distance, time, average speed, pace (`min/km`), and elevation delta.
  - **Raw GPX Download**: Fetches the original untouched `.gpx` file directly from MinIO.
- **Bike Garage (`/garage`)**: Manage bikes (road, gravel, MTB, city) and wear components (chain, tires, brake pads, cassette). Assigning a cycling ride to a bike automatically adds the ride's distance to both the bike and all active components; deleting a ride subtracts it back out. Clicking **Replaced** resets a component's mileage to `0 km`.
- **Personal Heatmap (`/heatmap`)**: Overlays up to 200 simplified routes on a dark-styled OpenStreetMap basemap (no API key required) so frequently ridden corridors glow brighter. Clicking any line opens a popup linking to that activity.
- **Activity Comparison (`/compare`)**: Pick any two activities (e.g., two efforts on the same home loop) to compute kilometer-by-kilometer time deltas and a cumulative time-gap chart via the `CompareRides` gRPC call.

### Demo Data & Real Watch Imports

```bash
# Load 2 demo bikes + 6 sample GPX tracks (Munich / Bavarian Alps)
make seed-demo

# Remove only the demo rides and demo bikes (keeps your own data intact)
make unseed-demo

# Remove rides only while keeping bikes you added in the Garage
bash scripts/unseed-demo.sh --rides-only

# Convert a Strava export (.fit.gz) + merge 1-second HR from Health Connect (.db) and upload
python3 scripts/strava_fit_to_gpx.py my-data/strava_data \
  --health-db my-data/health_connect_export.db \
  --out imported-gpx \
  --upload http://localhost:8080
```

See [docs/wearos-export.md](wearos-export.md) for OnePlus Watch / Wear OS export details.

---

## 2. System Architecture

VeloTrack separates stateful persistence and HTTP routing from CPU-bound telemetry calculations using two Go microservices behind a Vue 3 frontend:

```text
                    HTTP / JSON + Multipart
  ┌─────────────┐   ───────────────────────▶   ┌───────────────────────────┐
  │  Vue 3 SPA  │                              │   Core Service (Go)       │
  │  (Nginx)    │   ◀───────────────────────   │   net/http + pgx + sqlc   │
  └─────────────┘                              └───┬──────────┬─────────┬──┘
                                                   │          │         │
                                    SQL (pgxpool)  │  S3 API  │  gRPC   │
                                                   ▼          ▼  HTTP/2 ▼
                                           ┌──────────┐  ┌────────┐  ┌──────────────────────────┐
                                           │ Postgres │  │ MinIO  │  │ Telemetry Service (Go)   │
                                           │  (JSONB) │  │ (GPX)  │  │ Stateless Compute Worker │
                                           └──────────┘  └────────┘  └──────────────────────────┘
                                                                                  │
                                                   OTLP gRPC (:4317)              │
                                           ┌──────────────────────────────────────┘
                                           ▼
                                     ┌───────────┐
                                     │  Jaeger   │
                                     └───────────┘
```

### Service Responsibilities

1. **Frontend (`web/`)**
   - Vue 3 (`<script setup lang="ts">`), Pinia state stores, Vue Router, Leaflet, Apache ECharts.
   - Served by Nginx in Docker; `/api/*` is reverse-proxied to `core:8080` so the browser talks to a single origin.
2. **Core Service (`services/core/`)**
   - Owns the REST API (`/api/v1/rides`, `/api/v1/bikes`, `/api/v1/heatmap`), PostgreSQL persistence, MinIO object storage, and GPX XML parsing.
   - Keeps containers stateless by writing raw `.gpx` uploads to MinIO instead of local disk.
   - Runs embedded SQL migrations automatically on startup (`internal/db/migrate.go`), tracking applied files in `schema_migrations`.
3. **Telemetry Service (`services/telemetry/`)**
   - Strictly stateless worker with zero database or object-storage dependencies.
   - Exposes `TelemetryService` over gRPC (`proto/telemetry/v1/telemetry.proto`), managed with `buf`.
   - Can be scaled horizontally or tested purely in-memory via `bufconn`.

### Why REST + gRPC

| Boundary | Protocol | Rationale |
| --- | --- | --- |
| Web -> Core | REST (JSON / multipart) | Browser-native, simple resource URLs, easy debugging with `curl` or DevTools. |
| Core -> Telemetry (`AnalyzeTrack`) | gRPC client-streaming | Long rides easily exceed 15,000–30,000 points. Streaming protobuf messages over HTTP/2 avoids allocating giant JSON arrays and keeps serialization compact. |
| Core -> Telemetry (`CompareRides`) | gRPC unary | Pure calculation RPC comparing two rides' split arrays rather than a CRUD resource. |

### Upload Request Flow

1. User uploads a `.gpx` file to `POST /api/v1/rides` (capped at 25 MiB).
2. Core parses the XML stream (`internal/gpx/parser.go`) using `encoding/xml` tokens, normalizing activity types, extracting namespace-agnostic sensor tags (`hr`, `cad`, `power`/`watts`), and backfilling missing initial elevation fixes.
3. Core stores the untouched `.gpx` bytes in MinIO under `rides/<uuid>.gpx`.
4. Core opens a client-streaming gRPC call (`AnalyzeTrack`) to Telemetry, attaching `x-request-id` metadata and the active OpenTelemetry trace context, and streams each `TrackPoint`.
5. Telemetry runs the math pipeline concurrently with goroutines and returns a compact `RideAnalysis`.
6. Core saves the summary metrics, JSONB splits/climbs/sensor zones, and simplified route into PostgreSQL, updates bike + component wear if `bike_id` was provided, and returns the full activity JSON. If Telemetry or Postgres fails, Core cleans up the MinIO object.

---

## 3. Telemetry Algorithms (`services/telemetry/internal/metrics`)

| Stage | Implementation | Parameters |
| --- | --- | --- |
| Distance | Haversine great-circle distance (`geo.go`) | Earth radius `6,371,000 m` |
| GPS Spike Filter | Discards single-sample jumps (`analyzer.go`) | `speed > 110 km/h` for `dt <= 10s` |
| Auto-Pause | Excludes stops from moving time (`analyzer.go`) | `speed < 2.0 km/h` |
| Elevation Smoothing | Centered moving average + hysteresis deadband (`elevation.go`) | Window `5` points, deadband `2.5 m` |
| Local Grade | Distance-windowed slope clamped to `[-30%, +30%]` (`climbs.go`) | `100 m` centered window |
| Climb Detection | Sustained uphill segments (`climbs.go`) | `>= 500 m`, `>= 4.0%` avg grade, tolerates flat dips `<= 150 m`; categorized via `km * grade^2` (`Cat 4`..`HC`) |
| Route Simplification | Iterative Douglas-Peucker (`simplify.go`) | Caps output to `<= 1,000` points for smooth Leaflet rendering |
| Sensor Zones | Time-weighted 5-zone HR & Power bucketing (`zones.go`) | Reference `190 bpm` max HR, `250 W` FTP |

Elevation gain/loss, kilometer splits, climb detection, sensor zones, and route simplification run concurrently in `Analyze()` using a `sync.WaitGroup` once the single pass over distance and speed completes.

---

## 4. Data Model (`services/core/db/migrations`)

- **`rides`**: Scalar summary columns (`distance_km`, `moving_time_sec`, `elapsed_time_sec`, `elevation_gain_m`, `elevation_loss_m`, `avg_speed_kmh`, `max_speed_kmh`), `gpx_object_key`, optional `bike_id` FK (`ON DELETE SET NULL`), plus JSONB columns for `km_splits`, `simplified_route`, `climbs`, and `sensor_summary`.
- **`bikes`**: Name, brand, model, type, weight, and accumulated `total_distance_km`.
- **`bike_components`**: Linked to `bikes` (`ON DELETE CASCADE`) with `component_type`, current `distance_km`, `max_distance_km`, and `installed_at`.

Queries in `services/core/db/queries/*.sql` are compiled to type-safe Go code via `sqlc` (`services/core/internal/db/`), avoiding runtime ORM reflection and SQL string concatenation.

---

## 5. Configuration, Observability & Operations

### Environment Variables

All runtime settings are injected via environment variables (see `.env.example`):

| Variable | Service | Default |
| --- | --- | --- |
| `CORE_HTTP_ADDR` | Core | `:8080` |
| `DATABASE_URL` | Core | `postgres://velotrack:velotrack@localhost:5432/velotrack?sslmode=disable` |
| `TELEMETRY_GRPC_ADDR` | Core | `localhost:50051` |
| `S3_ENDPOINT`, `S3_ACCESS_KEY`, `S3_SECRET_KEY`, `S3_BUCKET`, `S3_USE_SSL` | Core | MinIO defaults |
| `TELEMETRY_LISTEN_ADDR` | Telemetry | `:50051` |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | Both | *(empty -> no-op tracer)* |
| `LOG_LEVEL` | Both | `info` |

### Logging, Tracing & Graceful Shutdown

- **Structured Logs**: Both services emit JSON logs via Go's standard `log/slog` to `stdout`. Every HTTP request receives an `X-Request-ID` header, logged by Core and forwarded to Telemetry via gRPC metadata (`x-request-id`) for cross-service correlation.
- **Distributed Tracing**: OpenTelemetry (`otelhttp` on Core's HTTP handler, `otelgrpc` stats handlers on the gRPC client and server, plus a custom `metrics.Analyze` span in Telemetry) exports full traces to Jaeger when `OTEL_EXPORTER_OTLP_ENDPOINT` is configured.
- **Graceful Shutdown**: Both binaries trap `SIGINT`/`SIGTERM` via `signal.NotifyContext`, mark gRPC health `NOT_SERVING`, and drain in-flight HTTP requests (`srv.Shutdown`) and gRPC streams (`grpcServer.GracefulStop`).

---

## 6. Testing & CI

- **Telemetry unit & RPC tests**: Table-driven tests for Haversine, speed, elevation smoothing, Douglas-Peucker, auto-pause, GPS spike rejection, climb detection, sensor zones, ride comparison, and in-memory gRPC streaming/unary tests via `bufconn`.
- **Core tests**: GPX parser tests against sample fixtures in `testdata/` (Garmin, Wahoo, OnePlus Watch / Wear OS), HTTP handler tests covering upload + bike wear increment/rollback (`rides_test.go`), and a `testcontainers-go` PostgreSQL integration test (`//go:build integration` in `internal/db/integration_test.go`).
- **GitHub Actions (`.github/workflows/ci.yml`)**: Runs `buf lint`, `go vet` + `go test -race` on both Go services, the `testcontainers-go` Postgres integration test, and `npm ci && npm run build` (`vue-tsc --noEmit && vite build`) for the frontend.

---

## 7. Repository Layout

```text
velotrack/
├── .github/workflows/ci.yml        # CI pipeline (buf, Go race + integration tests, Vue build)
├── docker-compose.yml              # Full local stack (Postgres, MinIO, Jaeger, Core, Telemetry, Web)
├── Makefile                        # Common dev/test/seed commands
├── proto/                          # buf config + telemetry/v1/telemetry.proto
├── gen/go/                         # Generated protobuf & gRPC Go module
├── services/
│   ├── core/                       # REST API, GPX parser, sqlc/pgx DB layer, MinIO client
│   └── telemetry/                  # Stateless gRPC compute worker + math packages
├── web/                            # Vue 3 + TypeScript + Pinia + Leaflet + ECharts SPA
├── scripts/                        # Demo seed/unseed + Strava FIT & Health Connect converters
├── demo-data/                      # Ready-to-load sample GPX dataset
├── testdata/                       # Unit test GPX fixtures
└── docs/                           # Architecture notes, Wear OS guide, and this guide
```
