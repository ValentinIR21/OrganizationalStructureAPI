# Organizational Structure API

Сервис для управления организационной структурой компании: подразделения и сотрудники с поддержкой иерархического дерева.

## Запуск

```bash
# Клонировать репозиторий
git clone https://github.com/your-username/orgstruct.git

# Запустить всё
docker-compose up --build
```

Сервер запустится на `http://localhost:8080`

### Остановка

```bash
docker compose down
```

Для удаления данных (volume с БД):

```bash
docker compose down -v
```

## API

### Подразделения

#### Создать подразделение

```
POST /departments/
```

Тело запроса:

```json
{
  "name": "Engineering",
  "parent_id": null
}
```

`parent_id` — опциональное поле. `null` означает корневое подразделение.

---

#### Получить подразделение с деревом

```
GET /departments/{id}?depth=2&include_employees=true
```

Query-параметры:

| Параметр | Тип | По умолчанию | Описание |
|---|---|---|---|
| `depth` | int | 1 | Глубина вложенных подразделений (макс. 5) |
| `include_employees` | bool | true | Включать сотрудников в ответ |

Пример ответа:

```json
{
  "id": 1,
  "name": "Engineering",
  "parent_id": null,
  "created_at": "2024-01-01T00:00:00Z",
  "children": [
    {
      "id": 2,
      "name": "Backend",
      "employees": [
        {
          "id": 1,
          "full_name": "Ivan Ivanov",
          "position": "Go Developer",
          "hired_at": "2023-06-01T00:00:00Z"
        }
      ]
    }
  ]
}
```

---

#### Переместить / переименовать подразделение

```
PATCH /departments/{id}
```

Тело запроса (все поля опциональны):

```json
{
  "name": "Platform",
  "parent_id": 3
}
```

Передать `"parent_id": null` — перенести в корень.

---

#### Удалить подразделение

```
DELETE /departments/{id}?mode=cascade
```

| Параметр | Значения | Описание |
|---|---|---|
| `mode` | `cascade` | Удалить отдел, всех сотрудников и дочерние отделы |
| `mode` | `reassign` | Перевести сотрудников в другой отдел, затем удалить |
| `reassign_to_department_id` | int | Обязателен при `mode=reassign` |

Пример с reassign:

```
DELETE /departments/2?mode=reassign&reassign_to_department_id=1
```

Ответ: `204 No Content`

---

### Сотрудники

#### Создать сотрудника

```
POST /departments/{id}/employees/
```

Тело запроса:

```json
{
  "full_name": "Ivan Ivanov",
  "position": "Go Developer",
  "hired_at": "2023-06-01"
}
```

`hired_at` — опциональное поле, формат `YYYY-MM-DD`.

---

## Примеры curl

```bash
# Создать корневой отдел
curl -X POST http://localhost:8080/departments/ \
  -H "Content-Type: application/json" \
  -d '{"name": "Engineering"}'

# Создать дочерний отдел
curl -X POST http://localhost:8080/departments/ \
  -H "Content-Type: application/json" \
  -d '{"name": "Backend", "parent_id": 1}'

# Создать сотрудника
curl -X POST http://localhost:8080/departments/2/employees/ \
  -H "Content-Type: application/json" \
  -d '{"full_name": "Ivan Ivanov", "position": "Go Developer", "hired_at": "2023-06-01"}'

# Получить дерево глубиной 3
curl "http://localhost:8080/departments/1?depth=3&include_employees=true"

# Переименовать
curl -X PATCH http://localhost:8080/departments/2 \
  -H "Content-Type: application/json" \
  -d '{"name": "Platform Team"}'

# Переместить в корень
curl -X PATCH http://localhost:8080/departments/2 \
  -H "Content-Type: application/json" \
  -d '{"parent_id": null}'

# Удалить каскадно
curl -X DELETE "http://localhost:8080/departments/2?mode=cascade"

# Удалить с переводом сотрудников
curl -X DELETE "http://localhost:8080/departments/2?mode=reassign&reassign_to_department_id=1"
```

## Тесты

Тесты покрывают сервисный слой: бизнес-логику и валидацию. Реальная БД не используется — вместо неё подставляется mock-репозиторий.

```bash
# Запустить тесты
go test ./internal/service/...

# С подробным выводом
go test -v ./internal/service/...
```

## Архитектура

```
cmd/server/         — точка входа, DI, HTTP-сервер с graceful shutdown
internal/
  models/           — GORM-модели (структуры данных)
  repository/       — SQL/GORM запросы, без бизнес-логики
  service/          — бизнес-логика, валидация, без HTTP
  handlers/         — HTTP: декодинг запроса → сервис → JSON-ответ
migrations/         — SQL-миграции goose
```
