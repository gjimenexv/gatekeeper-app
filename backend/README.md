# Gatekeeper Backend

Go-based backend API for the Gatekeeper application.

## Setup

1. Install Go 1.21 or higher
2. Install PostgreSQL
3. Copy `.env.example` to `.env` and configure
4. Run `go mod download` to install dependencies
5. Create database: `createdb gatekeeper`
6. Run the application: `go run main.go`

## API Documentation

See the main README.md for complete API documentation.

## Development

```bash
# Run with hot reload (install air first: go install github.com/cosmtrek/air@latest)
air

# Run tests
go test ./...

# Format code
go fmt ./...
```

## Project Structure

- `config/` - Configuration management
- `controllers/` - Request handlers
- `database/` - Database connection and migrations
- `middleware/` - HTTP middleware
- `models/` - Data models
- `routes/` - API route definitions
- `services/` - Business logic
- `utils/` - Helper functions
