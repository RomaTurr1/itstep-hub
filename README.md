# ITSTEP Hub

Децентрализованная web-платформа для колледжа ITSTEP: соцсеть, навигация для новичков и внутренний помощник.

## Стек

| Слой | Технологии |
|------|------------|
| Frontend | React 19, TypeScript, Vite, React Router |
| Backend | Go 1.22, Gin, GORM |
| SQL | SQLite (реляционные данные) |
| NoSQL | MongoDB (личные сообщения) |

## Быстрый старт

### 1. MongoDB (для чата)

```bash
docker compose up -d
```

### 2. Backend

```bash
cd backend
go run ./cmd/server
```

API: http://localhost:8080/api/health

### 3. Frontend

```bash
cd frontend
cp .env.example .env
npm install
npm run dev
```

Сайт: http://localhost:5173

## Демо-аккаунты

| Роль | Email | Пароль |
|------|-------|--------|
| Админ | admin@itstep.local | admin123 |
| Студент | anna@itstep.local | student123 |
| Студент | ivan@itstep.local | student123 |

## Функции (по ТЗ)

- Регистрация / вход / JWT / роли student и admin
- Профиль: группа, курс, направление, био, интересы, друзья, посты
- Лента: CRUD постов, реакции, комментарии
- Друзья: заявки, принятие, удаление
- Чат (личные сообщения в MongoDB)
- Клубы: карточки, вступление
- Новости: news / announcement / event / deadline
- Навигация для студентов
- Поиск: users, posts, clubs, news
- Админ: новости, модерация постов, клубы, пользователи

## Структура проекта

```
itstep-hub/
├── backend/          # Gin API (router → handler → service → repository)
├── frontend/         # React (pages / components / shared)
├── docs/             # ERD, архитектура, Postman
└── docker-compose.yml
```

## Документация

- [Архитектура](docs/architecture.md)
- [ERD и БД](docs/erd.md)
- [Postman](docs/ITSTEP-Hub.postman_collection.json)

## Git (для команды)

- Один репозиторий на GitHub
- Каждый студент делает свои коммиты
- Ветки: `feature/имя-задачи`
- Понятные сообщения: `feat: add friend requests`, `fix: post edit validation`

## Защита проекта

См. разделы в PDF: аналитика, UX, frontend/backend архитектура, SQL vs NoSQL, командная работа — ответы подготовлены в README и docs.
