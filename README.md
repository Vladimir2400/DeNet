User Rewards API
HTTP сервер на Go для управления пользователями с системой вознаграждения за выполнение задач и реферальной программой.
📋 Описание
Приложение реализует полноценную систему начисления поинтов пользователям за:

Выполнение целевых задач (Telegram подписка, реферальные коды, отзывы)
Приглашение друзей по реферальной ссылке
С поддержкой JWT аутентификации и REST API

🎯 Функциональность
✅ Реализованные возможности

Аутентификация

Регистрация пользователя с хешированием пароля (bcrypt)
JWT токены с 24-часовым сроком действия
Middleware для проверки токена на защищённых эндпоинтах


Управление пользователями

Получение статуса пользователя (ID, имя, поинты, реферер)
Leaderboard — топ пользователей по поинтам
Система рефералов с бонусами


Система задач

Выполнение задач: введение реферального кода (+100 поинтов)
Подписка на Telegram (+50 поинтов)
Написание отзыва (+25 поинтов)
Защита от повторного выполнения одной задачи
Бонусы для реферера при выполнении задачи рефералом


Обработка ошибок

Валидация входных данных
Структурированные ошибки с кодами HTTP
Проверка существования пользователя и задач



🏗️ Архитектура

Проект следует Clean Architecture принципам с разделением на слои:

```
HTTP Request
    ↓
Handler (HTTP обработчик, encode/decode)
    ↓
Service (бизнес-логика)
    ↓
Repository (доступ к БД)
    ↓
Database
```

### Структура папок

```
user-rewards-api/
├── cmd/server/
│   └── main.go                 # Точка входа приложения
├── internal/
│   ├── domain/
│   │   ├── user.go            # Сущность User
│   │   └── task.go            # Сущность Task
│   ├── repository/
│   │   ├── repository.go       # Интерфейсы Repository
│   │   ├── user_repository.go  # Реализация UserRepository
│   │   ├── task_repository.go  # Реализация TaskRepository
│   │   └── user_task_repository.go  # Реализация UserTaskRepository
│   ├── service/
│   │   └── user_service.go     # Бизнес-логика
│   ├── handler/
│   │   ├── response.go         # Форматирование ответов
│   │   ├── auth_handler.go     # Регистрация пользователя
│   │   └── user_handler.go     # Остальные эндпоинты
│   ├── middleware/
│   │   ├── jwt.go              # JWT менеджер
│   │   └── auth_middleware.go  # JWT middleware
│   └── errors/
│       └── errors.go           # Кастомные ошибки
├── migrations/
│   ├── 000001_create_users_table.up.sql
│   ├── 000001_create_users_table.down.sql
│   ├── 000002_create_tasks_table.up.sql
│   ├── 000002_create_tasks_table.down.sql
│   ├── 000003_create_user_tasks_table.up.sql
│   └── 000003_create_user_tasks_table.down.sql
├── docker-compose.yml          # Конфиг для запуска
├── Dockerfile                  # Образ приложения
├── go.mod & go.sum            # Зависимости Go
└── README.md                   # Этот файл
```

## 🚀 Быстрый старт

### Требования

- Docker & Docker Compose
- Или: Go 1.24+, PostgreSQL 15+, golang-migrate

### Запуск с Docker

```bash
# 1. Клонируй репозиторий
git clone <repo>
cd user-rewards-api

# 2. Запусти всё через docker-compose
docker-compose up --build

# Сервер запустится на http://localhost:8080
```

### Запуск локально (без Docker)

```bash
# 1. Установи зависимости
go mod download

# 2. Запусти PostgreSQL
docker run -d \
  --name postgres \
  -e POSTGRES_PASSWORD=postgres \
  -e POSTGRES_DB=user_rewards \
  -p 5433:5432 \
  postgres:15

# 3. Запусти миграции
migrate -path migrations -database "postgres://postgres:postgres@localhost:5433/user_rewards?sslmode=disable" up

# 4. Добавь начальные задачи
psql -U postgres -h localhost -p 5433 -d user_rewards -c "
INSERT INTO tasks (type, name, reward) VALUES
('referral', 'Введи реферальный код', 100),
('telegram', 'Подпишись на Telegram', 50),
('review', 'Напиши отзыв', 25);
"

# 5. Запусти сервер
go run cmd/server/main.go
```

## 📡 API Документация

### Авторизация

Все эндпоинты (кроме `/auth/register`) требуют JWT токен в заголовке:

```
Authorization: Bearer <token>
```

### Эндпоинты

#### 1. Регистрация пользователя

```http
POST /auth/register
Content-Type: application/json

{
  "name": "vlad",
  "password": "password123"
}
```

Ответ (200 Created):

```json
{
  "success": true,
  "data": {
    "user_id": 1,
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
  }
}
```

#### 2. Получить статус пользователя

```http
GET /users/{id}/status
Authorization: Bearer <token>
```

Ответ (200 OK):

```json
{
  "success": true,
  "data": {
    "id": 1,
    "name": "vlad",
    "points": 125,
    "referrer_id": null,
    "created_at": "2025-11-11 06:33:41.040661 +0000 +0000"
  }
}
```

#### 3. Получить leaderboard

```http
GET /users/leaderboard?limit=10
Authorization: Bearer <token>
```

**Параметры запроса:**

- `limit` (опционально, default=10) — количество пользователей в топе

Ответ (200 OK):

