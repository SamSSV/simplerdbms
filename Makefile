# ---- Project ----
APP_NAME := simplerdbms
CMD_PATH := ./cmd/$(APP_NAME)
BIN_DIR := bin
BINARY := $(BIN_DIR)/$(APP_NAME)

# ---- Go ----
GO := go
GOFMT := gofmt
GOLINT := golangci-lint

# ---- Build flags ----
LDFLAGS := -ldflags="-s -w"

# ---- Default target ----
.PHONY: help
help:
	@echo "Available targets:"
	@echo "  make build        - Build binary"
	@echo "  make run          - Run app"
	@echo "  make test         - Run unit tests"
	@echo "  make test-int     - Run integration tests"
	@echo "  make test-e2e     - Run e2e tests"
	@echo "  make lint         - Run linter"
	@echo "  make fmt          - Format code"
	@echo "  make vet          - Run go vet"
	@echo "  make clean        - Clean build artifacts"
	@echo "  make deps         - Download dependencies"

# ---- Build ----
.PHONY: build
build:
	mkdir -p $(BIN_DIR)
	$(GO) build $(LDFLAGS) -o $(BINARY) $(CMD_PATH)

# ---- Run ----
.PHONY: run
run:
	$(GO) run $(CMD_PATH)

# ---- Tests ----
.PHONY: test
test:
	$(GO) test ./... -v

.PHONY: test-int
test-int:
	$(GO) test ./test/integration/... -v

.PHONY: test-e2e
test-e2e:
	$(GO) test ./test/e2e/... -v

# ---- Coverage ----
.PHONY: coverage
coverage:
	$(GO) test ./... -coverprofile=coverage.out
	$(GO) tool cover -html=coverage.out

# ---- Linting / Formatting ----
.PHONY: lint
lint:
	$(GOLINT) run

.PHONY: fmt
fmt:
	$(GOFMT) -w .

.PHONY: vet
vet:
	$(GO) vet ./...

# ---- Dependencies ----
.PHONY: deps
deps:
	$(GO) mod tidy
	$(GO) mod download

# ---- Clean ----
.PHONY: clean
clean:
	rm -rf $(BIN_DIR) coverage.out

# ---- Dev helpers ----
.PHONY: dev
dev: fmt vet lint test

# ---- Docker (optional) ----
.PHONY: docker-build
docker-build:
	docker build -t $(APP_NAME):latest .

.PHONY: docker-run
docker-run:
	docker run --rm -it $(APP_NAME):latest

