# Архитектура

## Репозиторий

```
backend/                Go-модуль (module subtrack)
  cmd/server/           точка входа
  internal/
    app/                сборка зависимостей, запуск и остановка
    config/             конфигурация из окружения (app, db, redis, session, notify)
    domain/             модели и ошибки предметной области
    db/                 клиент PostgreSQL, TxManager, маппинг ошибок
    cache/              клиент Redis (кэш, ограничитель попыток)
    repo/               доступ к данным: user, subscription, catalog, charge, reminder
    services/           бизнес-логика: auth, account, subscription, catalog, charge, reminder
    client/             внешние каналы: SMTP, Telegram, WhatsApp
    api/http/           роутер, middleware, handlers, dto, httperr, httpx
    logger/             slog (JSON)
  pkg/                  env, token, validate
frontend/               React + Vite
api/openapi.yaml        спецификация OpenAPI 3
db/migrations/          миграции goose
deployments/            Dockerfile, compose и nginx для dev и prod
docs/                   документация
```

## Слои

Зависимости идут сверху вниз: `api/http` → `services` → `repo` → `db`.

- **handlers** разбирают запрос, вызывают сервис и пишут ответ. Интерфейсы сервисов объявлены рядом с обработчиками.
- **services** содержат валидацию и бизнес-правила. Интерфейсы репозиториев объявлены рядом с сервисами, поэтому сервисы тестируются без БД.
- **repo** содержит SQL. Запросы берут соединение через `db.Conn(ctx, ...)`, поэтому автоматически работают внутри транзакции `TxManager.Do`.
- **domain** не зависит от остальных слоёв. Ошибки (`domain.Error`) несут вид и текст для пользователя, а `httperr` переводит их в HTTP-статус.

## Ошибки

Сервисы возвращают `domain.Invalid`, `Unauthorized`, `Forbidden`, `NotFound`, `Conflict`, `TooManyRequests`, `Unavailable`. Любая другая ошибка логируется и превращается в ответ 500 «Не удалось выполнить операцию». Ответ всегда имеет вид `{"error": "..."}`.

## Запуск и остановка

`app.Run` запускает HTTP-сервер и фоновый обработчик напоминаний. По `SIGINT`/`SIGTERM` сервер завершается корректно (`SHUTDOWN_TIMEOUT_SEC`), обработчик останавливается через отмену контекста.
