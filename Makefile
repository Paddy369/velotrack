.PHONY: proto sqlc test test-integration seed-demo unseed-demo up down

proto:
	cd proto && buf lint && buf generate

sqlc:
	cd services/core && sqlc generate

test:
	cd services/telemetry && go test -race -count=1 ./...
	cd services/core && go test -race -count=1 ./...

test-integration:
	cd services/core && go test -tags=integration -v ./internal/db/...

seed-demo:
	bash scripts/seed-demo.sh

unseed-demo:
	bash scripts/unseed-demo.sh

up:
	docker compose up --build -d

down:
	docker compose down
