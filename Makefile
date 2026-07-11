.PHONY: build run test clean docker-build docker-run tidy

APP_NAME := user-management
BUILD_DIR := ./build
MAIN_PATH := ./cmd/main.go

build:
	@echo "Building $(APP_NAME)..."
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 go build -ldflags="-s -w" -o $(BUILD_DIR)/$(APP_NAME) $(MAIN_PATH)

run: build
	@echo "Running $(APP_NAME)..."
	$(BUILD_DIR)/$(APP_NAME)

test:
	@echo "Running tests..."
	go test -v -race -count=1 ./...

clean:
	@echo "Cleaning..."
	@rm -rf $(BUILD_DIR)

tidy:
	@echo "Tidying modules..."
	go mod tidy

docker-build:
	@echo "Building Docker image..."
	docker build -t $(APP_NAME):latest -f Dockerfile .

docker-run:
	@echo "Running Docker container..."
	docker run --rm -p 8080:8080 \
		-e JWT_SECRET_KEY=changeme \
		-e DB_HOST=host.docker.internal \
		-e REDIS_ADDR=host.docker.internal:6379 \
		$(APP_NAME):latest

lint:
	@echo "Linting..."
	golangci-lint run ./...
