LINT_VERSION := v2.16.0

.PHONY: all lint tests format
all: lint tests

lint:
	@files=$$(gofmt -l .) || exit 1; \
	if [ -n "$$files" ]; then echo "Run make format on:"; echo "$$files"; exit 1; fi
	go vet ./...
	@if golangci-lint version 2>/dev/null | grep -Fq "version $(LINT_VERSION:v%=%) "; then \
		golangci-lint run ./...; \
	else \
		go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(LINT_VERSION) run ./...; \
	fi

tests:
	go test -race -cover ./...

format:
	gofmt -w .
