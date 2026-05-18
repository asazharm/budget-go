DATABASE_URL=postgres://budget_user:budget_password@localhost:5432/budget_api?sslmode=disable

run:
	go run ./cmd/api

docker-up:
	docker compose up -d

docker-down:
	docker compose down

migrate-up:
	goose -dir migrations postgres "$(DATABASE_URL)" up
migrate-down:
	goose -dir migrations postgres "$(DATABASE_URL)" down
migrate-status:
	goose -dir migrations postgres "$(DATABASE_URL)" status