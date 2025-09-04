# SalesTracker

SalesTracker — это веб-приложение для учета продаж с возможностью аналитики и агрегирования данных. Приложение позволяет вести учет финансовых транзакций, просматривать статистику и анализировать данные.

## Возможности

- **CRUD операции** с финансовыми транзакциями (доходы/расходы)
- **Фильтрация** записей по категории и дате
- **Аналитика**:
  - Сумма транзакций за период
  - Среднее значение
  - Количество операций
  - Медиана
  - 90-й перцентиль
- **Веб-интерфейс** для удобного управления
- **REST API** для интеграции

## Технологии

- **Go** (язык программирования)
- **PostgreSQL** (база данных)
- **Chi Router** (HTTP маршрутизация)
- **Docker** (контейнеризация)
- **HTML/CSS/JavaScript** (фронтенд)

## Структура проекта

```
salesTracker/
├── cmd/
│   └── sales-tracker/          # Точка входа в приложение
├── internal/
│   ├── config/                 # Конфигурация приложения
│   ├── http-server/            # HTTP хендлеры и middleware
│   ├── lib/                    # Вспомогательные библиотеки
│   ├── models/                 # Модели данных
│   └── storage/                # Работа с базой данных
├── migrations/                 # Миграции базы данных
├── static/                     # Статические файлы (HTML/CSS/JS)
├── config/                     # Файлы конфигурации
├── Dockerfile                  # Docker конфигурация
├── docker-compose.yml          # Docker Compose конфигурация
└── README.md                   # Документация
```

## Быстрый старт

### Требования

- Docker и Docker Compose
- Go 1.21+ (для локальной разработки)

### Запуск с Docker

```bash
# Клонирование репозитория
git clone github.com/veylin2175/salesTracker
cd salesTracker

# Запуск приложения
docker-compose up -d

# Приложение будет доступно по адресу: http://localhost:8080
```

### Остановка приложения

```bash
docker-compose down
```

## База данных

### Структура таблицы `items`

```sql
CREATE TABLE items (
    id SERIAL PRIMARY KEY,
    amount DECIMAL(12, 2) NOT NULL CHECK (amount >= 0),
    date DATE NOT NULL,
    category VARCHAR(100) NOT NULL,
    description TEXT
);
```

### Индексы

```sql
CREATE INDEX idx_items_date ON items(date);
CREATE INDEX idx_items_category ON items(category);
```

## API Endpoints

### Транзакции

- `POST /items` — Создание новой транзакции
- `GET /items/{id}` — Получение транзакции по ID
- `GET /items` — Получение всех транзакций с фильтрацией
- `PUT /items/{id}` — Обновление транзакции
- `DELETE /items/{id}` — Удаление транзакции

### Аналитика

- `GET /analytics?from={date}&to={date}` — Получение аналитики за период

### Примеры запросов

**Создание транзакции:**
```bash
curl -X POST http://localhost:8080/items \
  -H "Content-Type: application/json" \
  -d '{
    "amount": 1500.50,
    "date": "2024-03-15",
    "category": "доход",
    "description": "Зарплата за март"
  }'
```

**Получение аналитики:**
```bash
curl -X GET "http://localhost:8080/analytics?from=2024-01-01&to=2024-12-31"
```

## Тестирование

### Запуск unit-тестов

```bash
# Запуск всех тестов
go test -v ./...

# Запуск тестов для конкретного пакета
go test -v ./internal/http-server/handlers/items/create/
```

## Веб-интерфейс

Приложение предоставляет удобный веб-интерфейс по адресу `http://localhost:8080`, где можно:

- Добавлять новые транзакции
- Просматривать список всех записей с фильтрацией
- Получать аналитику за выбранный период
- Управлять существующими записями

## Конфигурация

Конфигурация осуществляется через файл `config/local.yml`. Вам нужно создать этот файл на основе `config/example.local.yml` и заменить поля на ваши.

## Безопасность

- Защита от SQL-инъекций через prepared statements
- Валидация входных данных
- Проверка типов данных
- Логирование всех операций