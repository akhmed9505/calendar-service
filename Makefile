.PHONY: test format lint docker-up docker-down

# Run unit tests
test:
	go test -v ./...

# Format Go code and tidy modules
format:
	go fmt ./...
	go mod tidy

# Run linters: vet + golangci-lint
lint:
	go vet ./... && golangci-lint run ./...

# Build and start all Docker services
docker-up:
	docker compose up --build

# Stop and remove all containers and volumes
docker-down:
	docker compose down -v
