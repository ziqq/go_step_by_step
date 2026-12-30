# 69. Ограничить простой в транзакции PostgreSQL

[English version](../69-idle-transaction-timeout.md) · [Запускаемый пример](../../lessons/69-idle-transaction-timeout/main.go) · [Тесты](../../lessons/69-idle-transaction-timeout/main_test.go)

В [уроке 68](68-idle-transactions.md) отдельное соединение наблюдало за сессией, которая ждала команды клиента. Здесь PostgreSQL ограничивает ожидание через `idle_in_transaction_session_timeout`. По истечении лимита PostgreSQL закрывает сессию и откатывает открытую транзакцию. Пул Go может выполнить следующий запрос на другом соединении. [Таймауты PostgreSQL](https://www.postgresql.org/docs/17/runtime-config-client.html#GUC-IDLE-IN-TRANSACTION-SESSION-TIMEOUT)

Лимит из [урока 67](67-statement-budget.md) действует во время выполнения SQL-команды. Лимит простоя действует между командами, пока транзакция открыта. Контекст Go может ограничить всю операцию, включая получение соединения из пула. В бэкенде чата `LoadMessageHistory` читает страницу истории вместе с её ревизией и завершает транзакцию для чтения перед возвратом. Снимок освобождается до того, как вызывающий код перейдёт к другой работе.

## Задаём лимит одной транзакции

Этот фрагмент SQL выполняется внутри транзакции. Третий аргумент `set_config` ограничивает действие настройки текущей транзакцией. В примере используется намеренно короткий лимит во временной базе.

```sql
SELECT pg_backend_pid(),
       set_config('idle_in_transaction_session_timeout', '250ms', true);
```

Транзакция больше не отправляет команды. Отдельное соединение периодически читает `pg_stat_activity` под дедлайном Go, пока исходный PID не исчезнет. Пример проверяет, что commit завершается ошибкой, а новый запрос из пула проходит на другом серверном процессе. Изменение PID подтверждает потерю сессии независимо от конкретной ошибки соединения или драйвера. PostgreSQL определяет `25P03` для таймаута простоя в транзакции. Вызывающий код Go может получить только ошибку соединения. [Коды SQLSTATE PostgreSQL](https://www.postgresql.org/docs/17/errcodes-appendix.html)

## Проверка из корня репозитория

Запустите временный PostgreSQL 17 и задайте `DATABASE_URL` и `POSTGRES_TEST_URL` по [уроку 54](54-pool-wait.md).

```sh
go run ./lessons/69-idle-transaction-timeout
gofmt -l lessons/69-idle-transaction-timeout/*.go
go test -count=1 -v ./lessons/69-idle-transaction-timeout
go test ./...
go test -race ./...
go vet ./...
```

```text
idle transaction: PostgreSQL closed the session
commit: failed
pool: SELECT 1 succeeded on another backend
```

Интеграционный тест выполняет ту же последовательность действий. Без `POSTGRES_TEST_URL` он пропускается.

## Практика · Классифицировать полученную ошибку транзакции

Реализуйте `classifyTxFailure(err error) txFailure` в [practice.go](../../lessons/69-idle-transaction-timeout/practice.go). Классифицируйте отдельную ошибку или цепочку её обёрток по константам из файла.

1. Для nil верните `failureNone`. Сопоставьте `context.Canceled` с `failureContextCanceled`, а `context.DeadlineExceeded` с `failureContextDeadline`.

2. Для `*pgconn.PgError` сопоставьте `25P03` с `failureIdleTimeout`, `57014` с `failureQueryCanceled`, а `55P03` с `failureLockUnavailable`.

3. Распознавайте ошибки внутри обёрток. Для остальных ошибок возвращайте `failureUnknown`, включая EOF, `sql.ErrTxDone`, незнакомые значения SQLSTATE и обычный текст с похожим кодом.

```sh
go test -tags practice -count=1 -v ./lessons/69-idle-transaction-timeout -run '^TestPractice'
```

## Типичные ошибки и критерий завершения

Опрос через транзакцию отправит новую команду наблюдаемой сессии. Оставьте в пуле место для двух соединений. Дедлайн Go должен быть длиннее демонстрационного лимита, чтобы отмена контекста не скрыла событие. Работающий пул после разрыва связи может выполнять новые запросы. Потерянную транзакцию уже нельзя завершить через commit. Используйте категории ошибок для диагностики. Например, `57014` может означать отмену запроса по другой причине, помимо `statement_timeout`.

Задание завершено, когда тесты с тегом `practice` проходят и вы можете объяснить, почему прежний PID исчез, почему новый запрос проходит и что один только EOF говорит о таймауте.
