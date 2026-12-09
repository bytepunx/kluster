.PHONY: build install test vet lint tidy clean tools check integration cluster smoke lint-md seed-release-tags board stats dashboard dashboard-stop help

BINARY := bin/kluster

build: ## Build bin/kluster
	@mkdir -p bin
	go build -o $(BINARY) ./kluster

install: ## go install the kluster CLI
	go install ./kluster

test: ## Behavior tests (go vet + go test), fast, run on every iteration
	scripts/test.sh

vet: ## go vet both modules
	go vet github.com/bytepunx/kluster-lib/... github.com/bytepunx/kluster/...

lint: ## golangci-lint both modules
	golangci-lint run ./kluster-lib/... ./kluster/...

tidy: ## go mod tidy both modules and sync the workspace
	cd kluster-lib && go mod tidy
	cd kluster && go mod tidy
	go work sync

clean: ## Remove bin/kluster
	rm -f $(BINARY)

tools: ## Install golangci-lint
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

check: ## Validate the repo against the system-flow standard
	scripts/check.sh

integration: ## Integration tests: resolve every chart against its real upstream (network, no Docker)
	scripts/integration.sh

cluster: ## Full test: a real k3d cluster with the signet profile, which includes spire (needs Docker; runs in review)
	scripts/cluster.sh

smoke: ## Smoke tests: the built CLI answers its commands
	scripts/smoke.sh

lint-md: ## Lint markdown
	scripts/lint-md.sh

seed-release-tags: ## Tag kluster/v1.3.1 and kluster-lib/v1.3.1 on the v1.3.1 release so flai release continues the v1 line
	scripts/seed-release-tags.sh

board: ## Print the kanban board
	flai board

stats: ## Print flow metrics
	flai stats

dashboard: ## Run the flaiover dashboard against this repo
	flai dashboard

dashboard-stop: ## Stop the dashboard
	flai dashboard stop

help: ## List the targets
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-16s %s\n", $$1, $$2}'
