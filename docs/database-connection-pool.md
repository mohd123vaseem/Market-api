# Database Connection Pool in Go

## What is a connection pool?

Opening a connection to the database is slow. So instead of opening a new one for every query, Go keeps a **pool** of open connections and reuses them.

`sql.Open` returns a `*sql.DB`. Despite the name, it's not one connection: it's the **pool** that manages many connections for us.

Think of a taxi company: the taxis are the connections, and the passengers are the queries that need the database.

```
Request → needs DB → free connection in pool?
                     ├ yes → use it → give it back to the pool
                     └ no  → under 25 open? → open a new one
                                    else    → wait for one to be free
```

## Our settings

```go
db.SetMaxOpenConns(25)
db.SetMaxIdleConns(25)
db.SetConnMaxLifetime(5 * time.Minute)
```

### 1. `SetMaxOpenConns(25)`: how many at the same time

At most 25 taxis on the road.

- Up to 25 database queries can run at the same time.
- If a 26th comes along, it **waits** until a connection is free.
- This protects the database, which can only handle so many connections.

### 2. `SetMaxIdleConns(25)`: how many can wait unused

At most 25 taxis parked and ready.

- "Idle" means open but not in use right now.
- When a query finishes, its connection stays open and waits, so the next query can use it straight away instead of opening a new one.
- Since this is also 25, Go never needs to close a free connection because of this limit.

### 3. `SetConnMaxLifetime(5 * time.Minute)`: how old a connection can get

Each connection is replaced with a new one after 5 minutes, even if nothing is wrong with it. Like milk: after 5 minutes it's "expired", so Go throws it away and uses a fresh one.

```
0:00         Connection is opened
0:00 - 5:00  Used again and again for many queries
5:00         It's now too old → Go closes it
             The next query gets a brand new connection
```

- The 5 minutes count from when the connection was **opened**, not from when it was last used. Being busy doesn't make it younger.
- Go never cuts a connection in the middle of a query. If it's in use at 5:00, Go waits until the query finishes, then closes it.

**Why throw away something that works?** A connection open for a long time can quietly go bad: the database might restart or move to a new machine, or a cloud network or firewall might drop connections it thinks have been open too long. Go wouldn't notice until a query fails. Replacing connections regularly keeps them fresh, and opening one new connection every few minutes costs very little.

## Summary

| Setting | Controls | Taxi example |
|---|---|---|
| `SetMaxOpenConns` | How many can be used at the same time | Taxis on the road |
| `SetMaxIdleConns` | How many can wait unused | Taxis parked and ready |
| `SetConnMaxLifetime` | How old a connection can get | Retire each taxi after 5 minutes |

## Important

- **`sql.Open` doesn't actually connect.** It only prepares the pool, so a wrong password won't show up as an error there. Call `db.Ping()` to check the connection for real at startup.
- **The driver must be imported.** `sql.Open("pgx", ...)` only works if the pgx driver is imported somewhere, usually as `_ "github.com/jackc/pgx/v5/stdlib"`.

See also: [Server Request and Response](server-request-response.md).
