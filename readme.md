# ЗАПУСК
ДЛЯ НАЧАЛА ПРОПИШИТЕ go mod tidy
Находясь в GoBack4Lib выполнить go run cmd/api/main.go

# КОМАНДЫ
## Книги:
POST /books — добавить новую книгу (доступно библиотекарю).
curl -X POST http://localhost:8080/books -H "Authorization: Bearer ВАШ_ТОКЕН" -d "{\"title\": \"1984\", \"author\": \"George Orwell\", \"isbn\": \"123456789\", \"year\": 1949}"

GET /books — список всех книг (с поддержкой пагинации и фильтрации по автору/статусу).
curl -X GET "http://localhost:8080/books?limit=10&offset=0" -H "Authorization: Bearer ВАШ_ТОКЕН"

GET /books/{id} — получить информацию о конкретной книге.
можно так:
curl -X GET "http://localhost:8080/books?author=Bulgakov&status=Available" -H "Authorization: Bearer ВАШ_ТОКЕН"
можно и так:
curl -X GET "http://localhost:8080/books/ID_КНИГИ" -H "Authorization: Bearer ВАШ_ТОКЕН"

PUT /books/{id} — обновить данные книги.
curl -X PUT http://localhost:8080/books/ID_BOOK -H "Authorization: Bearer ВАШ_ТОКЕН" -d "{\"title\":\"New Title\",\"author\":\"New Author\",\"isbn\":\"000-000\",\"year\":2024}"

## Читатели:
POST /users — зарегистрировать читателя (ВРЕМЕННО кто угодно может делать учетки):
curl -X POST http://localhost:8080/users -d "{\"name\":\"Ivan Ivanov\",\"email\":\"ivan@example.com\"}"

GET /users/{id}/books — получить список книг, которые сейчас на руках у читателя.
curl -X GET http://localhost:8080/users/ID_USER/books -H "Authorization: Bearer ВАШ_ТОКЕН"

## Операции выдачи/возврата (самая сложная часть (это правда было очень сложно)):
POST /issues — выдать книгу читателю (проверить, что книга есть в наличии, установить IssueDate и DueDate = +14 дней). Меняет статус книги на Issued.
curl -X POST http://localhost:8080/issues -d "{\"book_id\":\"ID_BOOK\",\"user_id\":\"ID_USER\"}" -H "Authorization: Bearer ВАШ_ТОКЕН"

POST /returns — вернуть книгу (заполнить ReturnDate). Меняет статус книги на Available.
curl -X POST http://localhost:8080/returns -d "{\"book_id\":\"ID_BOOK\",\"user_id\":\"ID_USER\"}" -H "Authorization: Bearer ВАШ_ТОКЕН"

# ВХОД
Вход реализован через почту. Любой пользователь, в чьей почте есть admin является библиотекарем (пароля пока нет)

Получить токен:
curl -X POST http://localhost:8080/login -d "{\"email\":\"ivan@test.com\"}"




заметки для себя
мб поделить файл sqlite.go на несколько поменьше