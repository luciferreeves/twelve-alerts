BINARY_NAME = alerts
BUILD_PATH = bin/$(BINARY_NAME)
MAIN_PATH = .
VIEWS_PATH = app/desk/views
VIEWS = $(wildcard $(VIEWS_PATH)/*.templ)
GENERATED = $(shell echo $(VIEWS:.templ=.go) | tr ' ' ',')
TOOLS_PATH = bin/tools
TEMPL_VERSION = $(shell go list -m -f '{{.Version}}' github.com/a-h/templ)

export GOBIN := $(abspath $(TOOLS_PATH))

ifeq ($(OS),Windows_NT)
BUILD_PATH = bin/$(BINARY_NAME).exe
EXE = .exe
endif

AIR = $(TOOLS_PATH)/air$(EXE)
TEMPL = $(TOOLS_PATH)/templ$(EXE)
LINTER = $(TOOLS_PATH)/golangci-lint$(EXE)

.PHONY: build setup tidy clean run dev generate test check lint

build:
	@go build -o $(BUILD_PATH) $(MAIN_PATH)

setup: $(AIR) $(TEMPL)
	@go mod download

$(AIR):
	@go install github.com/air-verse/air@latest

$(TEMPL): go.mod
	@go install github.com/a-h/templ/cmd/templ@$(TEMPL_VERSION)

tidy:
	@go mod tidy

clean:
	@rm -f $(BUILD_PATH)

run: build
	@$(BUILD_PATH)

generate: $(TEMPL)
	@$(TEMPL) fmt $(VIEWS_PATH)
	@set -e; cd $(VIEWS_PATH); \
	for source in *.templ; do \
		output="$${source%.templ}.go"; \
		"$(abspath $(TEMPL))" generate -f "$$source" -stdout > "$$output.tmp"; \
		if cmp -s "$$output.tmp" "$$output"; then \
			rm "$$output.tmp"; \
		else \
			mv "$$output.tmp" "$$output"; \
		fi; \
	done

dev: $(AIR) $(TEMPL)
	@$(AIR) -c .air.toml -build.exclude_file "$(GENERATED)"

test:
	@go test -race ./...

$(LINTER):
	@go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest

lint: $(LINTER)
	@$(LINTER) run ./...

check: test lint
	@go vet ./...
