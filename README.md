# Subscriptions Service

REST API сервис для управления онлайн-подписками пользователей.

## Функциональность

- CRUD операции для подписок (Create, Read, Update, Delete, List)
- Подсчет суммарной стоимости подписок за период с фильтрацией
- Валидация входных данных (UUID, даты, обязательные поля)
- Логирование операций
- Swagger документация API
- Конфигурация через переменные окружения
- Миграции базы данных

## Клонирование и настройка

```bash
git clone <repository-url>
cd subscriptions-service
cp .env.example .env
# При необходимости отредактируйте .env файл
```

Запуск с Docker Compose
```bash
docker-compose up --build
```
Сервис будет доступен по адресу: http://localhost:8080

## API Endpoints

1. Создание подписки

```
POST /subscriptions
Content-Type: application/json

{
  "service_name": "Yandex Plus",
  "price": 400,
  "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
  "start_date": "07-2025",
  "end_date": "12-2025" // опционально
}
```

2. Получение всех подписок

```
GET /subscriptions
```
3. Получение подписки по ID
```
GET /subscriptions?id=1
```
4. Обновление подписки
```
PUT /subscriptions?id=1
Content-Type: application/json

{
  "service_name": "Yandex Plus Premium",
  "price": 600,
  "start_date": "07-2025"
}
```
5. Удаление подписки
```
DELETE /subscriptions?id=1
```

6. Подсчет суммы за период
```
GET /subscriptions/sum?from=01-2025&to=12-2025
```
7. С фильтрацией по пользователю
```
GET /subscriptions/sum?from=01-2025&to=12-2025&user_id=60601fee-2bf1-4721-ae6f-7636e79a0cba
```
8. С фильтрацией по сервису
```
GET /subscriptions/sum?from=01-2025&to=12-2025&service=Yandex%20Plus
```
# Примеры использования

1. Создание подписки
```bush
curl -X POST http://localhost:8080/subscriptions \
  -H "Content-Type: application/json" \
  -d '{
    "service_name": "Netflix",
    "price": 699,
    "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
    "start_date": "06-2025",
    "end_date": "12-2025"
  }'
```

2. Получение списка подписок
```bash
curl http://localhost:8080/subscriptions
```
3. Подсчет суммы за 2025 год
```bash
curl "http://localhost:8080/subscriptions/sum?from=01-2025&to=12-2025"
```
## Swagger документация
Документация API доступна по адресу:
http://localhost:8080/docs/swagger.yaml (YAML файл)
