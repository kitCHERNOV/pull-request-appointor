# PR Manager

API для управления Pull Request с автоматическим назначением ревьюеров на основе команд.

## Описание

PR Manager - это система управления процессом code review, которая автоматически назначает ревьюеров из команды автора при создании Pull Request. Система поддерживает:

- Автоматическое назначение до 2 ревьюеров из команды автора
- Управление пользователями и командами
- Переназначение и управление ревьюерами
- Защиту от изменений в смерженных PR


## Структура проекта

```
pr-manager/
├── cmd/
│   └── service/
│       └── main.go              # Точка входа приложения
├── internal/
│   ├── config/
│   │   └── config.go            # Конфигурация приложения
│   ├── handlers/
│   │   ├── pullRequestHandlers.go  # Обработчики для PR
│   │   ├── teamHandlers.go         # Обработчики для команд
│   │   └── userHandlers.go         # Обработчики для пользователей
│   ├── models/
│   │   └── teamModel.go         # Модели данных
│   └── service/
│       └── postgres/            # Бизнес-логика работы с БД
│           ├── pullRequestLogic.go
│           ├── reviewerAssignment.go
│           ├── teamLogic.go
│           └── userLogic.go
├── config/
│   ├── docker.yaml              # Конфигурация для Docker
│   └── local.yaml               # Конфигурация для локальной разработки
├── migrations/
│   └── migrations.sql           # SQL миграции
├── docker-compose.yaml          # Docker Compose конфигурация
├── Dockerfile                   # Docker образ приложения
├── openapi.yaml                 # OpenAPI спецификация
└── .env                         # Переменные окружения (для локального запуска)
```

## Быстрый старт

### 1. Запуск через Docker Compose (рекомендуется)

```bash
# Клонировать репозиторий
git clone <repository-url>
cd pr-manager

# Запустить все сервисы
docker compose up -d

# Проверить статус
docker compose ps
```

Приложение будет доступно на `http://localhost:8081`

PostgreSQL будет доступен на `localhost:5431`

### 2. Остановка сервисов

```bash
# Остановить все контейнеры
docker compose down

# Остановить и удалить все данные (включая БД)
docker compose down -v
```

### 2. Настройка переменных окружения

Создать или отредактировать файл `.env`:

```env
CONFIG_PATH=./config/local.yaml
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=pr_manager
PORT=5431
SSL_MODE=disable
```

### 3. Запуск приложения

```bash
# Установить зависимости
go mod download

# Запустить приложение
go run cmd/service/main.go
```

Приложение запустится на `http://localhost:8081`

### 5. Сборка бинарника

```bash
# Сборка
go build -o pr-manager ./cmd/service

# Запуск
./pr-manager
```

## API Эндпоинты

### Pull Requests

| Метод | Endpoint | Описание |
|-------|----------|----------|
| POST | `/pr/create` | Создать новый PR с автоматическим назначением ревьюеров |
| PUT | `/pr/update` | Обновить PR |
| DELETE | `/pr/delete?id={id}` | Удалить PR |
| GET | `/pr/list` | Получить список всех PR |
| GET | `/pr/get?id={id}` | Получить конкретный PR |

### Reviewers

| Метод | Endpoint | Описание |
|-------|----------|----------|
| POST | `/pr/reviewer/add?pr_id={pr_id}&reviewer_id={reviewer_id}&review_order={order}` | Добавить ревьюера |
| DELETE | `/pr/reviewer/remove?pr_id={pr_id}&reviewer_id={reviewer_id}` | Удалить ревьюера |
| POST | `/pr/reviewer/reassign?pr_id={pr_id}&old_reviewer_id={old_id}` | Переназначить ревьюера |

### Teams

| Метод | Endpoint | Описание |
|-------|----------|----------|
| POST | `/team/create` | Создать команду |
| PUT | `/team/update` | Обновить команду |
| DELETE | `/team/delete?id={id}` | Удалить команду |
| GET | `/team/list` | Получить список команд |
| GET | `/team/get?id={id}` | Получить команду с участниками |
| POST | `/team/user/add?team_id={team_id}&user_id={user_id}` | Добавить пользователя в команду |
| DELETE | `/team/user/remove?team_id={team_id}&user_id={user_id}` | Удалить пользователя из команды |

### Users

| Метод | Endpoint | Описание |
|-------|----------|----------|
| POST | `/user/create` | Создать пользователя |
| PUT | `/user/update` | Обновить пользователя |
| DELETE | `/user/delete?id={id}` | Удалить пользователя |
| GET | `/user/list` | Получить список пользователей |
| GET | `/user/get?id={id}` | Получить пользователя |


## OpenAPI документация

Полная спецификация API доступна в файле `openapi.yaml`. Можно просмотреть через Swagger UI:

```bash
# Запустить Swagger UI через Docker
docker run -p 8080:8080 \
  -e SWAGGER_JSON=/openapi.yaml \
  -v $(pwd)/openapi.yaml:/openapi.yaml \
  swaggerapi/swagger-ui
```

Откройте http://localhost:8080 для просмотра документации.
