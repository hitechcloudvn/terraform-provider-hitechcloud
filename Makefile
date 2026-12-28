PROVIDER_NAME := terraform-provider-hitechcloud
VERSION ?= 1.4.0
GOFMT_FILES := $(shell find . -name '*.go' -not -path './vendor/*')

default: build

.PHONY: build
build: ## Build the provider binary for the current platform
	go build -o bin/$(PROVIDER_NAME) .

.PHONY: install
install: build ## Install the provider into the local Terraform plugin cache (dev override alternative)
	mkdir -p ~/.terraform.d/plugins/registry.terraform.io/hitechcloudvn/hitechcloud/$(VERSION)/$$(go env GOOS)_$$(go env GOARCH)
	cp bin/$(PROVIDER_NAME) ~/.terraform.d/plugins/registry.terraform.io/hitechcloudvn/hitechcloud/$(VERSION)/$$(go env GOOS)_$$(go env GOARCH)/$(PROVIDER_NAME)_v$(VERSION)

.PHONY: fmt
fmt: ## Format Go source files
	gofmt -s -w $(GOFMT_FILES)

.PHONY: fmtcheck
fmtcheck: ## Check Go source formatting
	@unformatted="$$(gofmt -l $(GOFMT_FILES))"; if [ -n "$$unformatted" ]; then echo "The following files are not gofmt-formatted:"; echo "$$unformatted"; exit 1; fi

.PHONY: vet
vet: ## Run go vet
	go vet ./...

.PHONY: lint
lint: ## Run golangci-lint if available
	@command -v golangci-lint >/dev/null 2>&1 && golangci-lint run ./... || echo "golangci-lint not installed, skipping"

.PHONY: test
test: ## Run unit + mock API tests (terraform CLI on PATH, no live API)
	go test ./... -count=1 -timeout=10m

.PHONY: test-race
test-race: ## Run unit tests with the race detector
	go test ./... -race -count=1 -timeout=10m

.PHONY: testacc
testacc: ## Run acceptance tests against the OTE sandbox only (needs HITECHCLOUD_TOKEN for OTE)
	TF_ACC=1 HITECHCLOUD_OTE=true go test ./internal/acctest/ -run TestAccOTE -v -count=1 -timeout=30m

.PHONY: cover
cover: ## Run unit tests with coverage
	go test ./... -count=1 -coverprofile=coverage.out -covermode=atomic
	go tool cover -func=coverage.out

.PHONY: validate
validate: fmtcheck vet test ## Run formatting checks, vet and unit tests

.PHONY: tools
tools: ## Install development tooling
	go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.14.0

.PHONY: docs
docs: ## Regenerate docs/ from schemas, templates/ and examples/
	go run github.com/hashicorp/terraform-plugin-docs/cmd/tfplugindocs@v0.25.0 generate --provider-name hitechcloud --rendered-provider-name HiTechCloud
	terraform fmt -recursive examples

.PHONY: generate
generate: docs

.PHONY: clean
clean: ## Remove build artifacts
	rm -rf bin/ dist/ coverage.out
