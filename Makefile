# SPDX-License-Identifier: Apache-2.0

# Keep these versions in step with .github/workflows/ci.yml.
GOLANGCI_LINT := github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0
GOVULNCHECK := golang.org/x/vuln/cmd/govulncheck@v1.11.0

# The race detector needs cgo and a 64-bit C compiler. Without one, run: make test RACE=
RACE ?= -race

.PHONY: check build test lint modules vuln spdx fmt

## check: run every check that CI runs on Go code (make -j4 check is faster)
check: modules spdx lint test vuln

build:
	go build -o bin/ ./cmd/...

test:
	go test $(RACE) ./...

lint:
	go run $(GOLANGCI_LINT) run

modules:
	go mod verify
	go mod tidy -diff

vuln:
	go run $(GOVULNCHECK) ./...

spdx:
	bash scripts/check-spdx.sh

fmt:
	go run $(GOLANGCI_LINT) fmt
