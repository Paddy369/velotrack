.PHONY: proto sqlc test test-integration up down

proto:
	cd proto && buf lint && buf generate

sqlc:
	cd services/core && sqlc generate

test:
	cd services/telemetry && go test -race -count=1 ./...
	cd services/core && go test -race -count=1 ./...

test-integration:
	cd services/core && go test -tags=integration -v ./internal/db/...

up:
	docker compose up --build -d

down:
	docker compose down
