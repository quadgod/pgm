# pgm

[English](README.md)

Утилита для управления миграциями PostgreSQL.

Для сборки нужен Go 1.27.5 или новее (см. [go.mod](../../go.mod)).
Из корня репозитория выполните `go install ./cmd/pgm`.

## Примеры

```shell
# Создаёт файлы {ts}_initial.up.sql и {ts}_initial.down.sql в каталоге migrations.
pgm --command=create --migrationsDir=./migrations --migrationName=initial
```

```shell
# Применяет новые миграции. При несовпадении имён возвращает ошибку.
pgm \
  --command=migrate \
  --migrationsDir=./migrations \
  --migrationsTableSchema=jobs \
  --migrationsTable=migrations \
  --connectionString="$PG_CONNECTION_STRING" \
  --priority=db
```

```shell
# Для разработки: откатывает миграции до первого расхождения
# и применяет оставшиеся миграции из файлов. Пустая папка откатывает всё.
pgm \
  --command=migrate \
  --migrationsDir=./migrations \
  --migrationsTableSchema=jobs \
  --migrationsTable=migrations \
  --connectionString="$PG_CONNECTION_STRING" \
  --priority=fs
```

```shell
# Откатывает только последнюю миграцию, используя SQL из базы данных.
pgm --command=down --migrationsDir=./migrations --migrationsTableSchema=jobs \
  --connectionString="$PG_CONNECTION_STRING"
```
