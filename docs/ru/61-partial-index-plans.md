# 61. Сравнить generic и custom plan для частичного индекса

[English version](../61-partial-index-plans.md) · [Запускаемый пример](../../lessons/61-partial-index-plans/main.go) · [Тесты](../../lessons/61-partial-index-plans/main_test.go)

В уроке 60 мы сравнили планы запроса до и после добавления индекса. Теперь индекс остаётся на месте, а PostgreSQL меняет способ планирования подготовленного запроса. В backend чата частичный индекс отложенных сообщений использует условие `status = 'pending'`. Возьмём такое же условие для учебной очереди.

## План должен доказать условие индекса

В частичный индекс попадают только строки, удовлетворяющие его условию. PostgreSQL может использовать индекс, если при планировании установит, что запросу нужны только такие строки. Для `status = $1` custom plan видит переданное значение `pending`. Generic plan должен подходить и для других статусов, поэтому для этого запроса индекс использовать нельзя. Операция очереди, которая всегда читает ожидающие задания, может оставить статус литералом и передавать курсор параметром.

Ниже фрагмент с фиксированным статусом. [Программа на Go](../../lessons/61-partial-index-plans/main.go) заполняет временную таблицу, создаёт индекс по `id` с условием на статус и готовит оба запроса на одном соединении.

```sql
PREPARE lesson61_pending (bigint) AS
SELECT id FROM pg_temp.lesson61_jobs
WHERE status = 'pending' AND id > $1
ORDER BY id LIMIT 5
```

Пример выбирает режим через `plan_cache_mode` внутри транзакции. Он выполняет `EXPLAIN (ANALYZE, TIMING OFF, FORMAT JSON) EXECUTE` в той же сессии и сравнивает узел под `Limit`. В режиме `auto` PostgreSQL выбирает план по своим оценкам. Принудительный режим позволяет отдельно воспроизвести каждый случай. [Частичные индексы](https://www.postgresql.org/docs/17/indexes-partial.html) · [PREPARE](https://www.postgresql.org/docs/17/sql-prepare.html)

## Проверка из корня репозитория

Используйте временный PostgreSQL 17 и задайте `DATABASE_URL` и `POSTGRES_TEST_URL` по [инструкции из урока 54](54-pool-wait.md).

```sh
go run ./lessons/61-partial-index-plans
gofmt -l lessons/61-partial-index-plans/*.go
go test -count=1 -v ./lessons/61-partial-index-plans
go test ./...
go test -race ./...
go vet ./...
```

Один результат на учебных данных:

```text
custom, status parameter: Index Only Scan, rows=5, index=lesson61_jobs_pending_idx
generic, status parameter: Sort, rows=5
generic, fixed status: Index Only Scan, rows=5, index=lesson61_jobs_pending_idx
```

Интеграционные тесты проверяют выбор индекса и пять фактических строк во всех трёх случаях. Отдельный тест проверяет, что выбранный режим не сохраняется за пределами транзакции. Без `POSTGRES_TEST_URL` тесты с базой пропускаются.

## Практика · Прочитать счётчики планов

Допишите `preparedPlanCounts(ctx context.Context, conn *sql.Conn, name string) (planCounts, error)` в [practice.go](../../lessons/61-partial-index-plans/practice.go). Используйте представление `pg_prepared_statements`, которое описывает переданную сессию. [Описание представления](https://www.postgresql.org/docs/17/view-pg-prepared-statements.html)

1. Для пустого имени или имени только из пробельных символов верните нулевые счётчики и `errStatementName` до обращения к соединению.

2. Верните `generic_plans` и `custom_plans` для точного имени на переданном соединении. Передавайте имя параметром запроса. Для существующего запроса, который ещё не выбирал план, верните два нуля без ошибки.

3. Если имя не найдено (`sql.ErrNoRows`) или запрос завершился ошибкой, верните нулевые счётчики и сохраните ошибку. В готовых [тестах](../../lessons/61-partial-index-plans/practice_test.go) есть другая сессия, отмена контекста и закрытое соединение.

```sh
go test -tags practice -count=1 -v ./lessons/61-partial-index-plans -run '^TestPractice'
```

## Типичные ошибки и критерий завершения

Запрос через пул может попасть в другую сессию, где подготовленного оператора нет. Используйте одно соединение. Не меняйте глобальный режим планирования ради одного случая. Сравнивайте планы на характерных данных и аргументах: возможность использовать индекс ещё не гарантирует, что планировщик его выберет.

Практика завершена, когда тесты с тегом проходят и вы можете объяснить, почему generic plan с фиксированным статусом использует индекс даже с параметром курсора.
