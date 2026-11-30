APP_NAME := serviceride-backend
APP_PATH := ./cmd/api
BUILD_DIR := ./build

.PHONY: run build test cover vet docker-build docker-up docker-down docker-logs clean

run:
	go run $(APP_PATH)

build:
	mkdir -p $(BUILD_DIR)
	go build -trimpath -o $(BUILD_DIR)/$(APP_NAME) $(APP_PATH)

test:
	go test ./...

cover:
	mkdir -p $(BUILD_DIR)
	go test -coverprofile=$(BUILD_DIR)/coverage.out ./...
	go tool cover -func=$(BUILD_DIR)/coverage.out

vet:
	go vet ./...

docker-build:
	docker compose -f compose.yml build

docker-up:
	docker compose -f compose.yml up -d --build

docker-down:
	docker compose -f compose.yml down

docker-logs:
	docker compose -f compose.yml logs -f api

clean:
	rm -rf $(BUILD_DIR)
