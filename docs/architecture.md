# Архитектура ITSTEP Hub

## Общая схема

```
┌─────────────┐     REST/JSON      ┌─────────────┐
│   React     │ ◄──────────────► │  Gin API    │
│  (Vite)     │    JWT Bearer    │  :8080      │
└─────────────┘                  └──────┬──────┘
                                        │
                         ┌──────────────┴──────────────┐
                         ▼                             ▼
                  ┌─────────────┐              ┌─────────────┐
                  │   SQLite    │              │  MongoDB    │
                  │  (GORM)     │              │  messages   │
                  └─────────────┘              └─────────────┘
```

## Backend (слои)

| Слой | Папка | Задача |
|------|-------|--------|
| Router | `internal/router` | Маршруты, CORS, группы `/api` |
| Handler | `internal/handler` | HTTP: парсинг JSON, статусы |
| Service | `internal/service` | Бизнес-логика, права |
| Repository | `internal/repository` | SQL и Mongo |
| Models | `internal/models` | Сущности GORM |
| Middleware | `internal/middleware` | JWT, admin-only |

**Поток запроса:** Router → Middleware (Auth) → Handler → Service → Repository → DB

## Frontend (слои)

| Слой | Папка | Задача |
|------|-------|--------|
| Pages | `src/pages` | Экраны (лента, профиль, чат…) |
| Components | `src/components` | UI: Layout, PostCard |
| Shared | `src/shared` | API-клиент, типы, AuthContext |

API-запросы вынесены в `shared/api/client.ts` — страницы не знают про `fetch` напрямую.

## State management

Используется **React Context** (`AuthProvider`) для пользователя и токена. Локальный `useState` на страницах для списков. Для сессионного проекта этого достаточно; Redux не нужен.

## Почему не «обычная соцсеть»

- Раздел **Навигация** — адаптация новичков
- **Клубы** с расписанием и контактами
- **Новости колледжа** с дедлайнами и мероприятиями
- Целевая аудитория — только ITSTEP
