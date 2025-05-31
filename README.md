# Go User API

A comprehensive REST API built with Go using Domain-Driven Design (DDD) architecture for managing users with full CRUD operations.

## Features

- **Domain-Driven Design (DDD)** architecture
- **Full CRUD operations** for users
- **PostgreSQL** database with GORM ORM
- **Gin** web framework for HTTP routing
- **Validation** using go-playground/validator
- **Structured logging** to file and console using Logrus
- **Middleware** for CORS, logging, and error handling
- **Database migrations** and seeders
- **Environment-based configuration**
- **Graceful shutdown**
- **Docker support**

## Project Structure

```
go-user-api/
├── cmd/
│   └── api/
│       └── main.go                 # Application entry point
├── internal/
│   ├── domain/
│   │   └── user/
│   │       ├── entity.go           # User entity and DTOs
│   │       ├── repository.go       # Repository interface
│   │       └── service.go          # Service interface
│   ├── application/
│   │   └── service/
│   │       └── user_service.go     # Business logic implementation
│   ├── infrastructure/
│   │   ├── config/
│   │   │   └── config.go           # Configuration management
│   │   ├── database/
│   │   │   └── database.go         # Database connection
│   │   ├── logger/
│   │   │   └── logger.go           # Logging infrastructure
│   │   └── repository/
│   │       └── user_repository.go  # Data access implementation
│   └── presentation/
│       └── http/
│           ├── handler/
│           │   └── user_handler.go # HTTP handlers
│           ├── middleware/
│           │   ├── cors.go         # CORS middleware
│           │   ├── error.go        # Error handling middleware
│           │   └── logging.go      # Logging middleware
│           ├── response/
│           │   └── response.go     # Response utilities
│           ├── routes/
│           │   └── routes.go       # Route definitions
│           └── server.go           # HTTP server
├── migrations/
│   ├── 000001_create_users_table.up.sql
│   └── 000001_create_users_table.down.sql
├── seeders/
│   └── users_seeder.go             # Database seeder
├── docs/                           # Documentation
├── .env.example                    # Environment variables example
├── Makefile                        # Build and development commands
├── go.mod                          # Go modules
└── README.md                       # This file
```

## Prerequisites

- Go 1.23 or higher
- PostgreSQL 12 or higher
- Make (optional, for using Makefile commands)

## Quick Start

### 1. Clone and Setup

```bash
git clone <repository-url>
cd go-user-api
make setup
```

### 2. Configure Environment

Update the `.env` file with your database credentials:

```bash
# Database Configuration
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=go_user_api
DB_SSL_MODE=disable

# Server Configuration
SERVER_PORT=8080
SERVER_HOST=localhost

# Environment
APP_ENV=development
```

### 3. Create Database

Create a PostgreSQL database named `go_user_api`:

```sql
CREATE DATABASE go_user_api;
```

### 4. Run Migrations

```bash
make migrate-up
```

### 5. Seed Database (Optional)

```bash
make seed
```

### 6. Start the Server

```bash
make run
```

The API will be available at `http://localhost:8080`

## API Endpoints

### Health Check
- `GET /health` - Check server status

### Users
- `POST /api/v1/users` - Create a new user
- `GET /api/v1/users` - Get all users (with pagination)
- `GET /api/v1/users/:id` - Get user by ID
- `PUT /api/v1/users/:id` - Update user
- `DELETE /api/v1/users/:id` - Delete user
- `GET /api/v1/users/email/:email` - Get user by email

### Documentation
- `GET /docs` - API documentation

## API Usage Examples

### Create User

```bash
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{
    "first_name": "John",
    "last_name": "Doe",
    "email": "john.doe@example.com",
    "phone": "1234567890",
    "age": 30
  }'
```

### Get All Users

```bash
curl http://localhost:8080/api/v1/users?limit=10&offset=0
```

### Get User by ID

```bash
curl http://localhost:8080/api/v1/users/{user-id}
```

### Update User

```bash
curl -X PUT http://localhost:8080/api/v1/users/{user-id} \
  -H "Content-Type: application/json" \
  -d '{
    "first_name": "Jane",
    "age": 31
  }'
```

### Delete User

```bash
curl -X DELETE http://localhost:8080/api/v1/users/{user-id}
```

## Development

### Available Make Commands

```bash
make help                 # Show all available commands
make build               # Build the application
make run                 # Build and run the application
make dev                 # Run with hot reload (requires air)
make test                # Run tests
make test-coverage       # Run tests with coverage
make lint                # Run linter
make fmt                 # Format code
make vet                 # Vet code
make deps                # Download dependencies
make seed                # Run database seeder
make migrate-up          # Run database migrations
make migrate-down        # Rollback database migrations
```

### Hot Reload Development

Install Air for hot reload:

```bash
go install github.com/cosmtrek/air@latest
```

Then run:

```bash
make dev
```

### Running Tests

```bash
make test
```

With coverage:

```bash
make test-coverage
```

## Database Migrations

The project uses golang-migrate for database migrations.

### Install migrate CLI

```bash
# macOS
brew install golang-migrate

# Linux
curl -L https://github.com/golang-migrate/migrate/releases/download/v4.15.2/migrate.linux-amd64.tar.gz | tar xvz
sudo mv migrate /usr/local/bin/
```

### Migration Commands

```bash
make migrate-up          # Apply all migrations
make migrate-down        # Rollback all migrations
make migrate-force 1     # Force migration to version 1
```

## Docker Support

### Build Docker Image

```bash
make docker-build
```

### Run with Docker

```bash
make docker-run
```

## Configuration

The application uses environment variables for configuration. See `.env.example` for all available options.

### Key Configuration Options

- `DB_*`: Database connection settings
- `SERVER_*`: HTTP server settings
- `LOG_*`: Logging configuration
- `APP_ENV`: Application environment (development/production)

## Logging

The application provides structured logging with:

- **Console output**: For development
- **File output**: Configurable log file location
- **JSON format**: For production environments
- **Multiple log levels**: Debug, Info, Warning, Error

Logs are written to both console and file (configurable via `LOG_FILE` environment variable).

## Architecture

This project follows Domain-Driven Design (DDD) principles:

### Domain Layer
- **Entities**: Core business objects (User)
- **Interfaces**: Repository and Service contracts
- **Value Objects**: Request/Response DTOs

### Application Layer
- **Services**: Business logic implementation
- **Use Cases**: Application-specific business rules

### Infrastructure Layer
- **Database**: GORM-based PostgreSQL integration
- **Logging**: Structured logging with Logrus
- **Configuration**: Environment-based config management

### Presentation Layer
- **HTTP Handlers**: Gin-based REST API endpoints
- **Middleware**: CORS, logging, error handling
- **Routes**: API route definitions

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests for new functionality
5. Run tests and linting
6. Submit a pull request

## License

This project is licensed under the MIT License.