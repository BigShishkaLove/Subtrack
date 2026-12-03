# Subtrack

Русскоязычный трекер подписок на React и Go (Gin). На главном экране видны ежемесячный бюджет, годовая стоимость и ближайшие даты списания. Аналитика сравнивает тарифы на общей шкале и показывает календарные расходы. В настройках можно изменить профиль, пароль и каналы напоминаний.

## Быстрый старт (dev)

Нужны Docker с Compose v2 и `make` (Linux, macOS, Windows).

```sh
cp .env.example .env        # Windows: copy .env.example .env
# задайте DB_PASSWORD в .env
make up
```

Откройте http://localhost:8080 (порт задаёт `NGINX_PORT`). Swagger UI: http://localhost:8080/docs/. Остановка: `make down`.

## Документация

| Файл | О чём |
| --- | --- |
| [docs/architecture.md](docs/architecture.md) | Структура репозитория и слои бэкенда |
| [docs/development.md](docs/development.md) | Локальная разработка, Makefile, миграции, тесты, линтер |
| [docs/deployment.md](docs/deployment.md) | Dev и prod окружения, nginx, переменные окружения, HTTPS |
| [docs/api.md](docs/api.md) | HTTP API, сессии, защита |
| [docs/data-and-calculations.md](docs/data-and-calculations.md) | Каталог, периоды, расчёты, демо-режим |
| [docs/reminders.md](docs/reminders.md) | Каналы напоминаний и фоновый обработчик |
