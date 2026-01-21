.PHONY: help
help:
	@echo "Available commands:"
	@echo "  make run            - Run the application"
	@echo "  make build          - Build the application"
	@echo "  make test           - Run tests"
	@echo "  make migrate-up     - Run database migrations"
	@echo "  make migrate-down   - Rollback database migrations"
	@echo "  make migrate-status - Check migration status"
	@echo "  make sqlc           - Generate sqlc code"
	@echo "  make seed           - Run database seeder (creates admin user)"
	@echo "  make api-seed       - Run API seeder (creates sample data via API)"
	@echo "  make docker-build   - Build Docker image"
	@echo "  make docker-run     - Run Docker container"
	@echo "  make clean          - Clean build artifacts"

.PHONY: run
run:
	go run ./cmd/app

.PHONY: build
build:
	go build -o bin/your-girlfriend ./cmd/app

.PHONY: test
test:
	go test -v $$(go list ./... | grep controller)

.PHONY: migrate-up
migrate-up:
	@DB_PASSWORD_ENCODED=$$(printf '%s' "$${DB_PASSWORD}" | sed 's/!/%21/g; s/@/%40/g; s/#/%23/g; s/\$$/%24/g; s/&/%26/g; s/'\''/%27/g; s/(/%28/g; s/)/%29/g; s/\*/%2A/g; s/+/%2B/g; s/,/%2C/g; s/\//%2F/g; s/:/%3A/g; s/;/%3B/g; s/=/%3D/g; s/?/%3F/g; s/\[/%5B/g; s/\]/%5D/g; s/\^/%5E/g; s/{/%7B/g; s/|/%7C/g; s/}/%7D/g'); \
	migrate -path ./internal/db/migrations -database "postgresql://$${DB_USER}:$$DB_PASSWORD_ENCODED@$${DB_HOST}:$${DB_PORT}/$${DB_NAME}?sslmode=$${DB_SSLMODE}" up

.PHONY: migrate-down
migrate-down:
	@DB_PASSWORD_ENCODED=$$(printf '%s' "$${DB_PASSWORD}" | sed 's/!/%21/g; s/@/%40/g; s/#/%23/g; s/\$$/%24/g; s/&/%26/g; s/'\''/%27/g; s/(/%28/g; s/)/%29/g; s/\*/%2A/g; s/+/%2B/g; s/,/%2C/g; s/\//%2F/g; s/:/%3A/g; s/;/%3B/g; s/=/%3D/g; s/?/%3F/g; s/\[/%5B/g; s/\]/%5D/g; s/\^/%5E/g; s/{/%7B/g; s/|/%7C/g; s/}/%7D/g'); \
	migrate -path ./internal/db/migrations -database "postgresql://$${DB_USER}:$$DB_PASSWORD_ENCODED@$${DB_HOST}:$${DB_PORT}/$${DB_NAME}?sslmode=$${DB_SSLMODE}" down

.PHONY: migrate-status
migrate-status:
	@DB_PASSWORD_ENCODED=$$(printf '%s' "$${DB_PASSWORD}" | sed 's/!/%21/g; s/@/%40/g; s/#/%23/g; s/\$$/%24/g; s/&/%26/g; s/'\''/%27/g; s/(/%28/g; s/)/%29/g; s/\*/%2A/g; s/+/%2B/g; s/,/%2C/g; s/\//%2F/g; s/:/%3A/g; s/;/%3B/g; s/=/%3D/g; s/?/%3F/g; s/\[/%5B/g; s/\]/%5D/g; s/\^/%5E/g; s/{/%7B/g; s/|/%7C/g; s/}/%7D/g'); \
	migrate -path ./internal/db/migrations -database "postgresql://$${DB_USER}:$$DB_PASSWORD_ENCODED@$${DB_HOST}:$${DB_PORT}/$${DB_NAME}?sslmode=$${DB_SSLMODE}" version

.PHONY: sqlc
sqlc:
	sqlc generate

.PHONY: seed
seed:
	go run cmd/seeder/main.go

.PHONY: api-seed
api-seed:
	@if [ -f .env ]; then \
		set -a; \
		. ./.env; \
		set +a; \
		go run cmd/api-seeder/main.go; \
	else \
		echo "Error: .env file not found"; \
		exit 1; \
	fi

.PHONY: docker-build
docker-build:
	docker build -t your-girlfriend:latest .

.PHONY: docker-run
docker-run:
	docker run -p 8080:8080 --env-file .env your-girlfriend:latest

.PHONY: clean
clean:
	rm -rf bin/ tmp/

.PHONY: test-cover
test-cover:
	go test -v -cover ./...

.PHONY: mod
mod:
	go mod download
	go mod tidy

.PHONY: air
air:
	air

.PHONY: lint
lint:
	golangci-lint run

.PHONY: fmt
fmt:
	go fmt ./...