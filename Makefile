APP_NAME := serviceride-backend
APP_PATH := ./cmd/api
BUILD_DIR := ./build

.PHONY: run build test cover vet docker-build docker-run clean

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
	docker build -t $(APP_NAME):local .

docker-run: docker-build
	docker run --rm -p 8080:8080 $(APP_NAME):local

clean:
	rm -rf $(BUILD_DIR)
