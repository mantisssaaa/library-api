# Library API

Запуск:

1. Создать файл `.env` по примеру `.env.example`.
2. `go run ./cmd/server`

Примеры запросов:

Получить список книг:

curl localhost:8080/books

Создать книгу (требуется токен admin):

curl -X POST -H "Authorization: Bearer $TOKEN" -d '{"title":"T","author":"A","isbn":"123","year":2020}' localhost:8080/books

Зарегистрировать пользователя (admin):

curl -X POST -H "Authorization: Bearer $TOKEN" -d '{"name":"Ivan","email":"i@i","password":"pass"}' localhost:8080/users

Login:

curl -X POST -d '{"email":"i@i","password":"pass"}' localhost:8080/login

Выдача:

curl -X POST -H "Authorization: Bearer $TOKEN" -d '{"book_id":"...","user_id":"..."}' localhost:8080/issues

Возврат:

curl -X POST -H "Authorization: Bearer $TOKEN" -d '{"issue_id":1}' localhost:8080/returns
