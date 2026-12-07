SHELL := /bin/bash

include ../.env

WHISPER_MODEL_FILE := .cache/ggml-small-q5_1.bin
WHISPER_MODEL_URL := https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-small-q5_1.bin
WHISPER_MODEL_SHA256 := ae85e4a935d7a567bd102fe55afc16bb595bdb618e11b2fc7591bc08120411bb

export TEST_DATABASE_URL := postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@localhost:$(DATABASE_PORT)/$(POSTGRES_DB)
export TEST_WHISPER_MODEL := $(CURDIR)/$(WHISPER_MODEL_FILE)

.PHONY: check mutation

$(WHISPER_MODEL_FILE):
	mkdir -p .cache
	curl -fsSL -o $@.partial $(WHISPER_MODEL_URL)
	echo "$(WHISPER_MODEL_SHA256)  $@.partial" | shasum -a 256 -c -
	mv $@.partial $@

check: $(WHISPER_MODEL_FILE)
	test -z "$$(gofmt -l .)"
	go vet ./...
	staticcheck ./...
	set -o pipefail; go test -race -shuffle=on -count=1 -cover ./... | awk -f coverage.awk

mutation:
	status=0; \
	for package in ./internal/domain ./internal/application/*; do \
		echo "== $$package"; \
		gremlins unleash --workers 4 --timeout-coefficient 30 $$package | tee /dev/stderr | \
			awk '/Test efficacy:/ { efficacy = $$3 + 0 } END { exit !(efficacy >= 80) }' || status=1; \
	done; \
	exit $$status
