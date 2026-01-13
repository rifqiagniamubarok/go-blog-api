.PHONY: run seed migrate build help

# Run the application
run:
	@echo "Starting application..."
	@go run main.go

# Run database migrations
migrate:
	@echo "Running database migrations..."
	@go run main.go -migrate

# Run database seeder
seed:
	@echo "Running database seeder..."
	@go run main.go -seed

# Build the application
build:
	@echo "Building application..."
	@go build -o bin/go-blog main.go

# Show help
help:
	@echo "Available commands:"
	@echo "  make run     - Run the application"
	@echo "  make migrate - Run database migrations"
	@echo "  make seed    - Run database seeder"
	@echo "  make build   - Build the application"
	@echo "  make help    - Show this help message"
