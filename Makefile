# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
BINARY_NAME=go-user-api
BINARY_UNIX=$(BINARY_NAME)_unix

# Build the application
build:
	$(GOBUILD) -o $(BINARY_NAME) -v ./cmd/api

# Build for Linux
build-linux:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GOBUILD) -o $(BINARY_UNIX) -v ./cmd/api

# Clean build files
clean:
	$(GOCLEAN)
	rm -f $(BINARY_NAME)
	rm -f $(BINARY_UNIX)

# Run the application
run:
	$(GOBUILD) -o $(BINARY_NAME) -v ./cmd/api
	./$(BINARY_NAME)

# Run with hot reload (requires air: go install github.com/cosmtrek/air@latest)
dev:
	air

# Run tests
test:
	$(GOTEST) -v ./...

# Run tests with coverage
test-coverage:
	$(GOTEST) -v -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out

# Download dependencies
deps:
	$(GOMOD) download
	$(GOMOD) tidy

# Update dependencies
update-deps:
	$(GOGET) -u ./...
	$(GOMOD) tidy

# Run linter (requires golangci-lint)
lint:
	golangci-lint run

# Format code
fmt:
	$(GOCMD) fmt ./...

# Vet code
vet:
	$(GOCMD) vet ./...

# Run seeder
seed:
	$(GOBUILD) -o seeders/seeder ./seeders
	./seeders/seeder
	rm -f seeders/seeder

# Database operations
DB_NAME ?= go_user_api
DB_USER ?= salju
DB_PASSWORD ?= password
DB_HOST ?= localhost
DB_PORT ?= 5432
DB_SSLMODE ?= disable
MIGRATIONS_DIR = migrations

# Build the migration URL
MIGRATE_DSN = postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSLMODE)
MIGRATE_DIR = $(MIGRATIONS_DIR)

# Install migrate tool if not present
install-migrate:
	@if ! command -v migrate &> /dev/null; then \
		echo "Installing migrate tool..."; \
		$(GOGET) -u github.com/golang-migrate/migrate/v4/cmd/migrate@v4.16.2; \
		echo "Migration tool installed successfully"; \
	else \
		echo "Migration tool is already installed"; \
	fi

# Create database
create-db:
	PGPASSWORD=$(DB_PASSWORD) psql -h $(DB_HOST) -U $(DB_USER) -p $(DB_PORT) -c "CREATE DATABASE $(DB_NAME) WITH OWNER = $(DB_USER) ENCODING = 'UTF8' LC_COLLATE = 'en_US.utf8' LC_CTYPE = 'en_US.utf8' TABLESPACE = pg_default CONNECTION LIMIT = -1;"

# Drop database
drop-db:
	PGPASSWORD=$(DB_PASSWORD) psql -h $(DB_HOST) -U $(DB_USER) -p $(DB_PORT) -c "DROP DATABASE IF EXISTS $(DB_NAME);"

# Run migrations up
migrate-up: install-migrate
	@echo "Running migrations..."
	migrate -path $(MIGRATIONS_DIR) -database "$(MIGRATE_DSN)" up

# Rollback the most recent migration
migrate-down: install-migrate
	@echo "Rolling back migration..."
	migrate -path $(MIGRATIONS_DIR) -database "$(MIGRATE_DSN)" down 1

# Force a specific migration version
migrate-force: install-migrate
	@if [ -z "$(VERSION)" ]; then \
		echo "VERSION parameter is required. Usage: make migrate-force VERSION=<version>"; \
		exit 1; \
	fi
	migrate -path $(MIGRATIONS_DIR) -database "$(MIGRATE_DSN)" force $(VERSION)

# Check migration status
migrate-status: install-migrate
	@echo "Migration status:"
	migrate -path $(MIGRATIONS_DIR) -database "$(MIGRATE_DSN)" version

# Create a new migration file
migrate-create:
	@if [ -z "$(NAME)" ]; then \
		echo "NAME parameter is required. Usage: make migrate-create NAME=<migration_name>"; \
		exit 1; \
	fi
	migrate create -ext sql -dir $(MIGRATE_DIR) -seq $(NAME)

# Docker operations
docker-build:
	docker build -t $(BINARY_NAME) .

docker-run:
	docker run -p 8080:8080 $(BINARY_NAME)

# Create .env file from example
env:
	cp .env.example .env

# Setup project (install dependencies, create .env, etc.)
setup: env deps
	@echo "Project setup complete!"
	@echo "1. Update .env file with your database credentials"
	@echo "2. Create PostgreSQL database: go_user_api"
	@echo "3. Run 'make migrate-up' to apply migrations"
	@echo "4. Run 'make seed' to populate sample data"
	@echo "5. Run 'make run' to start the server"

# Help
help:
	@echo "Available commands:"
	@echo "  build           - Build the application"
	@echo "  build-linux     - Build for Linux"
	@echo "  clean           - Clean build files"
	@echo "  run             - Build and run the application"
	@echo "  dev             - Run with hot reload (requires air)"
	@echo "  test            - Run tests"
	@echo "  test-coverage   - Run tests with coverage"
	@echo "  deps            - Download dependencies"
	@echo "  update-deps     - Update dependencies"
	@echo "  lint            - Run linter"
	@echo "  fmt             - Format code"
	@echo "  vet             - Vet code"
	@echo "  seed            - Run database seeder"
	@echo ""
	@echo "Database commands:"
	@echo "  create-db       - Create database"
	@echo "  drop-db         - Drop database"
	@echo "  migrate-up      - Run database migrations"
	@echo "  migrate-down    - Rollback the most recent migration"
	@echo "  migrate-force   - Force a specific migration version (VERSION=required)"
	@echo "  migrate-status  - Check migration status"
	@echo "  migrate-create  - Create a new migration file (NAME=required)"
	@echo "  install-migrate - Install migrate tool if not present"
	@echo ""
	@echo "Docker commands:"
	@echo "  docker-build    - Build Docker image"
	@echo "  docker-run      - Run Docker container"
	@echo ""
	@echo "Setup commands:"
	@echo "  env             - Create .env file from example"
	@echo "  setup           - Setup project"
	@echo "  help            - Show this help"

.PHONY: build build-linux clean run dev test test-coverage deps update-deps lint fmt vet seed migrate-up migrate-down migrate-force docker-build docker-run env setup help