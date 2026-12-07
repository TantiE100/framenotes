SHELL := /bin/bash

include ../.env

WHISPER_MODEL_FILE := .cache/ggml-small-q5_1.bin
WHISPER_MODEL_URL := https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-small-q5_1.bin
WHISPER_MODEL_SHA256 := ae85e4a935d7a567bd102fe55afc16bb595bdb618e11b2fc7591bc08120411bb

SEGMENTATION_MODEL_FILE := .cache/segmentation.onnx
SEGMENTATION_ARCHIVE_URL := https://github.com/k2-fsa/sherpa-onnx/releases/download/speaker-segmentation-models/sherpa-onnx-pyannote-segmentation-3-0.tar.bz2
SEGMENTATION_ARCHIVE_SHA256 := 24615ee884c897d9d2ba09bb4d30da6bb1b15e685065962db5b02e76e4996488
SEGMENTATION_MODEL_SHA256 := 220ad67ca923bef2fa91f2390c786097bf305bceb5e261d4af67b38e938e1079

EMBEDDING_MODEL_FILE := .cache/embedding.onnx
EMBEDDING_MODEL_URL := https://github.com/k2-fsa/sherpa-onnx/releases/download/speaker-recongition-models/3dspeaker_speech_campplus_sv_zh_en_16k-common_advanced.onnx
EMBEDDING_MODEL_SHA256 := 53cab20ba8f2eb2f6e2d89ecc18e88ef3222169b61b4419cbc13666744a4574b

export TEST_DATABASE_URL := postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@localhost:$(DATABASE_PORT)/$(POSTGRES_DB)
export TEST_WHISPER_MODEL := $(CURDIR)/$(WHISPER_MODEL_FILE)
export TEST_DIARIZATION_SEGMENTATION_MODEL := $(CURDIR)/$(SEGMENTATION_MODEL_FILE)
export TEST_DIARIZATION_EMBEDDING_MODEL := $(CURDIR)/$(EMBEDDING_MODEL_FILE)

.PHONY: check models mutation

$(WHISPER_MODEL_FILE):
	mkdir -p .cache
	curl -fsSL -o $@.partial $(WHISPER_MODEL_URL)
	echo "$(WHISPER_MODEL_SHA256)  $@.partial" | shasum -a 256 -c -
	mv $@.partial $@

$(SEGMENTATION_MODEL_FILE):
	mkdir -p .cache
	curl -fsSL -o .cache/segmentation.tar.bz2 $(SEGMENTATION_ARCHIVE_URL)
	echo "$(SEGMENTATION_ARCHIVE_SHA256)  .cache/segmentation.tar.bz2" | shasum -a 256 -c -
	tar -xjf .cache/segmentation.tar.bz2 -C .cache sherpa-onnx-pyannote-segmentation-3-0/model.onnx
	mv .cache/sherpa-onnx-pyannote-segmentation-3-0/model.onnx $@.partial
	rm -rf .cache/sherpa-onnx-pyannote-segmentation-3-0 .cache/segmentation.tar.bz2
	echo "$(SEGMENTATION_MODEL_SHA256)  $@.partial" | shasum -a 256 -c -
	mv $@.partial $@

$(EMBEDDING_MODEL_FILE):
	mkdir -p .cache
	curl -fsSL -o $@.partial $(EMBEDDING_MODEL_URL)
	echo "$(EMBEDDING_MODEL_SHA256)  $@.partial" | shasum -a 256 -c -
	mv $@.partial $@

models: $(WHISPER_MODEL_FILE) $(SEGMENTATION_MODEL_FILE) $(EMBEDDING_MODEL_FILE)

check: models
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
