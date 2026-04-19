APP_NAME = mlite-api
BUILD_DIR = ./bin
CMD_DIR = ./cmd/api
MIGRATE_DIR = ./migrations

.PHONY: all build run test clean deps lint migrate-up migrate-down

all: deps build

## Build the binary
build:
	@echo "Building $(APP_NAME)..."
	@mkdir -p $(BUILD_DIR)
	go build -ldflags="-s -w" -o $(BUILD_DIR)/$(APP_NAME) $(CMD_DIR)/main.go

## Run in development mode
run:
	go run $(CMD_DIR)/main.go

## Run all tests
test:
	go test -v -race -cover ./...

## Clean build artifacts
clean:
	@echo "Cleaning..."
	@rm -rf $(BUILD_DIR)
	go clean ./...

## Download and tidy dependencies
deps:
	go mod download
	go mod tidy

## Run golangci-lint
lint:
	golangci-lint run ./...

## Run all pending migrations (up)
migrate-up:
	go run -tags 'mysql' github.com/golang-migrate/migrate/v4/cmd/migrate \
		-path $(MIGRATE_DIR) \
		-database "mysql://$${MYSQLUSER}:$${MYSQLPASSWORD}@tcp($${MYSQLHOST}:$${MYSQLPORT})/$${MYSQLDATABASE}" \
		up

## Roll back the last migration (down)
migrate-down:
	go run -tags 'mysql' github.com/golang-migrate/migrate/v4/cmd/migrate \
		-path $(MIGRATE_DIR) \
		-database "mysql://$${MYSQLUSER}:$${MYSQLPASSWORD}@tcp($${MYSQLHOST}:$${MYSQLPORT})/$${MYSQLDATABASE}" \
		down 1

## Build Docker image
docker-build:
	docker build -t $(APP_NAME):latest -f docker/Dockerfile .

## Start Docker Compose stack
docker-up:
	docker-compose -f docker/docker-compose.yml up -d

## Stop Docker Compose stack
docker-down:
	docker-compose -f docker/docker-compose.yml down
