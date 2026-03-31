.PHONY: dev dev-api dev-web install db-up db-down

dev: db-up
	@make -j 2 dev-api dev-web

dev-api:
	cd api && make dev

dev-web:
	cd web && pnpm run dev

install:
	cd web && pnpm install
	cd api && go mod download

db-up:
	docker compose up -d

db-down:
	docker compose down
