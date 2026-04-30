# TASK SERVICE

Сервис для управления задачами с поддержкой периодичности (recurrence) и CRUD-операциями.

---

# 🧭 АРХИТЕКТУРА

Проект построен по слоистой архитектуре:

```
internal/
├── domain/task             бизнес-модель и правила
├── usecase/task           бизнес-логика
├── transport/http         HTTP handlers (API слой)
└── repository/postgres    работа с БД
```

---

# 📌 ОСНОВНЫЕ ВОЗМОЖНОСТИ

## CRUD задачи

- создание задачи  
- обновление задачи  
- получение по ID  
- удаление  
- список задач  

---

# 🔁 ПОДДЕРЖКА ПЕРИОДИЧНОСТИ (RECURRENCE)

Сервис поддерживает следующие типы повторяемости:

---

## 1. DAILY (каждые N дней)

```json
{
  "recurrence_type": "daily",
  "recurrence_config": {
    "every_n_days": 2,
    "start_date": "2026-01-01T00:00:00Z"
  }
}
```

---

## 2. MONTHLY (по дням месяца)

```json
{
  "recurrence_type": "monthly",
  "recurrence_config": {
    "days_of_month": [1, 10, 20]
  }
}
```

---

## 3. SPECIFIC DATES (конкретные даты)

```json
{
  "recurrence_type": "dates",
  "recurrence_config": {
    "dates": [
      "2026-05-01T00:00:00Z",
      "2026-05-10T00:00:00Z"
    ]
  }
}
```

---

## 4. EVEN / ODD DAYS (чётные / нечётные дни месяца)

```json
{
  "recurrence_type": "even_odd",
  "recurrence_config": {
    "even": true
  }
}
```

---

# 📡 API

## CREATE TASK

```http
POST /tasks
```

```json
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
```

---

## GET TASK

```http
GET /tasks/{id}
```

---

## UPDATE TASK

```http
PUT /tasks/{id}
```

---

## DELETE TASK

```http
DELETE /tasks/{id}
```

---

## LIST TASKS

```http
GET /tasks
```

---

# 📊 BUSINESS RULES

## STATUS

- new  
- in_progress  
- done  

---

## VALIDATION RULES

### DAILY

- every_n_days > 0  
- start_date required  

### MONTHLY

- days_of_month: 1–30  
- cannot be empty  

### DATES

- must contain at least one date  

### EVEN / ODD

- boolean flag defines parity  

---

# 🧰 TECH STACK

- Go 1.22+  
- gorilla/mux  
- pgx (PostgreSQL driver)  
- JSON-based recurrence system  
