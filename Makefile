.PHONY: run build test vet fmt swagger docker-build docker-dev lint hooks

run:
	go run ./cmd/api

build:
	go build -o bin/ ./cmd/...

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -w cmd config db internal

# Régénère la spec OpenAPI dans docs/ à partir des annotations swag des handlers.
swagger:
	go tool swag init -g cmd/api/main.go -o docs --parseInternal

docker-build:
	docker build -t social-api .

# Lance l'API en local avec hot-reload (bind mount du code) et l'expose sur le port 8090.
docker-dev:
	docker run --rm -it \
		-p 8090:8080 \
		--env-file .env \
		-e HTTP_ADDR=0.0.0.0:8080 \
		-v "$(CURDIR)":/app \
		-v /app/tmp \
		social-api

# Lint (golangci-lint v2, config dans .golangci.yml). Voir docs/PIPELINE.md.
lint:
	golangci-lint run ./...

# Active les hooks git du repo (lint + tests avant chaque push).
hooks:
	git config core.hooksPath .githooks
