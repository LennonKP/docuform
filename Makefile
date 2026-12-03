.PHONY: install dev dev-api dev-web test build stop

install:
	pnpm --dir web install --frozen-lockfile --ignore-scripts

dev: dev-api
	pnpm --dir web dev

dev-api:
	GO_ENV=development DOCUFORM_BIND=127.0.0.1 docker compose up -d --build --wait

dev-web:
	pnpm --dir web dev

test:
	cd api && go test ./...
	pnpm --dir web test

build:
	cd api && go build ./...
	pnpm --dir web build

stop:
	docker compose down
