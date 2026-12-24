# Render

## 1. Postgres
New → PostgreSQL (Free)

## 2. Web Service
New → Web Service → GitHub repo `decelop/Go-roadmap`
- Runtime: **Docker**
- Plan: Free
- Health Check Path: `/health`

## 3. Env vars
| Key | Value |
|-----|--------|
| DATABASE_URL | Internal Database URL (целиком из Postgres) |
| DB_SSLMODE | require |
| APP_ENV | production |
| JWT_SECRET | длинный секрет 32+ символов |

Не ставь DB_HOST=localhost / 127.0.0.1

Миграции применятся сами при первом старте.
