# URL Shortener

A scalable URL shortener service built with Go-kit, PostgreSQL, and Redis following clean architecture principles.

## Features

- **Clean Architecture**: Separation of concerns with domain, service, infrastructure, and transport layers
- **Go-kit Framework**: Microservice toolkit with structured endpoints and middleware
- **PostgreSQL**: Persistent storage for URL mappings with **GORM** ORM
- **Redis**: Caching layer for improved performance
- **Docker Support**: Easy deployment with Docker and Docker Compose
- **Custom Short Codes**: Support for custom short codes
- **URL Expiration**: Optional URL expiration functionality
- **Click Tracking**: Track click counts for analytics
- **Health Checks**: Built-in health check endpoint
- **ORM Benefits**: GORM provides auto-migrations, associations, and convenient query builders

## Architecture

```
├── cmd/                    # Application entry point
├── internal/
│   ├── domain/            # Domain entities and interfaces
│   ├── service/           # Business logic and go-kit endpoints
│   ├── infrastructure/    # Database and cache implementations
│   │   ├── database/      # PostgreSQL repository with GORM
│   │   │   └── models/    # GORM models
│   │   └── redis/         # Redis cache repository
│   ├── transport/         # HTTP transport layer
│   │   └── http/          # HTTP handlers and middleware
│   └── config/            # Configuration management
├── Dockerfile             # Docker container definition
├── docker-compose.yml     # Multi-container setup
└── README.md
```

## Getting Started

### Prerequisites

- Go 1.21 or later
- PostgreSQL 12+
- Redis 6+
- Docker and Docker Compose (optional)

### Using Docker Compose (Recommended)

1. Clone the repository:

```bash
git clone <repository-url>
cd url-shortener
```

2. Start all services:

```bash
docker-compose up -d
```

3. The application will be available at `http://localhost:8080`

### Manual Setup

1. Install dependencies:

```bash
go mod download
```

2. Set up PostgreSQL and Redis instances

3. Copy and configure environment variables:

```bash
cp env.example .env
# Edit .env with your configuration
```

4. Run the application:

```bash
go run cmd/main.go
```

## API Endpoints

### Create Short URL

```bash
POST /api/urls
Content-Type: application/json

{
  "original_url": "https://example.com/very/long/url",
  "custom_code": "custom123",  // optional
  "expires_at": "2024-12-31T23:59:59Z"  // optional
}
```

### Redirect to Original URL

```bash
GET /{shortCode}
```

Redirects to the original URL and increments click count.

### Get URL Statistics

```bash
GET /api/urls/{id}
```

### Update URL

```bash
PUT /api/urls/{id}
Content-Type: application/json

{
  "original_url": "https://updated-example.com",
  "expires_at": "2025-12-31T23:59:59Z"  // optional
}
```

### Delete URL

```bash
DELETE /api/urls/{id}
```

### Health Check

```bash
GET /health
```

## Configuration

The application uses environment variables for configuration:

| Variable                | Description                     | Default                 |
| ----------------------- | ------------------------------- | ----------------------- |
| `SERVER_PORT`           | HTTP server port                | `8080`                  |
| `DATABASE_HOST`         | PostgreSQL host                 | `localhost`             |
| `DATABASE_PORT`         | PostgreSQL port                 | `5432`                  |
| `DATABASE_USERNAME`     | PostgreSQL username             | `postgres`              |
| `DATABASE_PASSWORD`     | PostgreSQL password             | `password`              |
| `DATABASE_NAME`         | PostgreSQL database name        | `urlshortener`          |
| `REDIS_HOST`            | Redis host                      | `localhost`             |
| `REDIS_PORT`            | Redis port                      | `6379`                  |
| `APP_BASE_URL`          | Base URL for short links        | `http://localhost:8080` |
| `APP_SHORT_CODE_LENGTH` | Length of generated short codes | `6`                     |

## Example Usage

### Create a short URL

```bash
curl -X POST http://localhost:8080/api/urls \
  -H "Content-Type: application/json" \
  -d '{
    "original_url": "https://github.com/go-kit/kit",
    "custom_code": "gokit"
  }'
```

Response:

```json
{
  "url": {
    "id": "123e4567-e89b-12d3-a456-426614174000",
    "original_url": "https://github.com/go-kit/kit",
    "short_code": "gokit",
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T00:00:00Z",
    "click_count": 0,
    "is_active": true
  }
}
```

### Use the short URL

```bash
curl -L http://localhost:8080/gokit
# Redirects to https://github.com/go-kit/kit
```

## Development

### Database Management with GORM

This project uses GORM for database operations, which provides:

- **Auto-migration**: Database schema is automatically created and updated
- **Type-safe operations**: Compile-time checks for database operations
- **Query builder**: Intuitive and chainable query interface
- **Associations**: Easy handling of relationships between models
- **Hooks**: Before/After callbacks for database operations

The database schema is automatically migrated when the application starts.

### Running Tests

```bash
go test ./...
```

### Building for Production

```bash
CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main cmd/main.go
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request

## License

This project is licensed under the MIT License.
