# ERD и выбор БД

## SQL (SQLite) — структурированные связи

```
users ──┬──< posts
        ├──< comments
        ├──< reactions
        ├──< friendships (requester/addressee)
        ├──< club_members >── clubs
        └──< news (author)

navigation_items (справочник)
```

### Таблицы

- **users** — аккаунты, роли, профиль
- **posts, comments, reactions** — лента
- **friendships** — заявки и друзья
- **clubs, club_members** — кружки
- **news** — объявления колледжа
- **navigation_items** — справочник «куда идти»

**Почему SQL:** нужны связи (пост → автор, друг → друг), целостность, транзакции при удалении клуба/пользователя.

## NoSQL (MongoDB) — чат

Коллекция **messages**:

```json
{
  "senderId": 2,
  "receiverId": 3,
  "content": "Привет!",
  "createdAt": "2026-05-16T12:00:00Z"
}
```

**Почему MongoDB для чата:**

- Много сообщений, слабая связь с остальной схемой
- Простые запросы «диалог A↔B»
- Легко масштабировать отдельно от основной БД

## Целостность

- Внешние ключи через GORM (user_id в posts)
- Удаление клуба → каскад club_members
- Soft delete для users/posts/news (GORM DeletedAt)
