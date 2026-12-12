BINARY_NAME = alerts
BUILD_PATH = bin/$(BINARY_NAME)
MAIN_PATH = .

ifeq ($(OS),Windows_NT)
BUILD_PATH = bin/$(BINARY_NAME).exe
endif

.PHONY: build setup tidy clean run dev generate test check

build:
	@go build -o $(BUILD_PATH) $(MAIN_PATH)

setup:
	@go mod download
	@go install github.com/air-verse/air@latest
	@go install github.com/a-h/templ/cmd/templ@$(shell go list -m -f '{{.Version}}' github.com/a-h/templ)

tidy:
	@go mod tidy

clean:
	@rm -f $(BUILD_PATH)

run: build
	@$(BUILD_PATH)

generate:
	@templ fmt app/desk/views
	@templ generate -path app/desk/views
	@for file in app/desk/views/*_templ.go; do \
		mv "$$file" "$${file%_templ.go}.go"; \
	done

dev:
	@air -c .air.toml

test:
	@go test -race ./...

check: test
	@go vet ./...
	@golangci-lint run ./...
