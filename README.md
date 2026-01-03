# Bookmark Management API

A RESTful API service for managing bookmarks and generating secure random passwords, built with Go, Gin, and ZeroLog.

## Features

- 🔐 **Password Generation** - Generate secure random passwords
- 🏥 **Health Check** - Service health monitoring endpoint
- 📝 **Swagger Documentation** - Interactive API documentation
- 🪵 **Structured Logging** - ZeroLog for high-performance logging
- 🔄 **Graceful Shutdown** - Proper signal handling and cleanup
- ⚙️ **Environment Configuration** - Flexible configuration via environment variables
- 🧪 **Comprehensive Testing** - Unit and endpoint tests

## Tech Stack

- **Framework**: [Gin](https://github.com/gin-gonic/gin) - HTTP web framework
- **Logging**: [ZeroLog](https://github.com/rs/zerolog) - Structured, high-performance logging
- **Documentation**: [Swag](https://github.com/swaggo/swag) - Swagger documentation generator
- **Configuration**: [envconfig](https://github.com/kelseyhightower/envconfig) - Environment variable configuration
- **Testing**: [testify](https://github.com/stretchr/testify) - Testing toolkit

## Project Structure

```
bookmark-management/
├── cmd/
│   └── main.go              # Application entry point
├── internal/
│   ├── api/                 # API layer
│   │   ├── api.go          # Engine implementation
│   │   ├── config.go       # Configuration
│   │   ├── root.go         # Dependency injection
│   │   └── router.go       # Route registration
│   ├── dto/                # Data transfer objects
│   ├── handler/            # HTTP handlers
│   │   ├── health_handler.go
│   │   └── password_handler.go
│   ├── service/            # Business logic
│   │   ├── health_service.go
│   │   └── password_service.go
│   └── test/               # Integration tests
├── pkg/
│   └── logger/             # Logger package
│       └── logger.go
├── docs/                   # Swagger documentation (generated)
├── .env.example            # Example environment variables
├── Makefile               # Build and development commands
└── README.md              # This file
```

## Getting Started

### Prerequisites

- Go 1.25 or higher
- Make (optional, for using Makefile commands)

### Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd bookmark-management
```

2. Install dependencies:
```bash
go mod download
```

3. Copy the example environment file:
```bash
cp .env.example .env
```

4. Configure your environment variables in `.env`:
```env
PORT=:8000
SERVICE_NAME=bookmark-management
INSTANCE_ID=bookmark-management
LOG_LEVEL=info
LOG_PRETTY=true
```

### Running the Application

#### Using Make:
```bash
make run
```

#### Using Go directly:
```bash
go run cmd/main.go
```

The server will start on `http://localhost:8000`

## API Endpoints

### Health Check
```
GET /api/v0/health
```
Returns the health status of the service.

**Response:**
```json
{
  "message": "healthy",
  "data": {
    "serviceName": "bookmark-management",
    "instanceId": "instance-123"
  }
}
```

### Generate Password
```
GET /api/v0/password
```
Generates a secure random password.

**Response:**
```
abcDEF1234
```

### Swagger Documentation
```
GET /swagger/index.html
```
Interactive API documentation and testing interface.

## Configuration

The application can be configured using environment variables:

| Variable | Description | Default |
|----------|-------------|---------|
| `PORT` | Server port | `:8000` |
| `SERVICE_NAME` | Service name | `bookmark-management` |
| `INSTANCE_ID` | Instance identifier | `bookmark-management` |
| `LOG_LEVEL` | Logging level (debug, info, warn, error, fatal, panic) | `info` |
| `LOG_PRETTY` | Pretty print logs (true/false) | `true` |

## Development

### Running Tests

Run all tests:
```bash
make test
```

Run tests with coverage:
```bash
make test-coverage
```

Run tests with verbose output:
```bash
make test-verbose
```

### Generate Swagger Documentation

After modifying API annotations:
```bash
make swagger
```

### Code Quality

Run linter:
```bash
make lint
```

Format code:
```bash
make fmt
```

### Building

Build the application:
```bash
make build
```

Build for production:
```bash
make build-prod
```

## Logging

The application uses ZeroLog for structured, high-performance logging.

### Log Levels

- **debug**: Detailed information for debugging
- **info**: General informational messages
- **warn**: Warning messages
- **error**: Error messages
- **fatal**: Fatal errors (application exits)
- **panic**: Panic-level errors

### Log Format

**Development** (LOG_PRETTY=true):
```
2:47AM INF Starting application instance_id=instance-123 log_level=info port=:8000 service=bookmark-management
```

**Production** (LOG_PRETTY=false):
```json
{"level":"info","time":"2026-01-03T02:47:00+07:00","caller":"cmd/main.go:28","message":"Starting application","service":"bookmark-management","instance_id":"instance-123","port":":8000","log_level":"info"}
```

## Graceful Shutdown

The application handles `SIGINT` and `SIGTERM` signals for graceful shutdown:

1. Receives shutdown signal
2. Stops accepting new connections
3. Waits up to 5 seconds for in-flight requests to complete
4. Shuts down cleanly

Press `Ctrl+C` once for graceful shutdown, twice to force quit.

## Testing

The project includes:

- **Unit Tests**: Testing individual components in isolation
- **Handler Tests**: Testing HTTP handlers with mocked services
- **Endpoint Tests**: Integration tests for API endpoints

Run specific test packages:
```bash
go test ./internal/handler/...
go test ./internal/service/...
go test ./internal/test/endpoint/...
```

## Docker Support

Build Docker image:
```bash
make docker-build
```

Run with Docker:
```bash
make docker-run
```

## Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License.

## Contact

For questions or support, please contact the development team.
