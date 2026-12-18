# pgm

[Русский](README.ru.md)

Command-line utility for PostgreSQL migrations.

Building requires Go 1.27.5 or later (see [go.mod](../../go.mod)).
Run `go install ./cmd/pgm` from the repository root.

## Examples

```shell
# Create {ts}_initial.up.sql and {ts}_initial.down.sql in the migrations directory.
pgm --command=create --migrationsDir=./migrations --migrationName=initial
```

```shell
# Apply new migrations. Conflicting migration names cause an error.
pgm \
  --command=migrate \
  --migrationsDir=./migrations \
  --migrationsTableSchema=jobs \
  --migrationsTable=migrations \
  --connectionString="$PG_CONNECTION_STRING" \
  --priority=db
```

```shell
# Development only: roll back from the first mismatch and apply the remaining files.
# An empty directory rolls back all migrations.
pgm \
  --command=migrate \
  --migrationsDir=./migrations \
  --migrationsTableSchema=jobs \
  --migrationsTable=migrations \
  --connectionString="$PG_CONNECTION_STRING" \
  --priority=fs
```

```shell
# Roll back only the last migration using the SQL stored in the database.
pgm --command=down --migrationsDir=./migrations --migrationsTableSchema=jobs \
  --connectionString="$PG_CONNECTION_STRING"
```
