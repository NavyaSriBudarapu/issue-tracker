GOLANGCI_LINT_VERSION := v1.60.1

.PHONY: lint
lint: ## run go linter
	docker run --rm -v `pwd`:/app -w /app golangci/golangci-lint:$(GOLANGCI_LINT_VERSION) golangci-lint run --timeout 2m

.PHONY: vendor
vendor: ## update vendors -- run this before committing
	@go mod tidy
	@go mod vendor
	@git status vendor