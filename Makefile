SHELL := /bin/bash

.PHONY: up down logs seed evals check

up:
	docker compose up -d --build

down:
	docker compose down

logs:
	docker compose logs -f

seed:
	docker compose exec api /api seed

evals:
	$(MAKE) -C api evals

check:
	docker compose up -d --build --wait database
	$(MAKE) -C api check
	$(MAKE) -C render check
	$(MAKE) -C web check
