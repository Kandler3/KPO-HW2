## Учет финансов (KPO-HW2)

Интерактивное консольное приложение и доменная модель для учета личных финансов с поддержкой CRUD над объектами, аналитики, импорта и экспорта.

### Реализованный функционал

- **Объекты**: `BankAccount`, `Category`, `Operation` (доход/расход)
  - CRUD для аккаунтов, категорий, операций
  - Автоматическая корректировка баланса аккаунта при операциях
- **Статистика**:
  - Разница доходов и расходов за период
- **Импорт/Экспорт**:
  - CSV, JSON, YAM
- **Интерактивный CLI**:
  - При запуске — выбор источника данных (`memory` или `sqlite-proxy`), для SQLite — путь к файлу
  - Меню: Объекты (Аккаунты/Категории/Транзакции), Статистика, Импорт, Экспорт, Выход

### Структура проекта (главные директории/файлы)

- `cmd/app/main.go` — точка входа
- `internal/application/console.go` — слой application: меню, ввод/вывод, связка сценариев
- `internal/di/container.go` — сборка контейнера с выбором хранилища (`go.uber.org/dig`)
- `internal/domain/entity/` — доменные сущности
  - `bank_account.go`, `category.go`, `operation.go`, `types.go`
- `internal/domain/factory/factory.go` — фабрика доменных объектов с валидацией
- `internal/domain/repository/` — интерфейсы репозиториев и провайдера хранилища
- `internal/domain/service/` — фасады домена
  - `account_facade.go`, `category_facade.go`, `operation_facade.go`, `analytics_facade.go`, `import_facade.go`, `export_facade.go`
- `internal/infrastructure/` — инфраструктура
  - `memory/`, `sqlite/` — провайдеры хранилища
  - `proxy/` — кэш-прокси над SQLite провайдером
  - `serialization/importer/` — импорт (Template Method)
  - `serialization/exporter/` — экспорт (Visitor)
- `internal/commands/` — сценарии и декораторы
  - `command.go` (интерфейс Command), `decorators.go` (тайминг)
  - `scenarios/*.go` — конкретные команды

### Паттерны и где применены

- **Фасад (Facade)**: `internal/domain/service/*_facade.go`
  - Инкапсулируют операции над сущностями и сценарии (например, корректировка баланса при CRUD операций)
- **Команда (Command)**: `internal/commands/scenarios/*.go`
  - Пользовательские сценарии вынесены в команды
- **Декоратор (Decorator)**: `internal/commands/decorators.go`
  - Обертка команд таймингом исполнения
- **Шаблонный метод (Template Method)**: `internal/infrastructure/serialization/importer/*`
  - Общий конвейер импорта с различающейся фазой парсинга (CSV/JSON/YAML)
- **Посетитель (Visitor)**: `internal/infrastructure/serialization/exporter/*`
  - Обход доменных коллекций для формирования CSV/JSON/YAML
- **Фабрика (Factory)**: `internal/domain/factory/factory.go`
  - Единая точка создания сущностей с инвариантами (например, сумма операции > 0)
- **Прокси (Proxy)**: `internal/infrastructure/proxy/provider.go`
  - Кэш поверх провайдера SQLite: чтение из кэша, запись сквозная

### SOLID и GRASP

- **SRP**: разделение ответственности — сущности, фасады, импортеры/экспортеры, слой application
- **OCP**: новые форматы импорта/экспорта добавляются новыми реализациями без модификации конвейера
- **LSP**: репозитории взаимозаменяемы (memory/sqlite через общий интерфейс провайдера)
- **ISP**: узкие интерфейсы репозиториев (`Accounts()`, `Categories()`, `Operations()`) и фасадов
- **DIP**: зависимости через интерфейсы; связывание в `internal/di/container.go` (`dig`)
- **High Cohesion / Low Coupling**: слоистая архитектура, интерфейсы, отсутствие циклических зависимостей

### Инструкция по запуску

1. Установить зависимости
2. Запуск интерактивного приложения:

```bash
go run ./cmd/app
```