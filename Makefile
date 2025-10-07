# Variables
BINARY_NAME=daemon
BUILD_DIR=bin
CMD_DIR=./cmd/daemon
GO=go
GOFLAGS=-v

# Informations de version
VERSION?=dev
GIT_COMMIT=$(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD_TIME=$(shell date -u '+%Y-%m-%d_%H:%M:%S')

# Flags de compilation
LDFLAGS=-ldflags "-X main.Version=$(VERSION) -X main.GitCommit=$(GIT_COMMIT) -X main.BuildTime=$(BUILD_TIME)"

.PHONY: all build clean test run help install deps

all: clean build ## Build le projet

build: ## Build le binaire dans ./bin
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	$(GO) build $(GOFLAGS) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) $(CMD_DIR)
	@echo "Built: $(BUILD_DIR)/$(BINARY_NAME)"

build-linux: ## Cross-compile pour Linux
	@echo "Building for Linux..."
	@mkdir -p $(BUILD_DIR)
	GOOS=linux GOARCH=amd64 $(GO) build $(GOFLAGS) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 $(CMD_DIR)

build-windows: ## Cross-compile pour Windows
	@echo "Building for Windows..."
	@mkdir -p $(BUILD_DIR)
	GOOS=windows GOARCH=amd64 $(GO) build $(GOFLAGS) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe $(CMD_DIR)

build-mac: ## Cross-compile pour macOS
	@echo "Building for macOS..."
	@mkdir -p $(BUILD_DIR)
	GOOS=darwin GOARCH=amd64 $(GO) build $(GOFLAGS) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64 $(CMD_DIR)

build-all: build-linux build-windows build-mac ## Build pour toutes les plateformes

run: build ## Build et lance l'application
	@echo "Running $(BINARY_NAME)..."
	./$(BUILD_DIR)/$(BINARY_NAME)

clean: ## Nettoie les fichiers de build
	@echo "Cleaning..."
	@rm -rf $(BUILD_DIR)
	@$(GO) clean

test: ## Lance les tests
	@echo "Running tests..."
	$(GO) test -v -race -coverprofile=coverage.out ./...

test-coverage: test ## Affiche la couverture de tests
	$(GO) tool cover -html=coverage.out

deps: ## Télécharge les dépendances
	@echo "Downloading dependencies..."
	$(GO) mod download
	$(GO) mod verify

tidy: ## Nettoie go.mod et go.sum
	$(GO) mod tidy

install: build ## Installe le binaire dans $GOPATH/bin
	@echo "Installing $(BINARY_NAME)..."
	$(GO) install $(LDFLAGS) $(CMD_DIR)

fmt: ## Formate le code
	@echo "Formatting code..."
	$(GO) fmt ./...

lint: ## Lance le linter (nécessite golangci-lint)
	@echo "Running linter..."
	golangci-lint run ./...

vet: ## Lance go vet
	@echo "Running go vet..."
	$(GO) vet ./...

check: fmt vet lint test ## Lance tous les checks

docker-build: ## Build l'image Docker
	docker build -t $(BINARY_NAME):$(VERSION) .

help: ## Affiche l'aide
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

# Target par défaut si on tape juste "make"
.DEFAULT_GOAL := help