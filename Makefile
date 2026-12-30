.PHONY: test test-api test-web build build-api build-web dev-db migrate seed serve web lint

test: test-api test-web

test-api:
	cd services/api && go vet ./... && go test -v ./...

test-web:
	cd apps/web && pnpm typecheck && pnpm lint && pnpm build

build: build-api build-web

build-api:
	cd services/api && go build -o bin/bloodpkg ./cmd/bloodpkg

build-web:
	cd apps/web && pnpm build

dev-db:
	docker compose up -d db

migrate:
	cd services/api && go run ./cmd/bloodpkg migrate

seed:
	cd services/api && go run ./cmd/bloodpkg seed --blood-limit 15

serve:
	cd services/api && go run ./cmd/bloodpkg serve

web:
	cd apps/web && pnpm dev
