define goreleaser
	docker run --rm -it -v "${PWD}":/src \
		-v "${HOME}/.netrc:/root/.netrc" \
		-v /var/run/docker.sock:/var/run/docker.sock \
		-w /src \
		-e GOOS=$$(go env GOOS) \
		-e GOARCH=$$(go env GOARCH) \
		goreleaser/goreleaser
endef

GO_TOOL := go tool -modfile=tools/go.mod

.PHONY: bench
bench:
	go test -run '^$$' -bench . ./internal/store/

.PHONY: build
build:
	@go mod tidy
	$(goreleaser) build --snapshot --single-target --clean --output .

.PHONY: generate-mocks
generate-mocks:
	@if command -v mockery >/dev/null 2>&1; then \
		mockery; \
	else \
		docker run --rm -v "${PWD}":/src -w /src vektra/mockery:3; \
	fi

.PHONY: generate-openapi
generate-openapi:
	$(GO_TOOL) oapi-codegen -config oapi-codegen.yaml openapi.yaml

.PHONY: generate-sqlc
generate-sqlc:
	CGO_ENABLED=0 $(GO_TOOL) sqlc generate

.PHONY: lint
lint:
	golangci-lint fmt ./...
	golangci-lint run --fix ./...

.PHONY: lint-openapi
lint-openapi:
	$(GO_TOOL) vacuum lint openapi.yaml --no-banner --all-results --details --hard-mode --silent

.PHONY: lint-sql
lint-sql:
	sqlfluff fix --dialect sqlite --quiet ./internal/store/
	sqlfluff lint --dialect sqlite --quiet ./internal/store/

.PHONY: test
test:
	CGO_ENABLED=1 $(GO_TOOL) gotestsum --format-hide-empty-pkg --format pkgname-and-test-fails -- -race ./... -cover
