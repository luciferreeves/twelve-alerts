BINARY_NAME = alerts
BUILD_PATH = bin/$(BINARY_NAME)
MAIN_PATH = ./$(BINARY_NAME)

ifeq ($(OS),Windows_NT)
BUILD_PATH = bin/$(BINARY_NAME).exe
endif

.PHONY: build setup tidy clean run dev test check

build:
	@go build -o $(BUILD_PATH) $(MAIN_PATH)

setup:
	@go mod download
	@go install github.com/air-verse/air@latest

tidy:
	@go mod tidy

clean:
	@rm -f $(BUILD_PATH)

run: build
	@$(BUILD_PATH)

dev:
	@air -c .air.toml

test:
	@go test -race ./...

check: test
	@go vet ./...
	@golangci-lint run ./...
