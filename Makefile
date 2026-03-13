APP_NAME := toolbox
MAIN_PKG := ./cmd/toolbox
BIN_DIR := bin
DIST_DIR := dist
GO := go
GOHOSTOS := $(shell $(GO) env GOHOSTOS)
ifeq ($(GOHOSTOS),windows)
EXE := .exe
else
EXE :=
endif
VERSION := $(shell tr -d ' \t\r\n' < VERSION 2>/dev/null)
TAG := v$(VERSION)
LDFLAGS := -s -w

.PHONY: help tidy fmt vet test build run clean dist

help:
	@echo "Available targets:"
	@echo "  make tidy    - tidy Go modules"
	@echo "  make fmt     - format Go code"
	@echo "  make vet     - run go vet"
	@echo "  make test    - run tests"
	@echo "  make build   - build local binary ($(BIN_DIR)/$(APP_NAME)$(EXE))"
	@echo "  make run     - run CLI locally"
	@echo "  make clean   - remove build artifacts"
	@echo "  make dist    - build cross-platform release binaries"

tidy:
	$(GO) mod tidy

fmt:
	$(GO) fmt ./...

vet:
	$(GO) vet ./...

test:
	$(GO) test ./...

build:
	@mkdir -p $(BIN_DIR)
	$(GO) build -trimpath -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/$(APP_NAME)$(EXE) $(MAIN_PKG)

run:
	$(GO) run $(MAIN_PKG)

clean:
	@rm -rf $(BIN_DIR) $(DIST_DIR)

dist:
	@mkdir $(DIST_DIR)
	GOOS=linux GOARCH=amd64 $(GO) build -trimpath -ldflags "$(LDFLAGS)" -o $(DIST_DIR)/$(APP_NAME)_linux_amd64 $(MAIN_PKG)
	GOOS=linux GOARCH=arm64 $(GO) build -trimpath -ldflags "$(LDFLAGS)" -o $(DIST_DIR)/$(APP_NAME)_linux_arm64 $(MAIN_PKG)
	GOOS=windows GOARCH=amd64 $(GO) build -trimpath -ldflags "$(LDFLAGS)" -o $(DIST_DIR)/$(APP_NAME)_windows_amd64.exe $(MAIN_PKG)
	GOOS=darwin GOARCH=amd64 $(GO) build -trimpath -ldflags "$(LDFLAGS)" -o $(DIST_DIR)/$(APP_NAME)_darwin_amd64 $(MAIN_PKG)
	GOOS=darwin GOARCH=arm64 $(GO) build -trimpath -ldflags "$(LDFLAGS)" -o $(DIST_DIR)/$(APP_NAME)_darwin_arm64 $(MAIN_PKG)
	@echo "Built release binaries in $(DIST_DIR)/ (version: $(TAG))"
