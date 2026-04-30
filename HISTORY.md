# HISTORY.md

This file contains the interaction history with LLM during the implementation of a Go-based task management system with recurrence support.

---

# 1. Initial problem statement

### User
Мы работаем с Go решением для обработки задач, нам надо доработать его, добавить возможность задавать настройки периодичности задачи.

Описание:
Многие задачи для персонала периодические:
- ежедневные
- ежемесячные
- конкретные даты
- четные/нечетные дни

Пользователь предложил идею добавить recurrence в задачу, но не понимает как синхронизировать с остальной структурой.

---

### Assistant
Предложено разделение сущностей:

- Task (конкретная задача)
- TaskTemplate (шаблон повторяемости)
- Recurrence (правила генерации)

Основная идея:
❗ Task не должен содержать логику повторяемости.

---

# 2. Архитектурное решение

### Assistant
Предложена архитектура:

## TaskTemplate
Хранит правила генерации задач:

- recurrence type
- параметры генерации
- даты начала/окончания

## Scheduler
Отвечает за генерацию задач:

- периодически запускается
- читает TaskTemplate
- создаёт Task

## Task
Финальная сущность задачи (инстанс)

---

# 3. Алгоритм генерации задач

### Assistant
Предложен псевдокод:

```go
func RunScheduler(date time.Time) {
    templates := repo.GetActiveTemplates()

    for _, t := range templates {
        if ShouldCreateTask(t.Recurrence, date) {
            createTaskFromTemplate(t, date)
        }
    }
}

4. Feature flags и миграция
Assistant

Предложена стратегия безопасного внедрения:

оставить старую систему
добавить новую параллельно
включить через feature flag
проверить dual-write
постепенно переключить систему

5. Реализация recurrence logic
Assistant

Предложены типы:

daily (every N days)
monthly (days of month)
specific dates
odd/even days

type Recurrence struct {
    Type string
    EveryNDays int
    DaysOfMonth []int
    Dates []time.Time
    OddEven string
}

6. Проблема: смешение Task и recurrence
User

Я думаю добавить recurrence в Task, но не понимаю как синхронизировать.

Assistant

Объяснено:

❗ нельзя хранить recurrence в Task

Причины:

- смешение ответственности
- сложность генерации
- невозможность версионирования

7. Реальная архитектура системы
Assistant

TaskTemplate → Scheduler → Task

8. Постепенная интеграция
Assistant

Шаги:

- добавить TaskTemplate
- добавить scheduler отдельно
- не трогать Task
- включить feature flag
- тестировать
- отключить старое

9. SQL и repository issues
Assistant

Проблемы:

- mismatch snake_case vs camelCase
- UPDATE не сохранял recurrence_config

Фикс:

- привести SQL к snake_case
- добавить recurrence в UPDATE

10. Domain vs Service separation
Assistant

handler → JSON only
service → orchestration
domain → business logic
repository → DB

11. Compilation errors
User

build errors:

undefined taskdomain
undefined RecurrenceDaily

Assistant

Причина:

- неправильный package usage
- отсутствуют константы

Фикс:

- убрать taskdomain
- добавить recurrence constants
- привести package task

12. Fix recurrence.go
Assistant

Добавлены:

- ParseConfig
- ValidateConfig
- recurrence constants

13. Feature flag misuse
Assistant

Ошибка:
ValidateConfig был под feature flag

Исправление:

- validation всегда включена
- flag только для scheduler

14. Testing checklist
Assistant

- CRUD tasks
- recurrence types
- edge cases
- DB validation
- API stability

15. Final architecture
Assistant

Task = runtime entity
TaskTemplate = rule
Scheduler = generator
Domain = recurrence logic