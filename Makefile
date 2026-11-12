.PHONY: install dev dev-api dev-web build build-api build-web run vet clean

install:
	cd web && npm install

dev:
	$(MAKE) -j2 dev-api dev-web

dev-api:
	cd api && go run ./cmd/framenotes

dev-web:
	cd web && npx ng serve

build: build-web build-api

build-web:
	cd web && npx ng build

build-api:
	cd api && go build -trimpath -ldflags "-s -w" -o bin/framenotes ./cmd/framenotes

run: build
	cd api && ./bin/framenotes

vet:
	cd api && gofmt -l . && go vet ./...

clean:
	rm -rf api/bin api/data web/dist
