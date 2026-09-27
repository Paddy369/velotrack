# VeloTrack

Self-hosted GPX activity and cycling analyzer built with Go, gRPC, PostgreSQL, MinIO, and Vue 3.

## Structure

- `proto/` - gRPC service definitions (`buf`)
- `gen/go/` - Generated protobuf/gRPC Go stubs
- `services/core/` - REST API, PostgreSQL persistence, MinIO upload storage
- `services/telemetry/` - Stateless gRPC compute worker for GPX metrics
- `web/` - Vue 3 + TypeScript frontend
