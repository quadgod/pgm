# Guide for AI assistants

[Русский](AGENTS.ru.md)

## Keeping instructions in sync

- `AGENTS.md` is the default English version and `AGENTS.ru.md` is the Russian version. Edits can start in either file.
- Whenever you add, change, move, or delete text in one file, immediately mirror the change in the other. Include both files in the same commit.
- If both versions changed independently, reconcile the changes in both directions and retain all compatible instructions. Ask the user to resolve conflicts.
- Before finishing, compare the sections, lists, and examples in both versions. Keep the meaning and order of instructions aligned. Use identical commands, paths, names, and version numbers.

## Project overview

This Go project manages PostgreSQL database migrations. The `pgm` command-line utility creates and runs database migrations.

## Project structure

The project follows the standard Go project layout:

- `cmd/pgm/` - application entry point and CLI
- `pkg/pgm/` - core business logic:
  - `cli/` - CLI command handling
  - `db/` - database operations
  - `fs/` - migration file operations
- `sandbox/` - test environment with examples
- `scripts/` - build scripts
- `go.mod`, `go.sum` - dependency management

## Technology stack

- **Language**: Go 1.27.5 or later. CI reads the version from `go.mod`.
- **Database**: PostgreSQL via pgx/v5. Tests and the sandbox use `postgres:19.0`.
- **Testing**: testify, testcontainers-go (PostgreSQL requires a running Docker engine)
- **Linting**: golangci-lint v2 with Go 1.27 support
- **Task runner**: Taskfile (https://taskfile.dev/)

## Agent conventions

- **Responses**: respond to Russian prompts in Russian using Cyrillic characters.
- **Project language**: use English for code, CLI messages, errors, help text, test data, and executable examples, including commands in Russian documentation.
- **Translations**: place the Russian translation in a comment above the English text or example. In Go, separate the translation from the English documentation comment with a blank line so `go doc` displays English.
- **Documentation**: use `README.md` for English and `README.ru.md` for Russian. Update both versions when examples change.

### Coding style

- Follow standard Go style (`gofmt`, `goimports`).
- Use `golangci-lint` to check the code.
- Use camelCase for local variables and PascalCase for exported names.
- Document every exported function and type.

### Code organization

- Keep business logic separate from CLI interfaces.
- Use interfaces for abstractions.
- Handle errors explicitly.
- Use contexts for long-running operations.

### Testing

- Write tests for every public function.
- Use `testcontainers-go` for database integration tests.
- Run tests with `task test`.
- Maintain more than 80% coverage for critical code.

## Development commands

### Linting
```bash
task lint
```

### Testing
```bash
task test
```

### Build
```bash
task pgm:build
```

## Database operations

- Sandbox migrations live in `sandbox/migrations/`.
- File names follow the patterns `<timestamp>_<name>.up.sql` and `<timestamp>_<name>.down.sql`.
- Explicitly set the migration table schema for `migrate` and `down`, for example `--migrationsTableSchema=public`.
- When upgrading PostgreSQL, keep the image in `pkg/pgm/cli/migrate_test.go` and `sandbox/migrations/compose.yml` in sync. For major upgrades, migrate sandbox data with `pg_upgrade` or a dump and restore.
- `task migsbox:demo` uses a separate temporary container with the same image to demonstrate `--priority=fs` rollback without changing the main sandbox's database or files.

## Common tasks

### Adding a feature

1. Create a feature branch from `main`.
2. Implement the feature in the appropriate package.
3. Add tests.
4. Update documentation as needed.
5. Run the linter and tests.
6. Create a pull request.

### Fixing bugs

1. Reproduce the problem with a test.
2. Fix the bug.
3. Verify that the test passes.
4. Run the full project test suite.

### Refactoring

- Preserve API compatibility.
- Update tests alongside the code.
- Verify that all commands still work after the changes.

## Dependencies

- Manage dependencies through `go.mod`.
- Update dependencies including tests: `go get -u -t ./...`, `go mod tidy`, and `go mod verify`.
- After upgrading Go, review `go fix -diff ./...` and update documented requirements.
- Only commit changes to `go.sum` as part of a dependency update.

## Releasing a version

1. Set the version without `v` in `pkg/pgm/version.go`.
2. Run `task lint`, `task pgm:build`, and `task test` with Docker running.
3. Verify the release build with `bash scripts/build-release.sh vX.Y.Z`, substituting the intended version.
4. Publish the `vX.Y.Z` tag on the tested commit. CI checks the tag against `pgm --version` and builds archives from that commit.

## Useful links

- [Go Best Practices](https://github.com/golang-standards/project-layout)
- [Effective Go](https://go.dev/doc/effective_go)
- [Taskfile Documentation](https://taskfile.dev/)
