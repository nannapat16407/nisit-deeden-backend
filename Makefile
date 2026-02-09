start:
	go run cmd/app/main.go

gen:
	sqlc generate
	wire ./internal/...

gen-sqlc:
	sqlc generate

gen-wire:
	go run github.com/google/wire/cmd/wire@latest ./internal/...

wire:
	go run github.com/google/wire/cmd/wire@latest ./internal/...

migrate-schema:
	go run cmd/migration/main.go --migrate:schema

migrate-up:
	go run cmd/migration/main.go --migrate:up

migrate-down:
	go run cmd/migration/main.go --migrate:down --step=$(step)

migrate-reset:
	go run cmd/migration/main.go --migrate:reset

migrate-make:
	go run cmd/migration/main.go --migrate:make --name=$(name)

docker-migrate-schema:
	docker compose exec api go run cmd/migration/main.go --migrate:schema

docker-migrate-up:
	docker compose exec api go run cmd/migration/main.go --migrate:up

docker-migrate-down:
	docker compose exec api go run cmd/migration/main.go --migrate:down --step=$(step)

docker-migrate-reset:
	docker compose exec api go run cmd/migration/main.go --migrate:reset

docker-migrate-make:
	docker compose exec api go run cmd/migration/main.go --migrate:make --name=$(name)

dev-pg:
	EMBED_PG=1 go run ./cmd/migration/main.go --migrate:up

dev-pg-clean:
	rm -rf .devpg/data .devpg/runtime

run-dev:
	EMBED_PG=1 go run ./cmd/api

run-dev-attach:
	DATABASE_URL="postgres://postgres:postgres@localhost:5433/web?sslmode=disable" go run ./cmd/api

seed:
	docker compose exec api go run cmd/seeder/main.go

seed-reset:
	docker compose exec api go run cmd/seeder/main.go -reset-only

fresh-seed:
	@make docker-migrate-reset
	@make docker-migrate-schema
	@make docker-migrate-up
	@make seed
	@echo "🚀 Fresh seed completed successfully!"