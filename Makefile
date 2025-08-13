.PHONY: build up down logs test clean

# Build all services
build:
	docker-compose build

# Start all services
up:
	docker-compose up -d

# Stop all services
down:
	docker-compose down

# View logs
logs:
	docker-compose logs -f

# Run tests
test:
	go test ./common/...
	cd data-collection && go test ./...
	cd decision-engine && go test ./...
	cd action-executor && go test ./...

# Clean up
clean:
	docker-compose down -v
	docker system prune -f

# Initialize Go modules
init-modules:
	go mod tidy
	cd data-collection && go mod tidy
	cd decision-engine && go mod tidy
	cd action-executor && go mod tidy
	cd common && go mod tidy

# Development setup
dev-setup: init-modules build up