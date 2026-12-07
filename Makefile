SHELL := /bin/bash

.PHONY: up down logs check

up:
	docker compose up -d --build

down:
	docker compose down

logs:
	docker compose logs -f

check:
	docker compose up -d --build --wait database
	$(MAKE) -C api check
	$(MAKE) -C web check
