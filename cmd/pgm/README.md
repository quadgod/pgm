# pgm

Утилита для управления миграциями PostgreSQL.

Для сборки нужен Go 1.27.5 или новее (см. [go.mod](../../go.mod)).
Из корня репозитория выполните `go install ./cmd/pgm`.

Пример использования:

```shell
# Создаст файлы миграции в директории migrations с названием {ts}_initial.{up/down}.sql.
pgm --command=create --migrationsDir=./migrations --migrationName=initial
```

```shell
# Применит все миграции из директории migrations к базе данных.
pgm \
  --command=migrate \
  --migrationsDir=./migrations \
  --migrationsTableSchema=jobs \
  --migrationsTable=migrations \
  --connectionString="$PG_CONNECTION_STRING" \
  --priority=db
```

```shell
# Применит все миграции из директории migrations к базе данных.
# При расхождении имён откатит миграции в БД до последней совпадающей
# и применит оставшиеся миграции из файлов.
pgm \
  --command=migrate \
  --migrationsDir=./migrations \
  --migrationsTableSchema=jobs \
  --migrationsTable=migrations \
  --connectionString="$PG_CONNECTION_STRING" \
  --priority=fs
```
