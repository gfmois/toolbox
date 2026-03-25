APP_NAME := toolbox
MAIN_PKG := ./cmd/toolbox
BIN_DIR := bin
DIST_DIR := dist
GO := go
GOHOSTOS := $(shell $(GO) env GOHOSTOS)
VERSION := $(strip $(file < VERSION))
TAG := v$(VERSION)
LDFLAGS := -s -w -X toolbox-cli/internal/config.version=$(VERSION)

ifeq ($(GOHOSTOS),windows)
SHELL := powershell.exe
.SHELLFLAGS := -NoProfile -Command
EXE := .exe
MKDIR_P = New-Item -ItemType Directory -Force -Path '$(1)' | Out-Null
RM_RF = if (Test-Path '$(1)') { Remove-Item -Recurse -Force '$(1)' }
else
EXE :=
MKDIR_P = mkdir -p '$(1)'
RM_RF = rm -rf '$(1)'
endif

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
	@$(call MKDIR_P,$(BIN_DIR))
	$(GO) build -trimpath -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/$(APP_NAME)$(EXE) $(MAIN_PKG)

run:
	$(GO) run $(MAIN_PKG) $(ARGS)

clean:
	@$(call RM_RF,$(BIN_DIR))
	@$(call RM_RF,$(DIST_DIR))

ifeq ($(GOHOSTOS),windows)
dist:
	@$(call MKDIR_P,$(DIST_DIR))
	$$env:GOOS='linux'; $$env:GOARCH='amd64'; $(GO) build -trimpath -ldflags "$(LDFLAGS)" -o $(DIST_DIR)/$(APP_NAME)_linux_amd64 $(MAIN_PKG)
	$$env:GOOS='linux'; $$env:GOARCH='arm64'; $(GO) build -trimpath -ldflags "$(LDFLAGS)" -o $(DIST_DIR)/$(APP_NAME)_linux_arm64 $(MAIN_PKG)
	$$env:GOOS='windows'; $$env:GOARCH='amd64'; $(GO) build -trimpath -ldflags "$(LDFLAGS)" -o $(DIST_DIR)/$(APP_NAME)_windows_amd64.exe $(MAIN_PKG)
	$$env:GOOS='darwin'; $$env:GOARCH='amd64'; $(GO) build -trimpath -ldflags "$(LDFLAGS)" -o $(DIST_DIR)/$(APP_NAME)_darwin_amd64 $(MAIN_PKG)
	$$env:GOOS='darwin'; $$env:GOARCH='arm64'; $(GO) build -trimpath -ldflags "$(LDFLAGS)" -o $(DIST_DIR)/$(APP_NAME)_darwin_arm64 $(MAIN_PKG)
	@echo "Built release binaries in $(DIST_DIR)/ (version: $(TAG))"
else
dist:
	@$(call MKDIR_P,$(DIST_DIR))
	GOOS=linux GOARCH=amd64 $(GO) build -trimpath -ldflags "$(LDFLAGS)" -o $(DIST_DIR)/$(APP_NAME)_linux_amd64 $(MAIN_PKG)
	GOOS=linux GOARCH=arm64 $(GO) build -trimpath -ldflags "$(LDFLAGS)" -o $(DIST_DIR)/$(APP_NAME)_linux_arm64 $(MAIN_PKG)
	GOOS=windows GOARCH=amd64 $(GO) build -trimpath -ldflags "$(LDFLAGS)" -o $(DIST_DIR)/$(APP_NAME)_windows_amd64.exe $(MAIN_PKG)
	GOOS=darwin GOARCH=amd64 $(GO) build -trimpath -ldflags "$(LDFLAGS)" -o $(DIST_DIR)/$(APP_NAME)_darwin_amd64 $(MAIN_PKG)
	GOOS=darwin GOARCH=arm64 $(GO) build -trimpath -ldflags "$(LDFLAGS)" -o $(DIST_DIR)/$(APP_NAME)_darwin_arm64 $(MAIN_PKG)
	@echo "Built release binaries in $(DIST_DIR)/ (version: $(TAG))"
endif
