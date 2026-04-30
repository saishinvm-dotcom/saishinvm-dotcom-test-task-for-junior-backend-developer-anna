TASK SERVICE

Сервис для управления задачами с поддержкой периодичности (recurrence) и CRUD-операциями.


АРХИТЕКТУРА

Проект построен по слоистой архитектуре:

internal/
├── domain/task             бизнес-модель и правила
├── usecase/task           бизнес-логика
├── transport/http         HTTP handlers (API слой)
└── repository/postgres    работа с БД


ОСНОВНЫЕ ВОЗМОЖНОСТИ

CRUD задачи:
- создание задачи
- обновление
- получение по ID
- удаление
- список задач


ПОДДЕРЖКА ПЕРИОДИЧНОСТИ ЗАДАЧ

Сервис поддерживает следующие типы повторяемости (recurrence):


1. DAILY (каждые N дней)

{
  "recurrence_type": "daily",
  "recurrence_config": {
    "every_n_days": 2,
    "start_date": "2026-01-01T00:00:00Z"
  }
}


2. MONTHLY (по дням месяца)

{
  "recurrence_type": "monthly",
  "recurrence_config": {
    "days_of_month": [1, 10, 20]
  }
}


3. SPECIFIC DATES (конкретные даты)

{
  "recurrence_type": "dates",
  "recurrence_config": {
    "dates": [
      "2026-05-01T00:00:00Z",
      "2026-05-10T00:00:00Z"
    ]
  }
}


4. EVEN / ODD DAYS (чётные / нечётные дни месяца)

{
  "recurrence_type": "even_odd",
  "recurrence_config": {
    "even": true
  }
}


API

CREATE TASK

POST /tasks

{
  "title": "Call patients",
  "description": "Daily calls",
  "status": "new",
  "recurrence_type": "daily",
  "recurrence_config": {
    "every_n_days": 1,
    "start_date": "2026-01-01T00:00:00Z"
  }
}


GET TASK

GET /tasks/{id}


UPDATE TASK

PUT /tasks/{id}


DELETE TASK

DELETE /tasks/{id}


LIST TASKS

GET /tasks


BUSINESS RULES

STATUS:
- new
- in_progress
- done


VALIDATION RULES:

Daily:
- every_n_days > 0
- start_date required

Monthly:
- days_of_month: 1–30
- cannot be empty

Dates:
- must contain at least one date

Even/Odd:
- boolean flag defines parity


DATABASE SCHEMA (POSTGRES)

CREATE TABLE tasks (
    id SERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    description TEXT,
    status TEXT NOT NULL,

    recurrence_type TEXT,
    recurrence_config JSONB,

    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL
);


TECH STACK

- Go 1.22+
- gorilla/mux
- pgx (PostgreSQL driver)
- JSON-based recurrence system