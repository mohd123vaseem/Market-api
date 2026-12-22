# Migrations: How `os.Args` Works

## How does `os.Args` know to pick only the migration args?

It doesn't need to know. `cmd/migrate` and `cmd/api` are **two separate programs**, and each one gets only the words from the command that started it.

When we run `make migrate-up`, make runs:

```
go run ./cmd/migrate/main.go up
```

Go builds and starts **only the migrate program**, and gives it its arguments. Inside that program:

| | Value |
|---|---|
| `os.Args[0]` | the program's own path (Go's temporary build of `main.go`) |
| `os.Args[1]` | `up` |

So `os.Args[1]` is `"up"`, and the `switch` goes to the `case "up":` branch:

```go
switch os.Args[1] {
case "up":
	log.Println("Running migrations up...")
case "down":
	log.Println("Rolling back migrations down...")
default:
	log.Fatalf("Unknown migration command: %s. Use 'up' or 'down'.", os.Args[1])
}
```

The API program never sees `up`, because it's a different program started by a different command (`./bin/api.exe`). Each program has its own `os.Args`, like two people each getting their own letter.

## Why `[1]` and not `[0]`?

`os.Args[0]` is always the program's own path, so our arguments start at `[1]`.

That's also why we check `len(os.Args) < 2`: it means "no argument was given after the program name".

```go
if len(os.Args) < 2 {
	log.Fatal("Please provide a migration command arg: up or down")
}
```

## Running it

| Command | `os.Args[1]` |
|---|---|
| `make migrate-up` | `up` |
| `make migrate-down` | `down` |
| `go run ./cmd/migrate/main.go` | none, so the program stops with the message above |

## What does `migrate.New(...)` take?

```go
m, err := migrate.New(
	"github://mattes:personal-access-token@mattes/migrate_test", // 1. where the .sql files are
	"postgres://localhost:5432/database?sslmode=enable")          // 2. which database to change
```

1. **Source:** where the migration files are. This example (from the golang-migrate README) reads them from a GitHub repo called `mattes/migrate_test`. Ours are in our own `migrations` folder.
2. **Database:** the PostgreSQL database to apply them to.

`m` is the "migrator": the tool we then call to apply changes (`m.Up()`) or undo them (`m.Down()`).

## What are the 3 imports for?

golang-migrate is split into small parts, so we only load the ones we need.

```go
"github.com/golang-migrate/migrate/v4"                       // 1. the main tool
_ "github.com/golang-migrate/migrate/v4/database/postgres"   // 2. talks to PostgreSQL
_ "github.com/golang-migrate/migrate/v4/source/github"       // 3. reads .sql files from GitHub
```

1. **The main tool:** gives us `migrate.New`, `m.Up()` and `m.Down()`. It doesn't know how to talk to any database, or where to find files.
2. **The PostgreSQL part:** teaches it how to talk to PostgreSQL. Other parts exist for MySQL, SQLite and so on.
3. **The GitHub part:** teaches it how to read `.sql` files from a GitHub repo. Other parts read from a local folder (`source/file`), and so on.

Think of a drill: the **main tool** is the drill body, the **postgres** part is the drill bit for this kind of wall, and the **github** part is the box the screws come from. The drill body alone can't do anything.

### Why the `_`?

Same as the pgx driver. We never write `postgres.` or `github.` in our code; we only use the main tool (`migrate.New`). Loading parts 2 and 3 adds them to the main tool's list:

- `"postgres://..."` → the postgres part handles it
- `"github://..."` → the github part handles it

Without these imports, `migrate.New` would fail with an "unknown driver" error for both addresses.

**For our project:** our files are in a local folder, so we use `_ "github.com/golang-migrate/migrate/v4/source/file"` instead of the github part, and `"file://migrations"` as the source address.

See also: [Database Connection Pool](database-connection-pool.md).
