#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")"
work=$(cd "$(mktemp -d "${TMPDIR:-/tmp}/pgm-demo.XXXXXXXX")" && pwd -P)
container=""
cleanup() {
  if [[ -n "$container" ]]; then
    docker rm -f "$container" >/dev/null
  fi
  rm -rf "$work"
}
trap cleanup EXIT

# Используем только образ из Compose, без порта и каталога данных песочницы.
# Reuse the Compose image, with a private data volume and a random local port.
image=$(docker compose -f compose.yml config --images)
echo "Starting an isolated $image container..."
container=$(docker run --rm -d -p 127.0.0.1::5432 \
  -e POSTGRES_USER=sandbox -e POSTGRES_PASSWORD=sandbox -e POSTGRES_DB=test \
  "$image" -c log_statement=ddl -c 'log_line_prefix=%a ')
address=$(docker port "$container" 5432/tcp)
dir="$work/migrations"
mkdir "$dir"
cp ./*.up.sql ./*.down.sql "$dir/"
go build -o "$work/pgm" ../../cmd/pgm

until docker exec "$container" pg_isready -q -h 127.0.0.1 -U sandbox -d test; do
  if (( SECONDS >= 60 )); then
    docker logs "$container" >&2
    exit 1
  fi
  sleep 1
done

print_pgm() {
  printf '\n$ pgm'
  local arg display
  for arg in "$@"; do
    display=${arg//$dir/<migrationsDir>}
    case "$display" in
      *\"*|*\'*|*' '*) printf ' %q' "$display" ;;
      *) printf ' %s' "$display" ;;
    esac
  done
  printf '\n'
}

pgm() {
  print_pgm "$@"
  "$work/pgm" "$@" | sed "s|$work|<temporary-dir>|g"
}

migrate() {
  local stage=$1
  echo "Files in migration order:"
  (cd "$dir" && printf '  %s\n' *.up.sql)
  (
    args=(--command=migrate --priority=fs --migrationsDir="$dir"
      --migrationsTableSchema=public --migrationsTable=migrations
      --connectionString="postgres://sandbox:sandbox@$address/test?application_name=$stage")
    print_pgm "${args[@]}"
    "$work/pgm" "${args[@]}" | sed "s|$work|<temporary-dir>|g"
  )

  # Показываем реальные операции этого запуска, включая удалённые и заново созданные таблицы.
  # Show this run's actual DDL, including tables dropped and recreated in one transaction.
  echo
  echo "PostgreSQL statements in execution order:"
  docker logs "$container" 2>&1 |
    sed -nE "s/^$stage .*statement: ((CREATE|DROP) TABLE public\\.[a-z_]+).*/  \\1/p"
  echo "Tables and migration history after commit:"
  docker exec "$container" psql -X -v ON_ERROR_STOP=1 -U sandbox -d test \
    -c '\dt public.*' \
    -c 'SELECT migration_name FROM public.migrations ORDER BY migration_name'
}

# Сначала применяем исходные миграции.
printf '\n=== 1. Apply the original migrations ===\n'
migrate original

# Временная метка помещает новую миграцию между users и projects.
printf '\n=== 2. Insert user_profiles between users and projects ===\n'
rm -rf "$dir"
mkdir "$dir"
cp ./*.up.sql ./*.down.sql "$dir/"
pgm --command=create --migrationsDir="$dir" --migrationName=create_user_profiles
name=1765489000000_create_user_profiles
for direction in up down; do
  generated=("$dir"/*_create_user_profiles."$direction".sql)
  echo "Timestamp override: ${generated[0]##*/} -> $name.$direction.sql"
  mv "${generated[0]}" "$dir/$name.$direction.sql"
done
cat > "$dir/$name.up.sql" <<'SQL'
CREATE TABLE public.user_profiles (
    user_id bigint PRIMARY KEY REFERENCES public.users (id),
    display_name text NOT NULL
);
SQL
echo 'DROP TABLE public.user_profiles;' > "$dir/$name.down.sql"

# Первая миграция совпадает. Со второй позиции pgm откатывает историю и применяет файлы.
printf '\n=== 3. Reconcile with --priority=fs (no manual down) ===\n'
echo "Position 2: database = create_projects, files = create_user_profiles."
echo "Keep users. Roll back from the end to the mismatch, then apply the remaining files."
migrate reconciled
echo "Demo complete. Removing the temporary container and migration files."
