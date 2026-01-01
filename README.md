# Paprika Messenger Backend

Golang backend-сервис для мессенджера **Paprika**. Реализует REST API, WebSocket-подключения и работу с S3-совместимым хранилищем для медиа.

## Технологии
- Go 1.23
- Echo (HTTP API)
- GORM + PostgreSQL
- WebSocket (gorilla/websocket)
- S3-совместимое хранилище (например, Selectel)
- Docker / Docker Compose
- YAML OpenAPI-спека (`api/openapi.yaml`)

## Быстрый старт (локально через Docker Compose)

1. Скопировать `.env.example` в `.env` и заполнить значения:
   ```bash
   cp .env.example .env
   ```
2. Запустить сервисы:
   ```bash
   docker compose up --build
   ```
3. Бэкенд будет доступен на `http://localhost:8080`.

## Структура проекта
- `main.go` — входная точка приложения
- `internal/handlers` — HTTP и WebSocket-хендлеры
- `internal/database` — подключение к базе данных
- `internal/models` — GORM-модели
- `internal/auth` — аутентификация и JWT
- `internal/media` — работа с медиа и S3
- `internal/realtime` — реалтайм-менеджер
- `api/openapi.yaml` — описание API
- `k8s/` — манифесты для деплоя в Kubernetes

## Миграции и база данных
База данных PostgreSQL поднимается через Docker Compose (см. `docker-compose.yml`). Параметры подключения настраиваются через переменные окружения в `.env`.

## Лицензия
Пока не указана. Добавь LICENSE при необходимости.
