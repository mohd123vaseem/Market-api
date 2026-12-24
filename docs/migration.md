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

## How do `m.Up()` and `m.Steps()` know which files to run?

We connected them in `migrate.New`. When we created `m`, we gave it two things:

```go
m, err := migrate.New(
	"file://migrations", // 1. where the .sql files are
	cfg.DatabaseUrl,     // 2. which database
)
```

`m` remembers both. So `m.Up()` and `m.Steps()` need no arguments: they already know the folder and the database.

### How it picks the right files

It goes by the file names:

```
000001_create_listings_table.up.sql
│      │                     │
│      │                     └ up = apply, down = undo
│      └ just a name for us
└ version number: decides the order
```

### How it knows what's already done

The first time it runs, golang-migrate creates a small table in our database called `schema_migrations`. It stores the version number our database is at.

Think of a bookmark: the files are the pages, `schema_migrations` is the bookmark, and `Up` reads from the bookmark to the end of the book.

### What each function does

**`m.Up()`:**
1. It reads `schema_migrations`: say the database is at version 1.
2. It looks in the folder for `.up.sql` files with a higher number.
3. It runs them in order (2, then 3, and so on) and saves the new version.

If there are none, it returns `no change`.

**`m.Steps(n)`:** the same thing, but only `n` steps:
- `m.Steps(2)` runs the next 2 `.up.sql` files.
- `m.Steps(-1)` runs the `.down.sql` file for the current version, undoing only the last migration.

**`m.Down()`:** runs every `.down.sql` file, from the newest back to the oldest, back to an empty database.

| Function | What it runs |
|---|---|
| `m.Up()` | All new `.up.sql` files |
| `m.Steps(2)` | The next 2 `.up.sql` files |
| `m.Steps(-1)` | Only the last `.down.sql` file |
| `m.Down()` | All `.down.sql` files: undoes everything |

> **Important:** never edit a migration file after it has run. golang-migrate only checks the version number, so it won't notice the change. For a new change, add a new file like `000002_...`.

See also: [Database Connection Pool](database-connection-pool.md).
