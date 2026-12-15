# VeloTrack

Self-hosted GPX activity and cycling analyzer built with Go, gRPC, PostgreSQL, MinIO, OpenTelemetry, and Vue 3.

VeloTrack accepts `.gpx` exports from Garmin, Wahoo, Komoot, Strava, and Wear OS smartwatches (tested with OnePlus Watch / OHealth exports), stores raw files in S3-compatible object storage, computes track metrics in a stateless gRPC worker, and renders interactive maps and training charts in the browser.

## Features

- **GPX upload & analysis**: Haversine distance, auto-pause filtering (< 2 km/h), GPS spike rejection, smoothed elevation gain/loss, per-kilometer splits, and Douglas-Peucker route simplification.
- **Interactive map & synced profile**: OpenStreetMap via Leaflet with route shading by grade (%) or speed (km/h). Hovering along the ECharts elevation/speed/HR profile moves a synchronized marker on the map.
- **Automatic climb detection**: Identifies sustained climbs (>= 500 m, >= 4% avg gradient) and categorizes them (Cat 4 through HC).
- **Bike garage & wear tracking**: Assign rides to a bike and track cumulative wear against configurable limits for chains, tires, brake pads, and cassettes.
- **Sensor zones**: Extracts heart rate, cadence, and power from GPX extensions (`gpxtpx`, `ns3`, `<power>`) and visualizes 5-zone distributions.
- **Personal heatmap & ride comparison**: Overlay all uploaded routes on a dark heatmap or compare two efforts split-by-split via the `CompareRides` gRPC call.
- **Observability**: Structured JSON logs (`log/slog`) with `X-Request-ID` propagated over gRPC metadata, plus OpenTelemetry traces exported to Jaeger.

## Tech Stack

| Layer | Technology |
| --- | --- |
| Core API | Go 1.23 (`net/http`), PostgreSQL 16 (`pgx/v5` + `sqlc`), MinIO |
| Telemetry Worker | Go 1.23, `google.golang.org/grpc`, `buf` |
| Frontend | Vue 3 (Composition API, TypeScript), Vite, Pinia, Leaflet, Apache ECharts |
| Ops & Quality | Docker Compose, OpenTelemetry + Jaeger, `testcontainers-go`, GitHub Actions |

## Quick Start (Docker Compose)

```bash
docker compose up --build
```

Once running:

- **Web UI**: http://localhost:3080 (override with `WEB_PORT=...`)
- **Core REST API**: http://localhost:8080/healthz
- **MinIO Console**: http://localhost:9001 (`velotrack` / `velotrack123`)
- **Jaeger UI**: http://localhost:16686

Sample GPX files are included in `testdata/` (`morning_loop.gpx`, `mountain_climb.gpx`, `oneplus_watch_ride.gpx`) if you want to upload tracks right away.

## REST API Overview

| Method & Path | Description |
| --- | --- |
| `POST /api/v1/rides` | Upload multipart `.gpx` file (`file`, optional `title`, `description`, `activity_type`, `bike_id`) |
| `GET /api/v1/rides` | List rides with optional `activity_type`, `min_distance_km`, `bike_id`, `q` filters |
| `GET /api/v1/rides/{id}` | Full ride metrics, splits, climbs, sensor summary, and simplified route |
| `GET /api/v1/rides/{id}/gpx` | Download original `.gpx` from MinIO |
| `DELETE /api/v1/rides/{id}` | Delete ride, remove GPX object, and adjust bike/component wear |
| `POST /api/v1/rides/compare` | Compare two rides via `TelemetryService.CompareRides` |
| `GET /api/v1/heatmap` | Fetch simplified routes for heatmap overlay |
| `GET/POST/DELETE /api/v1/bikes` | Manage bikes and wear components (`/bikes/{id}/components`) |

## Local Development

```bash
# Regenerate protobuf / gRPC stubs
make proto

# Regenerate sqlc queries
make sqlc

# Run Go unit tests
make test

# Run PostgreSQL integration tests (requires Docker)
make test-integration

# Frontend dev server (proxies /api to localhost:8080)
cd web && npm install && npm run dev
```

## Documentation

- [Project Guide (Usage, Architecture & Details)](docs/PROJECT_GUIDE.md)
- [Architecture & 12-Factor Notes](docs/architecture.md)
- [OnePlus Watch / Wear OS GPX Export Guide](docs/wearos-export.md)
