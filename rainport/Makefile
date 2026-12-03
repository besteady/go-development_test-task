BIN_DIR := $(CURDIR)/bin
GOLANGCI_LINT_VERSION := v2.15.0
GOLANGCI_LINT := $(BIN_DIR)/golangci-lint

.PHONY: test unit-tests e2e-tests run lint lint-fix

test: unit-tests e2e-tests

unit-tests:
	go test ./...

e2e-tests: lint
	python3 e2e-tests/run.py

run:
	go run ./internal/cmd/server

# Install binary locally if it doesn't exist
$(GOLANGCI_LINT):
	@mkdir -p $(BIN_DIR)
	curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $(BIN_DIR) $(GOLANGCI_LINT_VERSION)

lint: $(GOLANGCI_LINT)
	$(GOLANGCI_LINT) run ./...

lint-fix: $(GOLANGCI_LINT)
	$(GOLANGCI_LINT) run --fix ./...
