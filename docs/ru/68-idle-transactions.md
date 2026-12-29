# 68. Найти простаивающие транзакции в PostgreSQL

[English version](../68-idle-transactions.md) · [Запускаемый пример](../../lessons/68-idle-transactions/main.go) · [Тесты](../../lessons/68-idle-transactions/main_test.go)

Соединение может ждать следующую команду клиента с открытой транзакцией. Транзакция при этом может удерживать блокировки или сохранять старый снимок, который мешает VACUUM очищать устаревшие версии строк. `statement_timeout` из [урока 67](67-statement-budget.md) действует во время выполнения команды. Отдельная настройка `idle_in_transaction_session_timeout` позволяет PostgreSQL завершить сессию, которая слишком долго ждёт с открытой транзакцией. [Таймауты PostgreSQL](https://www.postgresql.org/docs/17/runtime-config-client.html#GUC-IDLE-IN-TRANSACTION-SESSION-TIMEOUT)

В бэкенде чата `LoadMessageHistory` читает страницу истории и её ревизию в одной транзакции `REPEATABLE READ` для чтения. После чтения функция вызывает commit, а на случай ошибки заранее откладывает rollback. Операции вроде запроса к внешнему сервису стоит выполнять за границами этой транзакции, чтобы быстрее освободить снимок.

## Наблюдаем за сессией из другого соединения

Пример получает отдельное соединение `*sql.Conn`, читает PID его серверного процесса через `pg_backend_pid()` и выполняет команду в транзакции для чтения. Пока первое соединение занято, запрос через `*sql.DB` использует второе. Этот фрагмент SQL читает состояние нужной сессии без текста её запросов.

```sql
SELECT pid, state, xact_start, state_change
FROM pg_stat_activity
WHERE pid = $1 AND datname = current_database();
```

- `idle in transaction` означает, что транзакция открыта и PostgreSQL ждёт очередную команду клиента.

- `idle in transaction (aborted)` означает, что команда завершилась ошибкой и клиенту нужно завершить транзакцию. В примере ошибка возникает при делении на ноль, после чего следует rollback.

- `idle` после rollback означает, что соединение ждёт очередную команду без открытой транзакции.

По `state_change` можно измерить время в **текущем состоянии**. По `xact_start`, если значение доступно, можно узнать возраст транзакции. Долгая транзакция могла перейти в текущее состояние простоя всего несколько мгновений назад. [Статистика активности PostgreSQL](https://www.postgresql.org/docs/17/monitoring-stats.html#MONITORING-PG-STAT-ACTIVITY-VIEW)

## Проверка из корня репозитория

Запустите временный PostgreSQL 17 и задайте `DATABASE_URL` и `POSTGRES_TEST_URL` по [уроку 54](54-pool-wait.md).

```sh
go run ./lessons/68-idle-transactions
gofmt -l lessons/68-idle-transactions/*.go
go test -count=1 -v ./lessons/68-idle-transactions
go test ./...
go test -race ./...
go vet ./...
```

```text
idle in transaction
idle in transaction (aborted)
idle
```

Интеграционный тест проверяет три состояния одного серверного процесса и убеждается, что после rollback `xact_start` становится NULL. Без `POSTGRES_TEST_URL` тест пропускается.

## Практика · Найти транзакции, которые простаивают слишком долго

Реализуйте `staleIdlePIDs(samples []activitySample, now time.Time, minIdle time.Duration) ([]int, error)` в [practice.go](../../lessons/68-idle-transactions/practice.go). На входе готовый снимок с одной строкой на PID. Используйте только переданные строки и время.

1. Принимайте положительный `minIdle`. В остальных случаях верните `errInvalidIdleAge` и ни одного PID.

2. Учитывайте только `idle in transaction` и `idle in transaction (aborted)` с валидным `state_change` давностью не меньше `minIdle`. Включайте точную границу. Пропускайте отсутствующие метки и метки из будущего. У прерванной транзакции `xact_start` может быть NULL, это поле не влияет на отбор.

3. Возвращайте PID в порядке от самого раннего `state_change`. При равных метках сортируйте по возрастанию PID. Не меняйте входной срез. Для пустого снимка с допустимым порогом верните пустой результат без ошибки.

```sh
go test -tags practice -count=1 -v ./lessons/68-idle-transactions -run '^TestPractice'
```

## Типичные ошибки и критерий завершения

Выполняйте запрос наблюдения на другом соединении и оставляйте в пуле место для обеих сессий. Запрос на наблюдаемом соединении разбудит его и покажет свою активность. Выполняйте запросы наблюдения вне долгой транзакции, внутри которой PostgreSQL может повторно выдавать закэшированные сведения об активности. При наблюдении за сессиями других пользователей учитывайте поля с NULL и доступность данных для вашей роли. [Снимки статистики и права доступа PostgreSQL](https://www.postgresql.org/docs/17/monitoring-stats.html#MONITORING-STATS-VIEWS)

Задание завершено, когда тесты с тегом `practice` проходят и вы можете объяснить, почему после rollback соединение переходит в `idle` и зачем фильтру время смены состояния.
