# Развёртывание

Каждое окружение состоит из шести контейнеров: `nginx` (шлюз), `frontend` (статика), `backend` (API), `db` (PostgreSQL 16), `redis` и одноразовый `migrations`. Шлюз проксирует `/api/` на backend, остальное — на frontend, поэтому для браузера всё доступно с одного адреса и cookie работает без CORS.

## Переменные окружения

Задаются в `.env` в корне (шаблон — `.env.example`).

| Переменная | Назначение |
| --- | --- |
| `DB_HOST`, `DB_PORT`, `DB_NAME`, `DB_USERNAME`, `DB_PASSWORD` | PostgreSQL (в compose `DB_HOST` и порт заданы автоматически) |
| `REDIS_ADDR` | Адрес Redis (в compose `redis:6379`) |
| `SESSION_TTL_DAYS` | Срок жизни сессии, по умолчанию 30 |
| `COOKIE_SECURE` | `true` только при работе по HTTPS |
| `TRUSTED_PROXIES` | Список CIDR доверенных прокси для определения IP клиента |
| `NGINX_PORT` | Порт шлюза на хосте (dev: 8080 на 127.0.0.1, prod: 80) |
| `SERVER_NAME` | Только prod: имя хоста для nginx |
| `IMAGE_REGISTRY`, `IMAGE_TAG` | Только prod: префикс реестра (с `/` на конце) и тег образов |
| `SMTP_*`, `TELEGRAM_BOT_TOKEN`, `WHATSAPP_*` | Каналы напоминаний, см. [reminders.md](reminders.md) |

## Dev

```sh
make up      # http://localhost:8080
make logs
make down
```

- Сборка из исходников, nginx доступен только на `127.0.0.1`.
- PostgreSQL и Redis опубликованы на `127.0.0.1` (`DB_EXPOSE_PORT`, `REDIS_EXPOSE_PORT`) для отладки.
- Конфиг nginx монтируется томами (`deployments/dev/nginx`), поэтому после правки достаточно `docker exec subtrack-dev-nginx nginx -s reload`.

## Prod

```sh
make prod-build     # собрать образы
make prod-push      # отправить в реестр (если задан IMAGE_REGISTRY)
make prod-up        # подтянуть образы и запустить
```

- Наружу публикуется только nginx. PostgreSQL и Redis доступны лишь внутри сети compose.
- Сервисы перезапускаются автоматически (`restart: always`).
- nginx: ограничения частоты (`/api/login` и `/api/register` — 10 запросов в минуту с одного адреса, остальной API — 10 в секунду), ограничение соединений, заголовки безопасности (`deployments/prod/nginx/parts`).
- Имя хоста подставляется из шаблона `deployments/prod/nginx/templates/default.conf.template`.

### Когда появится домен

1. Укажите `SERVER_NAME=example.com` в `.env`.
2. Выполните `make prod-restart`.

### HTTPS

Подключите сертификаты и включите порт 443:

1. Положите `fullchain.pem` и `privkey.pem` в `deployments/prod/nginx/certs/` (каталог в `.gitignore`).
2. В `deployments/prod/docker-compose.yml` раскомментируйте порт `443:443` и том `certs`.
3. В шаблоне добавьте `listen 443 ssl;`, `ssl_certificate /etc/nginx/certs/fullchain.pem;`, `ssl_certificate_key /etc/nginx/certs/privkey.pem;`, а в блоке порта 80 — редирект `return 301 https://$host$request_uri;`.
4. Установите `COOKIE_SECURE=true` в `.env`.

Либо поставьте перед стеком внешний TLS-терминатор. Он должен сохранять исходный `Host` и передавать `X-Forwarded-Proto`.

## IP клиента

nginx передаёт backend адрес клиента в `X-Forwarded-For` (перезаписывая присланное клиентом значение), а backend доверяет только адресам из `TRUSTED_PROXIES` (по умолчанию частные сети Docker). По этому адресу работает ограничитель попыток входа.
