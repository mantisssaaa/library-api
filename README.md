# Library API

Простой библиотечный бэкенд на Go.

## Что в проекте

- REST API для книг, пользователей и выдач.
- JWT-аутентификация для admin и user.
- SQLite база в файле `library.db`.
- Простая настройка через `.env`.

## Настройка

1. Скопируй файл `.env.example` в `.env`
2. Открой `.env` и оставь такие значения:

```env
PORT=8080
DATABASE_URL=file:library.db?_foreign_keys=1
JWT_SECRET=secret123
ADMIN_EMAIL=admin@example.com
ADMIN_PASSWORD=secret123
```

3. Сохрани `.env`.

## Запуск

В папке проекта выполни:

```powershell
go run ./cmd/server
```

Сервер поднимется на `http://localhost:8080`.

## Как пользоваться

### 1) Вход администратора

```powershell
curl -X POST -H "Content-Type: application/json" -d "{\"email\":\"admin@example.com\",\"password\":\"secret123\"}" http://localhost:8080/login
```

В ответ ты получишь токен `token`.

### 2) Посмотреть книги

```powershell
curl http://localhost:8080/books
```

### 3) Добавить книгу (admin)

```powershell
curl -X POST -H "Content-Type: application/json" -H "Authorization: Bearer <TOKEN>" -d "{\"title\":\"Книга\",\"author\":\"Автор\",\"isbn\":\"123\",\"year\":2024}" http://localhost:8080/books
```

### 4) Зарегистрировать читателя (admin)

```powershell
curl -X POST -H "Content-Type: application/json" -H "Authorization: Bearer <TOKEN>" -d "{\"name\":\"Иван\",\"email\":\"ivan@example.com\",\"password\":\"pass123\"}" http://localhost:8080/users
```

### 5) Выдать книгу

```powershell
curl -X POST -H "Content-Type: application/json" -H "Authorization: Bearer <TOKEN>" -d "{\"book_id\":\"<BOOK_ID>\",\"user_id\":\"<USER_ID>\"}" http://localhost:8080/issues
```

### 6) Вернуть книгу

```powershell
curl -X POST -H "Content-Type: application/json" -H "Authorization: Bearer <TOKEN>" -d "{\"issue_id\": 1}" http://localhost:8080/returns
```

## Важно

- Не загружай в репозиторий файл `.env`.
- Файл `.env.example` должен быть в репозитории.
- Если хочешь, можно сначала проверить `GET /books` без авторизации.

