# Разработка

## Требования

Go 1.25, Node.js 22, Docker с Compose v2, `make`. На Windows `make` ставится через Chocolatey, Scoop или MSYS2; Makefile учитывает различия ОС (`GOBIN`, `.exe`, `NUL`).

## Makefile

Все команды выполняются из корня репозитория. Переменные из `.env` подхватываются автоматически.

| Цель | Действие |
| --- | --- |
| `make install-deps` | Ставит golangci-lint и goose в `./bin` |
| `make up` / `down` / `down-v` | Dev-окружение: запуск, остановка, остановка с удалением томов |
| `make restart` / `rebuild` | Перезапуск без пересборки / пересборка без кэша |
| `make logs` / `ps` | Логи и статус контейнеров |
| `make prod-build` / `prod-push` / `prod-up` / `prod-down` / `prod-restart` / `prod-logs` / `prod-ps` | Prod-окружение |
| `make m_create m_name=add_table` | Создаёт файл миграции (нужен goose из `install-deps`) |
| `make m_up` / `m_down` / `m_status` | Миграции через контейнер `migrations` dev-окружения |
| `make build` | Собирает бинарник в `./bin` |
| `make lint` / `lint-fix` | golangci-lint (конфиг `backend/.golangci.yml`) |
| `make test` / `test-short` / `test-cover` | Тесты бэкенда |
| `make openapi-lint` | Проверка `api/openapi.yaml` через Redocly (Docker) |
| `make front-install` / `front-build` | Зависимости и сборка фронтенда |

Без `make` те же команды запускаются напрямую, например `docker compose --env-file .env -f deployments/dev/docker-compose.yml up -d --build`.

## Миграции

Файлы лежат в `db/migrations` и применяются контейнером `migrations` (goose) до старта API. Новая миграция: `make m_create m_name=имя`.

## Запуск бэкенда без Docker

Поднимите PostgreSQL и Redis (`make up` публикует их на 127.0.0.1:5432 и :6379), укажите в `.env` `DB_HOST=localhost`, `REDIS_ADDR=localhost:6379` и `OPENAPI_PATH=../api/openapi.yaml`, затем экспортируйте переменные и выполните `go -C backend run ./cmd/server`.

## Тесты

Тесты лежат рядом с кодом (`*_test.go`). Сервисы зависят от интерфейсов, поэтому репозитории подменяются заглушками.
