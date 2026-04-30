CHANGELOG

---

FEATURE: Recurrence support for tasks

Добавлено:
- поле recurrence_type
- поле recurrence_config (JSONB)
- поддержка 4 типов повторяемости

---

DOMAIN:
- добавлены структуры конфигураций
- реализован ValidateConfig
- реализован ParseConfig

---

USECASE:
- Create / Update поддерживают recurrence
- добавлена feature flag RecurrenceValidationEnabled

---

TRANSPORT:
- добавлен safeMarshal
- исправлена работа с JSON конфигурацией

---

FIXES:
- исправлены ошибки компиляции (safeMarshal, лишние скобки)
- устранены unused imports
- исправлена структура service.go

---

RESULT:
- сервис стабильно собирается
- CRUD работает
- recurrence полностью функционален