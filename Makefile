# Makefile for MarketFlow

.PHONY: build run test clean docker-build docker-run dev-up dev-down

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod

# Binary names
API_BINARY=marketflow
GENERATOR_BINARY=generator

# Build the application
build:
	$(GOBUILD) -o bin/$(API_BINARY) cmd/api/main.go
	$(GOBUILD) -o bin/$(GENERATOR_BINARY) cmd/generator/main.go

# Run the API server
run: build
	./bin/$(API_BINARY)

# Run the generator
run-generator: build
	./bin/$(GENERATOR_BINARY)

# Run tests
test:
	$(GOTEST) -v ./...

# Clean build artifacts
clean:
	$(GOCLEAN)
	rm -rf bin/

# Download dependencies
deps:
	$(GOMOD) download
	$(GOMOD) tidy

# Build Docker image
docker-build:
	docker build -t marketflow:latest .

# Run with Docker
docker-run: docker-build
	docker run -p 8080:8080 marketflow:latest

# Start development environment (PostgreSQL + Redis + MarketFlow)
dev-up:
	docker-compose up -d postgres redis
	@echo "Waiting for services to be ready..."
	@sleep 10
	docker-compose up marketflow

# Start development environment with exchange emulators
dev-up-live:
	docker-compose --profile live up -d

# Stop development environment
dev-down:
	docker-compose down

# View logs
logs:
	docker-compose logs -f marketflow

# Help
help:
	@echo "Available targets:"
	@echo "  build         - Build the application binaries"
	@echo "  run           - Build and run the API server"
	@echo "  run-generator - Build and run the test data generator"
	@echo "  test          - Run tests"
	@echo "  clean         - Clean build artifacts"
	@echo "  deps          - Download and tidy dependencies"
	@echo "  docker-build  - Build Docker image"
	@echo "  docker-run    - Build and run Docker container"
	@echo "  dev-up        - Start development environment"
	@echo "  dev-up-live   - Start development environment with exchanges"
	@echo "  dev-down      - Stop development environment"
	@echo "  logs          - View application logs"
	@echo "  help          - Show this help message"