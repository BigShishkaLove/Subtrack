# Подгружаем .env из корня монорепо
ifneq ("$(wildcard .env)","")
    include .env
    export
endif

LOCAL_BIN       := $(CURDIR)/bin
BACKEND_DIR     := backend
FRONTEND_DIR    := frontend
DOCKER_COMPOSE  := docker compose
ENV_FILE        := .env
DEV_COMPOSE     := deployments/dev/docker-compose.yml
PROD_COMPOSE    := deployments/prod/docker-compose.yml
MIGRATIONS_DIR  := $(CURDIR)/backend/db/migrations
REDOCLY_VERSION := 1.34.5

# Проверяем доступность docker compose (для целей, не связанных с Docker, это не критично)
ifeq ($(OS),Windows_NT)
    SET_GOBIN   := set "GOBIN=$(LOCAL_BIN)" &&
    NULL_DEVICE := NUL
else
    SET_GOBIN   := GOBIN=$(LOCAL_BIN)
    NULL_DEVICE := /dev/null
endif

# Проверяем доступность docker compose
ifeq (, $(shell $(DOCKER_COMPOSE) version 2>$(NULL_DEVICE)))
    DOCKER_COMPOSE := docker-compose
    ifeq (, $(shell $(DOCKER_COMPOSE) --version 2>$(NULL_DEVICE)))
        $(error "Neither 'docker compose' nor 'docker-compose' found in PATH")
    endif
endif

DEV  := $(DOCKER_COMPOSE) --env-file $(ENV_FILE) -f $(DEV_COMPOSE)
PROD := $(DOCKER_COMPOSE) --env-file $(ENV_FILE) -f $(PROD_COMPOSE)

install-deps:
	$(SET_GOBIN) go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.13.2
	$(SET_GOBIN) go install github.com/pressly/goose/v3/cmd/goose@v3.24.1

up:
	$(DEV) up --detach --build --remove-orphans --force-recreate

down:
	$(DEV) down --remove-orphans

down-v:
	$(DEV) down --volumes --remove-orphans

restart:
	$(DEV) up --detach --remove-orphans --force-recreate

rebuild:
	$(DEV) build --no-cache
	$(DEV) up --detach --remove-orphans --force-recreate

logs:
	$(DEV) logs -f

ps:
	$(DEV) ps

# Prod
prod-build:
	$(PROD) build

prod-up:
	$(PROD) pull --ignore-buildable
	$(PROD) up --detach --remove-orphans

prod-down:
	$(PROD) down --remove-orphans

prod-restart:
	$(PROD) up --detach --remove-orphans --force-recreate

prod-logs:
	$(PROD) logs -f

prod-ps:
	$(PROD) ps

m_create:
	$(LOCAL_BIN)/goose -dir $(MIGRATIONS_DIR) create $(m_name) sql

# Backend
build:
	go -C $(BACKEND_DIR) build -trimpath -o $(LOCAL_BIN)/subtrack$(EXE) ./cmd/server

# Линтер
lint:
	cd $(BACKEND_DIR) && $(LOCAL_BIN)/golangci-lint run --config=./.golangci.yml ./...

lint-fix:
	cd $(BACKEND_DIR) && $(LOCAL_BIN)/golangci-lint run --config=./.golangci.yml --fix ./...

# Тесты
test:
	go -C $(BACKEND_DIR) test -cover -v -race ./internal/... ./pkg/...

test-short:
	go -C $(BACKEND_DIR) test -short ./internal/... ./pkg/...

test-cover:
	go -C $(BACKEND_DIR) test -coverprofile=coverage.out ./internal/... ./pkg/...
	go -C $(BACKEND_DIR) tool cover -html=coverage.out

# OpenAPI
openapi-lint:
	docker run --rm -v "$(CURDIR)/backend/api:/spec" -w /spec redocly/cli:$(REDOCLY_VERSION) lint openapi-v1.yaml --config redocly.yaml

openapi-bundle:
	docker run --rm -v "$(CURDIR)/backend/api:/spec" -w /spec redocly/cli:$(REDOCLY_VERSION) bundle openapi-v1.yaml -o generated/openapi-v1.json

# Frontend
front-install:
	npm --prefix $(FRONTEND_DIR) ci

front-build:
	npm --prefix $(FRONTEND_DIR) run build