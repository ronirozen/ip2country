-include .env

PORT ?= 8080
APP_NAME=ip2country
DOCKER_TAG=latest

# Default target
all: test build

# Run unit and integration tests
test:
	@echo "Running tests..."
	go test ./... -v

# Build the binary locally
build:
	@echo "Building binary..."
	go build -o bin/$(APP_NAME) cmd/server/main.go

# Run locally (uses .env)
run: build
	@echo "Running server..."
	./bin/$(APP_NAME)

# Build the Docker image
docker:
	@echo "Building Docker image..."
	docker build -t $(APP_NAME):$(DOCKER_TAG) .

# Run the Docker container
run-docker: docker
	@echo "Running Docker container on port $(PORT)..."
	docker run -p $(PORT):$(PORT) --env-file .env --rm $(APP_NAME):$(DOCKER_TAG)

clean:
	@echo "Cleaning up..."
	rm -rf bin/
	go clean