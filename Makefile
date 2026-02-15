.PHONY: help build test clean docker-build docker-push helm-package lint fmt vet

# Variables
APP_NAME := k8s-healing-agent
VERSION := $(shell git describe --tags --always --dirty)
DOCKER_REGISTRY := ghcr.io
DOCKER_IMAGE := $(DOCKER_REGISTRY)/subbaramireddyk/$(APP_NAME)
HELM_CHART := deploy/helm/$(APP_NAME)

help: ## Display this help
	@awk 'BEGIN {FS = ":.*##"; printf "\nUsage:\n  make \033[36m<target>\033[0m\n"} /^[a-zA-Z_-]+:.*?##/ { printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2 } /^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) } ' $(MAKEFILE_LIST)

##@ Development

fmt: ## Format Go code
	go fmt ./...

vet: ## Run go vet
	go vet ./...

lint: fmt vet ## Run all linters
	@echo "Linting complete"

test: ## Run tests
	go test -v -race -coverprofile=coverage.out ./...

build: ## Build the binary
	CGO_ENABLED=0 go build -ldflags="-w -s -X main.version=$(VERSION)" -o bin/$(APP_NAME) ./cmd/agent

clean: ## Clean build artifacts
	rm -rf bin/
	rm -f coverage.out

run: ## Run the application locally
	go run ./cmd/agent --config config/config.example.yaml

##@ Docker

docker-build: ## Build Docker image
	docker build -t $(DOCKER_IMAGE):$(VERSION) -t $(DOCKER_IMAGE):latest .

docker-push: docker-build ## Push Docker image
	docker push $(DOCKER_IMAGE):$(VERSION)
	docker push $(DOCKER_IMAGE):latest

##@ Helm

helm-lint: ## Lint Helm chart
	helm lint $(HELM_CHART)

helm-package: ## Package Helm chart
	helm package $(HELM_CHART) -d dist/

helm-install: ## Install Helm chart locally
	helm upgrade --install $(APP_NAME) $(HELM_CHART) \
		--create-namespace \
		--namespace k8s-healing-agent

helm-uninstall: ## Uninstall Helm chart
	helm uninstall $(APP_NAME) --namespace k8s-healing-agent

##@ CI/CD

ci: lint test build ## Run CI pipeline
	@echo "CI pipeline complete"

release: docker-build docker-push helm-package ## Build release artifacts
	@echo "Release $(VERSION) complete"
