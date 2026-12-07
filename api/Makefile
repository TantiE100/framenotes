SHELL := /bin/bash

include ../.env

export TEST_DATABASE_URL := postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@localhost:$(DATABASE_PORT)/$(POSTGRES_DB)
export ANTHROPIC_API_KEY

.PHONY: check evals mutation

check:
	test -z "$$(gofmt -l .)"
	go vet ./...
	staticcheck ./...
	set -o pipefail; go test -p 1 -race -shuffle=on -count=1 -coverprofile=coverage.out -coverpkg=./internal/... ./... && awk -f coverage.awk coverage.out

evals:
	EVALS_API_URL=http://127.0.0.1:8080/api go run ./cmd/evals

mutation:
	status=0; \
	for package in ./internal/domain ./internal/application/*; do \
		echo "== $$package"; \
		gremlins unleash --workers 4 --timeout-coefficient 30 $$package | tee /dev/stderr | \
			awk '/Test efficacy:/ { efficacy = $$3 + 0 } END { exit !(efficacy >= 80) }' || status=1; \
	done; \
	exit $$status
