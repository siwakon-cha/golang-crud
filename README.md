# Menu CRUD API

A RESTful API for managing restaurant menu items built with Go, Fiber, PostgreSQL, and Goose migrations.

## Project Structure

```
golang-crud/
├── cmd/
│   ├── server/         # HTTP server entry point
│   └── migration/      # Database migration tool
├── internal/
│   ├── config/         # Configuration management
│   ├── dto/           # Data Transfer Objects
│   ├── handler/       # HTTP handlers
│   │   └── http/
│   ├── middleware/    # HTTP middleware
│   ├── repository/    # Data access layer
│   ├── router/        # Route definitions
│   └── service/       # Business logic
├── pkg/
│   ├── database/      # Database connection utilities
│   ├── errors/        # Error handling utilities
│   ├── logger/        # Logging utilities
│   └── validator/     # Validation utilities
├── migrations/        # Goose SQL migrations
├── .env.example       # Environment variables template
├── docker-compose.yml # Docker services configuration
├── Makefile          # Build and development commands
└── go.mod            # Go module dependencies
```

## Features

- ✅ RESTful API with CRUD operations
- ✅ PostgreSQL database with connection pooling
- ✅ Database migrations using Goose
- ✅ Structured logging with Zerolog
- ✅ Environment-based configuration
- ✅ Middleware (CORS, Logger, Recovery)
- ✅ Error handling
- ✅ Pagination and filtering
- ✅ Docker support
- ✅ Comprehensive unit tests with 90%+ coverage
- ✅ Mocks and test fixtures
- ✅ CI/CD with GitHub Actions

## Technology Stack

- **Framework**: [Fiber v2](https://gofiber.io/) (Express-inspired web framework)
- **Database**: PostgreSQL 16
- **Database Driver**: pgx/v5
- **Migration**: [Goose](https://github.com/pressly/goose)
- **Logger**: Zerolog
- **Config**: godotenv

## Prerequisites

- Go 1.24 or higher
- PostgreSQL 16
- Docker and Docker Compose (optional)
- Make (optional, for using Makefile commands)

## Getting Started

### 1. Clone the repository

```bash
cd golang-crud
```

### 2. Set up environment variables

```bash
cp .env.example .env
```

Edit `.env` file with your configuration:

```env
APP_PORT=8080
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=menu_crud_db
```

### 3. Start PostgreSQL (using Docker)

```bash
make docker-up
# or
docker-compose up -d
```

### 4. Install dependencies

```bash
make deps
# or
go mod download
```

### 5. Run migrations

```bash
make migrate-up
# or
go run cmd/migration/main.go up
```

### 6. Run the application

```bash
make run
# or
go run cmd/server/main.go
```

The API will be available at `http://localhost:8080`

## API Endpoints

### Health Check

```
GET /health
```

### Menus

| Method | Endpoint           | Description              |
|--------|-------------------|--------------------------|
| GET    | /api/v1/menus     | List all menus (with pagination) |
| GET    | /api/v1/menus/:id | Get menu by ID           |
| POST   | /api/v1/menus     | Create new menu          |
| PUT    | /api/v1/menus/:id | Update menu              |
| DELETE | /api/v1/menus/:id | Delete menu              |

### Query Parameters (List)

- `page` - Page number (default: 1)
- `page_size` - Items per page (default: 10, max: 100)
- `sort_by` - Sort field (default: created_at)
- `sort_dir` - Sort direction: asc/desc (default: desc)
- `search` - Search by name
- `category` - Filter by category

### Request Examples

#### Create Menu

```bash
curl -X POST http://localhost:8080/api/v1/menus \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Pad Thai",
    "description": "Traditional Thai stir-fried noodles",
    "price": 120.00,
    "category": "Main Course",
    "is_available": true
  }'
```

#### List Menus

```bash
curl "http://localhost:8080/api/v1/menus?page=1&page_size=10&category=Main%20Course"
```

#### Get Menu by ID

```bash
curl http://localhost:8080/api/v1/menus/1
```

#### Update Menu

```bash
curl -X PUT http://localhost:8080/api/v1/menus/1 \
  -H "Content-Type: application/json" \
  -d '{
    "price": 130.00,
    "is_available": false
  }'
```

#### Delete Menu

```bash
curl -X DELETE http://localhost:8080/api/v1/menus/1
```

## Database Migrations

### Create new migration

```bash
make migrate-create NAME=add_new_table
# or
goose -dir ./migrations create add_new_table sql
```

### Check migration status

```bash
make migrate-status
```

### Rollback migration

```bash
make migrate-down
```

### Reset database

```bash
make migrate-reset
```

## Development

### Install development tools

```bash
make install-tools
```

This will install:
- `goose` - Migration tool
- `air` - Hot reload tool

### Run with hot reload

```bash
make dev
# or
air
```

### Build the application

```bash
make build
```

Binaries will be created in `./bin/` directory.

## Testing

### Run all tests

```bash
make test
# or
go test -v ./...
```

### Run tests with coverage

```bash
make test-coverage
# or
go test -v -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html
```

### Test coverage summary

| Package | Coverage |
|---------|----------|
| internal/dto | 100% |
| internal/handler/http | 100% |
| internal/middleware | 100% |
| pkg/errors | 100% |
| internal/service | 90% |
| internal/config | 75% |

### Test structure

- **Unit tests**: Service, Handler, Middleware, DTO
- **Mocks**: Repository and Service mocks using testify/mock
- **Fixtures**: Reusable test data in `test/fixtures`
- **Table-driven tests**: Comprehensive test cases

See [TESTING.md](TESTING.md) for detailed testing guide.

## Docker

### Start all services

```bash
make docker-up
```

### Stop all services

```bash
make docker-down
```

### View logs

```bash
make docker-logs
```

## Project Commands

See all available commands:

```bash
make help
```

## Configuration

Configuration is managed through environment variables. See `.env.example` for all available options.

### Key Configuration Options

- `APP_NAME` - Application name
- `APP_ENV` - Environment (development/production)
- `APP_PORT` - HTTP server port
- `DB_*` - Database connection settings
- `LOG_LEVEL` - Logging level (debug/info/warn/error)
- `LOG_FORMAT` - Log format (json/console)

## License

MIT License

## Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request
