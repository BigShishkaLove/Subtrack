# Подгружаем .env из корня монорепо
ifneq ("$(wildcard .env)","")
    include .env
    export
endif

LOCAL_BIN      := $(CURDIR)/bin
BACKEND_DIR    := backend
FRONTEND_DIR   := frontend
DOCKER_COMPOSE := docker compose
ENV_FILE       := .env
DEV_COMPOSE    := deployments/dev/docker-compose.yml
PROD_COMPOSE   := deployments/prod/docker-compose.yml
MIGRATIONS_DIR := $(CURDIR)/db/migrations
REDOCLY_VERSION := 1.34.5

ifeq ($(OS),Windows_NT)
    SET_GOBIN   := set "GOBIN=$(LOCAL_BIN)" &&
    NULL_DEVICE := NUL
    EXE         := .exe
else
    SET_GOBIN   := GOBIN=$(LOCAL_BIN)
    NULL_DEVICE := /dev/null
    EXE         :=
endif

GOOSE         := $(LOCAL_BIN)/goose$(EXE)
GOLANGCI_LINT := $(LOCAL_BIN)/golangci-lint$(EXE)

# Проверяем доступность docker compose (для целей, не связанных с Docker, это не критично)
ifeq (, $(shell $(DOCKER_COMPOSE) version 2>$(NULL_DEVICE)))
    DOCKER_COMPOSE := docker-compose
    ifeq (, $(shell $(DOCKER_COMPOSE) --version 2>$(NULL_DEVICE)))
        $(warning Neither 'docker compose' nor 'docker-compose' found in PATH)
    endif
endif

DEV  := $(DOCKER_COMPOSE) --env-file $(ENV_FILE) -f $(DEV_COMPOSE)
PROD := $(DOCKER_COMPOSE) --env-file $(ENV_FILE) -f $(PROD_COMPOSE)

.PHONY: install-deps up down down-v restart rebuild logs ps \
        prod-build prod-push prod-up prod-down prod-restart prod-logs prod-ps \
        m_create m_up m_down m_status \
        build lint lint-fix test test-short test-cover \
        openapi-lint front-install front-build

install-deps:
	$(SET_GOBIN) go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.10.1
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

prod-push:
	$(PROD) push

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
	$(GOOSE) -dir $(MIGRATIONS_DIR) create $(m_name) sql

m_up:
	$(DEV) run --rm migrations up

m_down:
	$(DEV) run --rm migrations down

m_status:
	$(DEV) run --rm migrations status

# Backend
build:
	go -C $(BACKEND_DIR) build -trimpath -o $(LOCAL_BIN)/subtrack$(EXE) ./cmd/server

# Линтер
lint:
	cd $(BACKEND_DIR) && $(GOLANGCI_LINT) run --config=.golangci.yml ./...

lint-fix:
	cd $(BACKEND_DIR) && $(GOLANGCI_LINT) run --config=.golangci.yml --fix ./...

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
	docker run --rm -v "$(CURDIR)/api:/spec" -w /spec redocly/cli:$(REDOCLY_VERSION) lint openapi.yaml --config redocly.yaml

# Frontend
front-install:
	npm --prefix $(FRONTEND_DIR) ci

front-build:
	npm --prefix $(FRONTEND_DIR) run build
