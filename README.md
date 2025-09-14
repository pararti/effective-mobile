# Subscriptions API

REST API для управления онлайн-подписками пользователей.

## Требования

- Go 1.24+
- PostgreSQL 16+
- Docker & Docker Compose (для запуска с контейнерами)

## Конфигурация

Конфигурация приложения задается через переменные окружения в файле `.env`.

Скопируйте пример конфигурации:
```bash
cp .env.example .env
```

Настройте переменные в `.env`:
```
LISTEN_ADDRESS=:8080
LISTEN_PORT=8080
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_DBNAME=subscriptions
DB_SSLMODE=disable
LOG_LEVEL=info
```

Приложение автоматически загружает переменные из `.env` файла при запуске.

## Запуск

### С Docker Compose 

```bash
docker-compose up --build
```

Приложение будет доступно на http://localhost:8080

### Локально

1. Установите PostgreSQL и создайте базу данных `subscriptions`
2. Выполните миграции:
   ```bash
   go install github.com/golang-migrate/migrate/v4/cmd/migrate@latest
   migrate -path migrations -database "postgres://postgres:postgres@localhost:5432/subscriptions?sslmode=disable" up
   ```
3. Запустите приложение:
   ```bash
   go run ./cmd/app
   ```

## API Документация

Swagger UI доступен по адресу: http://localhost:8080/swagger/index.html

## Основные эндпоинты

### Подписки
- `POST /api/v1/subscriptions` - Создать подписку
- `GET /api/v1/subscriptions` - Список подписок
- `GET /api/v1/subscriptions/{id}` - Получить подписку
- `PUT /api/v1/subscriptions/{id}` - Обновить подписку
- `DELETE /api/v1/subscriptions/{id}` - Удалить подписку
- `GET /api/v1/subscriptions/total` - Суммарная стоимость за период

### Сервисы
- `POST /api/v1/services` - Создать сервис
- `GET /api/v1/services` - Список сервисов
- `GET /api/v1/services/{id}` - Получить сервис
- `PUT /api/v1/services/{id}` - Обновить сервис
- `DELETE /api/v1/services/{id}` - Удалить сервис

## Пример создания подписки

```json
{
  "service_name": "Yandex Plus",
  "price": 400,
  "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
  "start_date": "07-2025"
}
```
