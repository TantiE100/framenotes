SHELL := /bin/bash

.PHONY: check

check:
	pnpm install --frozen-lockfile
	pnpm typecheck
	pnpm lint
	pnpm test
