FROM golang:1.23-alpine AS builder

WORKDIR /src
COPY gen/go ./gen/go
COPY services/core ./services/core

WORKDIR /src/services/core
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/core ./cmd/core

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
COPY --from=builder /out/core /usr/local/bin/core

EXPOSE 8080
USER nobody
ENTRYPOINT ["/usr/local/bin/core"]