```json
{
  "success": true,
  "data": [
    {
      "id": 1,
      "name": "vlad",
      "points": 125
    },
    {
      "id": 2,
      "name": "ivan",
      "points": 50
    }
  ]
}
```

#### 4. Выполнить задачу

```http
POST /users/{id}/task/complete
Authorization: Bearer <token>
Content-Type: application/json

{
  "task_id": 1
}
```

**Возможные ошибки:**

- `task_already_completed` — задача уже выполнена
- `task_not_found` — задача не существует
- `user_not_found` — пользователь не существует

Ответ (200 OK):

```json
{
  "success": true,
  "data": {
    "message": "task completed successfully"
  }
}
```

#### 5. Применить реферальный код

```http
POST /users/{id}/referrer
Authorization: Bearer <token>
Content-Type: application/json

{
  "referrer_id": 1
}
```

**Логика:**

- Применить можно только один раз на пользователя
- Новый пользователь получает +50 поинтов
- Реферер получает +25 поинтов

**Возможные ошибки:**

- `referral_already_set` — пользователь уже имеет реферера
- `invalid_referrer` — реферер не существует

Ответ (200 OK):

```json
{
  "success": true,
  "data": {
    "message": "referral applied successfully"
  }
}
```

### Обработка ошибок

Все ошибки возвращаются в формате:

```json
{
  "success": false,
  "error": {
    "type": "task_already_completed",
    "message": "task 1 already completed",
    "code": 400
  }
}
```

**Коды ошибок:**

- `400` — Bad Request (неверные данные)
- `401` — Unauthorized (отсутствует токен или он невалидный)
- `404` — Not Found (пользователь/задача не найдена)
- `409` — Conflict (пользователь уже существует)
- `500` — Internal Server Error

## 🧪 Примеры тестирования

### С помощью curl

```bash
# 1. Регистрация
TOKEN=$(curl -s -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{"name":"vlad","password":"pass123"}' | jq -r '.data.token')

# 2. Получить статус
curl -X GET http://localhost:8080/users/1/status \
  -H "Authorization: Bearer $TOKEN"

# 3. Получить leaderboard
curl -X GET http://localhost:8080/users/leaderboard \
  -H "Authorization: Bearer $TOKEN"

# 4. Выполнить задачу
curl -X POST http://localhost:8080/users/1/task/complete \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"task_id": 1}'

# 5. Применить реферальный код
curl -X POST http://localhost:8080/users/1/referrer \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"referrer_id": 2}'

# 6. Попытка доступа без токена (должна быть ошибка 401)
curl -X GET http://localhost:8080/users/1/status
```

### С помощью Postman

1. Импортируй коллекцию (см. ниже) или создай запросы вручную
2. Для защищённых эндпоинтов добавь Authorization header

**Переменные Postman:**

- `{{base_url}}` = `http://localhost:8080`
- `{{token}}` = токен из ответа регистрации

## 🔑 Ключевые особенности реализации

### 1. JWT аутентификация

- Используется `github.com/golang-jwt/jwt/v5`
- HS256 алгоритм подписи
- 24-часовой срок действия токена
- Secret key: `"your-secret-key-change-this"`

### 2. Хеширование пароля

- Используется `golang.org/x/crypto/bcrypt`
- DefaultCost (12 раундов)
- Пароль никогда не хранится в открытом виде

### 3. Работа с БД

- `github.com/jmoiron/sqlx` для работы с PostgreSQL
- Параметризованные запросы (защита от SQL injection)
- Context для отмены операций

### 4. Миграции

- `golang-migrate/migrate` для версионирования БД
- Up/Down файлы для каждой версии
- Автоматический запуск при старте (в Docker)

### 5. SOLID принципы

- **S** — каждый слой отвечает за одну задачу
- **O** — открыто для расширения (Repository интерфейсы)
- **L** — Liskov substitution (интерфейсы)
- **I** — Interface segregation (маленькие интерфейсы)
- **D** — Dependency injection (через конструкторы)

## 🐳 Docker

`docker-compose.yml` включает:

- **postgres** — БД
- **migrate** — автоматические миграции
- **app** — само приложение

Порты:

Приложение: http://localhost:8080
PostgreSQL: localhost:5433 (внешний), postgres:5432 (внутри Docker)

📝 Переменные окружения
Текущие hardcoded значения для локальной разработки:
go// cmd/server/main.go
dsn := "postgres://postgres:postgres@postgres:5432/user_rewards?sslmode=disable"
secretKey := "your-secret-key-change-this"
duration := 24 * time.Hour
Для production:

Вынести в environment переменные
Использовать .env файл
Переменные: DATABASE_URL, JWT_SECRET, JWT_DURATION

🔍 Что проверить при review

✅ Запустить через docker-compose up --build
✅ Протестировать регистрацию
✅ Протестировать выполнение задач
✅ Протестировать реферальную систему
✅ Проверить обработку ошибок (невалидный токен, дублирование задачи)
✅ Проверить leaderboard сортировку
✅ Проверить структуру кода и SOLID принципы

📚 Используемые пакеты
gogithub.com/go-chi/chi/v5                    // HTTP роутер
github.com/jmoiron/sqlx                     // Работа с БД
github.com/lib/pq                           // PostgreSQL драйвер
github.com/golang-jwt/jwt/v5                // JWT токены
golang.org/x/crypto/bcrypt                  // Хеширование паролей
github.com/golang-migrate/migrate/v4        // Миграции БД
