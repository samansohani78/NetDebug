.PHONY: help build test clean docker-build docker-push k8s-deploy k8s-delete run fmt lint

# Variables
BINARY_NAME=netdebug
DOCKER_IMAGE=netdebug
DOCKER_TAG=latest
CONFIG_PATH=config.yaml

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build the binary
	@echo "Building $(BINARY_NAME)..."
	go build -o $(BINARY_NAME) ./cmd/netdebug

test: ## Run tests
	@echo "Running tests..."
	go test -v -race -cover ./...

test-coverage: ## Run tests with coverage report
	@echo "Running tests with coverage..."
	go test -v -race -coverprofile=coverage.txt -covermode=atomic ./...
	go tool cover -html=coverage.txt -o coverage.html
	@echo "Coverage report generated: coverage.html"

test-all: ## Run comprehensive test suite (./test-all.sh)
	@echo "Running comprehensive test suite..."
	@chmod +x test-all.sh
	./test-all.sh

validate: ## Run quick validation checks (./validate.sh)
	@echo "Running validation checks..."
	@chmod +x validate.sh
	./validate.sh

test-integration: ## Run integration tests
	@echo "Running integration tests..."
	go test -v -tags=integration -timeout 60s ./...

test-short: ## Run short tests (skip long-running tests)
	@echo "Running short tests..."
	go test -v -short ./...

test-functional: ## Run functional test with real targets
	@echo "Running functional test..."
	@chmod +x functional-test.sh
	./functional-test.sh

verify-config: ## Verify no hardcoded values
	@echo "Verifying configuration..."
	@chmod +x verify-no-hardcoded.sh
	./verify-no-hardcoded.sh

clean: ## Clean build artifacts and test outputs
	@echo "Cleaning..."
	rm -f $(BINARY_NAME)
	rm -f coverage.txt coverage.html
	rm -f test-output.txt coverage-output.txt integration-output.txt
	rm -f vet-output.txt build-output.txt

run: build ## Build and run locally
	@echo "Running $(BINARY_NAME)..."
	./$(BINARY_NAME) -config $(CONFIG_PATH)

fmt: ## Format code
	@echo "Formatting code..."
	go fmt ./...

lint: ## Run linter (requires golangci-lint)
	@echo "Running linter..."
	golangci-lint run

docker-build: ## Build Docker image
	@echo "Building Docker image $(DOCKER_IMAGE):$(DOCKER_TAG)..."
	docker build -t $(DOCKER_IMAGE):$(DOCKER_TAG) .

docker-push: docker-build ## Build and push Docker image
	@echo "Pushing Docker image $(DOCKER_IMAGE):$(DOCKER_TAG)..."
	docker push $(DOCKER_IMAGE):$(DOCKER_TAG)

k8s-deploy: ## Deploy to Kubernetes (Deployment)
	@echo "Deploying to Kubernetes..."
	kubectl apply -f manifests/configmap.yaml
	kubectl apply -f manifests/deployment.yaml
	kubectl apply -f manifests/service.yaml

k8s-deploy-daemonset: ## Deploy to Kubernetes (DaemonSet)
	@echo "Deploying to Kubernetes as DaemonSet..."
	kubectl apply -f manifests/configmap.yaml
	kubectl apply -f manifests/daemonset.yaml
	kubectl apply -f manifests/service.yaml

k8s-delete: ## Delete Kubernetes resources
	@echo "Deleting Kubernetes resources..."
	kubectl delete -f manifests/service.yaml --ignore-not-found
	kubectl delete -f manifests/deployment.yaml --ignore-not-found
	kubectl delete -f manifests/daemonset.yaml --ignore-not-found
	kubectl delete -f manifests/configmap.yaml --ignore-not-found

k8s-logs: ## View logs from Kubernetes deployment
	kubectl logs -l app=netdebug -f

k8s-port-forward: ## Port forward to access API locally
	@echo "Port forwarding 8080:8080..."
	kubectl port-forward svc/netdebug 8080:8080

deps: ## Download dependencies
	@echo "Downloading dependencies..."
	go mod download
	go mod tidy

verify: fmt lint test ## Run all verification steps

all: clean deps verify build ## Run full build pipeline
