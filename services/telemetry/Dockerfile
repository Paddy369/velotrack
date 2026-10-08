FROM golang:1.23-alpine AS builder

WORKDIR /src
COPY gen/go ./gen/go
COPY services/telemetry ./services/telemetry

WORKDIR /src/services/telemetry
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/telemetry ./cmd/telemetry

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
COPY --from=builder /out/telemetry /usr/local/bin/telemetry

EXPOSE 50051
USER nobody
ENTRYPOINT ["/usr/local/bin/telemetry"]
