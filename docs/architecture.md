# Architecture

VeloTrack is split into a Vue 3 web client and two Go backend services with distinct responsibilities.

```
Vue 3 SPA (Nginx / Vite)
   │  REST (JSON, multipart GPX upload)
   ▼
Core Service (Go, net/http)
   ├── PostgreSQL (pgx + sqlc)      — ride metadata, bike garage, simplified routes & summaries
   ├── MinIO (S3 API)               — original raw .gpx files
   └── gRPC (HTTP/2) ──────────────▶ Telemetry Service (Go, stateless)
                                       ├── AnalyzeTrack (client-streaming)
                                       └── CompareRides (unary)
```

## Why Two Go Services

- **Core (`services/core`)** owns state, persistence, and HTTP API ergonomics. It accepts GPX uploads over REST, stores the untouched source file in MinIO so uploads can always be re-downloaded or re-processed, parses the XML trackpoints, and forwards them to Telemetry.
- **Telemetry (`services/telemetry`)** is completely stateless and has no database dependency. It receives trackpoints over a gRPC client stream, fans out independent calculations (elevation smoothing, kilometer splits, climb detection, sensor zones, Douglas-Peucker simplification) across goroutines, and returns a compact `RideAnalysis` payload.

This split makes it straightforward to scale or test the compute logic in isolation without PostgreSQL or object storage.

## Protocol Choices

| Boundary | Protocol | Reason |
| --- | --- | --- |
| Browser -> Core | REST / JSON | Native browser support, straightforward multipart uploads, simple caching and debugging. |
| Core -> Telemetry (`AnalyzeTrack`) | gRPC client streaming | A 100 km ride often has 15,000–30,000 points. Streaming protobuf messages over HTTP/2 avoids building massive JSON payloads in memory. |
| Core -> Telemetry (`CompareRides`) | gRPC unary | Function-oriented computation rather than a resource CRUD operation. |

## Track Processing Pipeline

1. **GPX Parsing (`services/core/internal/gpx`)**: Streaming `encoding/xml` decoder that reads standard GPX 1.1 fields plus namespace-agnostic sensor extensions (`gpxtpx`, `ns3`, `power`/`watts`). Missing altitude values on initial GPS fixes (common on Wear OS watches) are backfilled from the first valid altitude reading to avoid false elevation spikes.
2. **Distance & Auto-Pause (`services/telemetry/internal/metrics`)**: Haversine distance per segment; single-sample GPS jumps above 110 km/h are ignored. Segments slower than 2.0 km/h count toward elapsed time but not moving time.
3. **Elevation Smoothing**: 5-point centered moving average followed by a 2.5 m hysteresis deadband so barometric/GPS jitter does not inflate climbing totals.
4. **Climb Detection**: Computes local gradient over a 100 m distance window and extracts sustained climbs (>= 500 m, >= 4% average gradient), tolerating short flat spots up to 150 m.
5. **Route Simplification**: Adaptive Douglas-Peucker caps the rendered route at ~1,000 points so Leaflet renders grade/speed-colored polylines smoothly without lagging the browser.

## Twelve-Factor Practices

- **Config via environment**: Ports, DSNs, MinIO credentials, and `OTEL_EXPORTER_OTLP_ENDPOINT` are read from environment variables (see `.env.example`).
- **Stateless backing services**: Uploaded GPX files live in MinIO rather than container local disk; database migrations run automatically at startup from embedded SQL files.
- **Structured logging & correlation**: Both services write JSON logs via `log/slog` to `stdout`. An `X-Request-ID` header is generated/forwarded in Core and propagated to Telemetry via gRPC metadata.
- **Distributed tracing**: OpenTelemetry (`otelhttp` + `otelgrpc`) propagates W3C trace contexts from HTTP requests into gRPC streams and exports spans to Jaeger when `OTEL_EXPORTER_OTLP_ENDPOINT` is set.
- **Graceful shutdown**: Both binaries listen for `SIGINT`/`SIGTERM` using `signal.NotifyContext` and drain active HTTP requests (`srv.Shutdown`) and gRPC streams (`grpcServer.GracefulStop`).
