SHELL := /bin/bash

.PHONY: check

check:
	pnpm install --frozen-lockfile
	pnpm api:types
	pnpm typecheck
	pnpm lint
	pnpm test
	pnpm build
