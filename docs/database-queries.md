# Database Queries in Go

## What are `db.Query` and `db.Exec`?

Both come from **Go's built-in `database/sql` package**. `db` is our `*sql.DB` pool, and these are its methods. pgx does the real talking to PostgreSQL underneath, but we never call pgx directly:

```
db.Exec / db.Query (database/sql) → pgx driver → PostgreSQL
```

The difference is whether we **get rows back**:

| | Use for | Returns |
|---|---|---|
| `db.Query` | `SELECT` | `*sql.Rows`: the rows, read one by one |
| `db.Exec` | `INSERT`, `UPDATE`, `DELETE` | `sql.Result`: just a summary, no rows |
| `db.QueryRow` | `SELECT` for exactly one row | `*sql.Row`: one row |

### `db.Query`: "give me data"

```go
rows, err := db.Query(`SELECT id, title FROM listings`)
defer rows.Close()
for rows.Next() {
	rows.Scan(&id, &title)
}
```

It borrows a connection from the pool and keeps it until we call `rows.Close()`. That's why `defer rows.Close()` matters: without it, the connection never goes back to the pool.

### `db.Exec`: "do something"

```go
result, err := db.Exec(`DELETE FROM listings WHERE id = $1`, id)
n, err := result.RowsAffected() // how many rows were deleted
```

It borrows a connection, runs the command, and gives it back right away. We only get a summary, like the number of rows changed.

### `db.QueryRow`: "give me one row"

For exactly one row, such as getting one listing by ID:

```go
err := db.QueryRow(`SELECT title FROM listings WHERE id = $1`, id).Scan(&title)
```

It needs no loop and no `Close`. If no row matched, `err` is `sql.ErrNoRows`, which we can turn into a 404.

### Context versions

Each one also has a `Context` version (`QueryContext`, `ExecContext`, `QueryRowContext`) that stops the query if the client disconnects. In a handler, pass `r.Context()`:

```go
rows, err := db.QueryContext(r.Context(), `SELECT id, title FROM listings`)
```

## What are `$1`, `$2` and so on?

They're **placeholders**: numbered empty slots in our SQL that get filled with the values we pass after the query.

```go
db.Exec(`DELETE FROM listings WHERE id = $1`, id)
//                                        │    │
//                                        └────┘ $1 is filled with id
```

The number is the position of the value after the query:

```go
db.Exec(
	`INSERT INTO listings (title, price, city) VALUES ($1, $2, $3)`,
	"Old bike", 5000, "Delhi",
)
// $1 = "Old bike", $2 = 5000, $3 = "Delhi"
```

### Why not just put the value into the SQL text?

Because of **SQL injection**. If we glue the user's input into the query ourselves:

```go
// ❌ never do this
db.Exec("DELETE FROM listings WHERE id = '" + id + "'")
```

a user can send an "ID" that is actually SQL, like `' OR '1'='1`, and the query becomes:

```sql
DELETE FROM listings WHERE id = '' OR '1'='1'
```

That's always true, so it **deletes every listing**.

With `$1`, the query and the values travel **separately**. PostgreSQL treats whatever is in `$1` as plain data, never as SQL. So `' OR '1'='1` is just a weird ID that matches nothing.

Think of a form with blank boxes: the database prints the form (the query) first, then fills in the boxes. Whatever is written in a box can't change the form itself.

**Why `$1` and not `?`:** it's just each database's style. PostgreSQL uses `$1, $2`, while MySQL and SQLite use `?`. The idea is the same.

## What is a UUID?

**UUID** stands for "universally unique identifier". It's a long random ID, like this:

```
3f2a8c1e-9b4d-4c6a-8e2f-1a7b9c0d5e3f
```

It's always the same format: 32 letters and digits, in groups of 8-4-4-4-12, split by dashes. The letters only go from `a` to `f`.

**Where ours come from:** our migration has `id UUID PRIMARY KEY DEFAULT gen_random_uuid()`, so PostgreSQL makes one for each new listing.

**Why not just 1, 2, 3?** UUIDs are random, so:

- nobody can guess other listings' IDs by changing `5` to `6` in the URL,
- two servers can create IDs without ever clashing, with no need to coordinate.

## What does `uuid.Parse` do?

It comes from the `github.com/google/uuid` package. It reads a piece of text and checks that it's a valid UUID.

```go
uuid.Parse("3f2a8c1e-9b4d-4c6a-8e2f-1a7b9c0d5e3f") // OK, err is nil
uuid.Parse("abc")                                  // error: wrong length
uuid.Parse("")                                     // error: empty
```

If it's valid, it also converts it into Go's `uuid.UUID` type. We don't need that part, which is why our code uses `_` for it and keeps only `err`:

```go
if _, err := uuid.Parse(id); err != nil { // only care: is it valid?
	http.Error(w, "invalid listing ID", http.StatusBadRequest)
	return
}
```

**Why check at all:** without it, `DELETE /listings/abc` would reach PostgreSQL, which would reject `abc` as an invalid UUID. Our code would then send a 500 error, as if the server was broken. With the check, the client gets a clear `400 invalid listing ID`, and the database isn't called at all.

See also: [Database Connection Pool](database-connection-pool.md) and [Migrations](migration.md).
