APP_NAME := simplerdbms
MAIN_PKG := .
BIN_DIR := bin
BINARY := $(BIN_DIR)/$(APP_NAME)

GO := go
GOFMT := gofmt

.PHONY: help
help:
	@echo "Available targets:"
	@echo "  make build      - Build binary"
	@echo "  make run        - Run CLI help"
	@echo "  make test       - Run all tests"
	@echo "  make test-int   - Run integration tests"
	@echo "  make test-e2e   - Run end-to-end tests"
	@echo "  make lint       - Run go vet"
	@echo "  make fmt        - Format code"
	@echo "  make clean      - Remove build artifacts"
	@echo "  make deps       - Tidy module state"

.PHONY: build
build:
	mkdir -p $(BIN_DIR)
	$(GO) build -o $(BINARY) $(MAIN_PKG)

.PHONY: run
run:
	$(GO) run $(MAIN_PKG) --help

.PHONY: test
test:
	$(GO) test ./cmd
# 	./scripts/test.sh

.PHONY: test-int
test-int:
	$(GO) test ./test/integration/... -v

.PHONY: test-e2e
test-e2e:
	$(GO) test ./test/e2e/... -v

.PHONY: coverage
coverage:
	$(GO) test ./... -coverprofile=coverage.out
	$(GO) tool cover -func=coverage.out

.PHONY: lint
lint:
	./scripts/lint.sh

.PHONY: fmt
fmt:
	$(GOFMT) -w .

.PHONY: clean
clean:
	rm -rf $(BIN_DIR) coverage.out

.PHONY: deps
deps:
	$(GO) mod tidy

.PHONY: dev
dev: fmt lint test