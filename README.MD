# Question & Answer API

RESTful API для управления вопросами и ответами на них.  
Позволяет создавать вопросы, добавлять ответы, просматривать полную историю по вопросу и удалять записи.

## Технологии

- **Язык**: Go 1.23
- **Фреймворк**: `chi` для маршрутизации
- **ORM**: `GORM`
- **База данных**: PostgreSQL
- **Миграции**: `goose`
- **Контейнеризация**: Docker, Docker Compose

## Структура проекта

## Быстрый запуск

1. **Убедитесь, что установлены [Docker](https://www.docker.com/) и [Docker Compose](https://docs.docker.com/compose/).**

2. **Склонируйте репозиторий и перейдите в папку проекта:**
   ```bash
   git clone <ваш-репозиторий>
   cd question-answer
3. **Запустите приложение**
    ```bash
    docker compose up --build
4. **Приложение будет доступно по адресу**
    ```bash
    http://localhost:8080

## Примеры запросов

1. **Создать вопрос**
    ```bash
    curl -X POST http://localhost:8080/questions \
    -H "Content-Type: application/json" \
    -d '{"text": "What is Docker?"}'

2.  **Получить все вопросы**
    ```bash
    curl http://localhost:8080/questions

3. **Добавить ответ на вопрос c ID:1**
    ```bash
    curl -X POST http://localhost:8080/questions/1/answers \
    -H "Content-Type: application/json" \
    -d '{"user_id": "550e8400-e29b-41d4-a716-446655440000", "text": "Docker is awesome!"}'

4. **Получить вопрос с ответами**
    ```bash
    curl http://localhost:8080/questions/1

5. **Удалить вопрос c ID:1**
    ```bash
    curl -X DELETE http://localhost:8080/questions/1

## Примечания

1. **Приложение использует UUID для идентификаторов пользователей. Передавайте валидный UUID в поле user_id**

2. **Все данные хранятся в PostgreSQL (контейнер db)**

3. **Миграции запускаются автоматически при старте через отдельный сервис migrate**
     
Автор: Рамзан Казанцев, telegram: @simplenamer