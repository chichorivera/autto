# Autto — tareas de desarrollo. `make help` lista los objetivos.

BIN      := bin/autto
VERSION  ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT   ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
LDFLAGS  := -s -w -X main.version=$(VERSION) -X main.commit=$(COMMIT)
DATA_DIR ?= ./data

.DEFAULT_GOAL := help
.PHONY: help deps dev theme admin build test lint fmt check clean snapshot

help: ## Muestra esta ayuda
	@awk 'BEGIN {FS = ":.*##"} /^[a-zA-Z_-]+:.*##/ {printf "  \033[1m%-10s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

deps: ## Instala dependencias de Go y Node
	go mod download
	cd themes/vitrina && npm ci
	cd admin && npm ci

dev: ## Servidor Go + Vite + Tailwind en modo observación (Ctrl+C detiene todo)
	@echo "Sitio: http://localhost:8080   Panel con recarga en vivo: http://localhost:5173/admin/"
	@trap 'kill 0' INT TERM; \
	  (cd themes/vitrina && npm run dev) & \
	  (cd admin && npm run dev) & \
	  AUTTO_DATA_DIR=$(DATA_DIR) go run ./cmd/autto serve --dev & \
	  wait

theme: ## Compila el CSS del theme Vitrina y copia sus dependencias
	cd themes/vitrina && npm run build

admin: ## Compila el panel y lo deja listo para embeberse
	cd admin && npm run build

build: theme admin ## Compila el binario completo en bin/autto
	CGO_ENABLED=0 go build -trimpath -ldflags '$(LDFLAGS)' -o $(BIN) ./cmd/autto
	@echo "Listo: $(BIN) ($(VERSION))"

test: ## Ejecuta las pruebas de Go con el detector de condiciones de carrera
	go test -race -count=1 ./...

lint: ## Linters de Go y del panel
	golangci-lint run ./...
	cd admin && npm run typecheck && npm run lint

fmt: ## Formatea el código Go
	golangci-lint fmt ./...

check: lint test ## Todo lo que corre la CI

clean: ## Borra artefactos de build (no toca ./data)
	rm -rf bin dist admin/node_modules/.vite
	find internal/web/admin_dist -mindepth 1 ! -name .gitkeep -delete

snapshot: ## Build de release local con GoReleaser (sin publicar)
	goreleaser release --snapshot --clean
