# Flower Bot 🌷

Telegram-бот для локального цветочного магазина.

## Стек
- Go 1.23+
- PostgreSQL (sqlx)
- Telegram Bot API (telebot v3)
- Docker Compose

## Запуск
1. Скопируйте `.env.example` в `.env` и заполните значения
2. `docker compose up -d` — запустить Postgres
3. Примените миграции из `migrations/`
4. `go run ./cmd/bot`

## Архитектура
Clean Architecture:
- `domain` — сущности и интерфейсы
- `repository` — работа с PostgreSQL
- `usecase` — бизнес-логика
- `delivery` — Telegram-обработчики