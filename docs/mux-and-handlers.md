# Mux and Handlers in Go

## What is a mux?

A mux is a **router**. It looks at the request's method and path, finds the matching route, and calls its handler. If nothing matches, it sends back a 404.

 # Note. Mux in itself is a handler which handles other handlers

## What is a handler?

A handler is the function the mux chooses for a route. It takes `w` and `r`, and handles the request.

Choosing the correct function is the mux's job. The handler **is** that chosen function.

## Example

```go
package main

import "net/http"

func getProducts(w http.ResponseWriter, r *http.Request) { // handler
	w.Write([]byte("all products"))
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /products", getProducts) // route → handler
	http.ListenAndServe(":8080", mux)
}
```

```
Client → mux (which route?) → getProducts (does the job) → Client
```

Notice it's `getProducts`, not `getProducts()`. We give the function to the mux, which calls it later, when a request comes in.

## Handlers that need extra things (closures)

A handler must look exactly like `func(w, r)`, so there's no room to add something like `db` as a third argument. Instead, we write a function that **makes** the handler:

```go
func ListListings(db *sql.DB) http.HandlerFunc {          // outer: runs once, at startup
	return func(w http.ResponseWriter, r *http.Request) { // inner: the real handler
		// runs on every request, and can use db
	}
}
```

```go
mux.HandleFunc("GET /healthz", handlers.Health)            // the handler itself
mux.HandleFunc("GET /listings", handlers.ListListings(db)) // a call that returns a handler
```

Here we **do** write `()`, but that's fine, because `ListListings` isn't the handler. It returns a reference to the handler without running it.

1. **At startup**, `ListListings(db)` runs. It doesn't handle any request; it just creates the inner function and returns it.
2. `mux.HandleFunc` gets that **inner function**, which is still a reference, not yet run.
3. **On every request** to `/listings`, the mux runs the inner function with `w` and `r`.

The inner function **remembers** the `db` from the outer one, so it can use it on every request later. A function that remembers variables like this is called a **closure**.

Think of a factory: at startup, we order a waiter (`ListListings(db)`) and hand them the keys to the storeroom (`db`). The factory's job is done. The waiter then serves every customer using those keys.

## Refactor: handlers as struct methods

Instead of one closure per handler, we put `db` in a struct **once** and make each handler a method: `listingHandler := handlers.NewListingHandler(db)`, then `mux.HandleFunc("GET /listings", listingHandler.GetListings)`.

- **No repeating `db`:** every method reads it as `lh.db`, instead of passing `db` to each handler in `main.go`.
- **Easy to add dependencies:** a logger or cache is one new struct field, not a change to every handler.
- **Organized and testable:** all listing handlers live on `ListingHandler`, are plain functions again, and can be tested with `NewListingHandler(testDB)`.

## Why don't handlers have a return type?

Because a handler **doesn't return the data**. It **writes** it to `w`, and that's how it reaches the client.

A handler's shape is fixed: `func(w http.ResponseWriter, r *http.Request)`, with no return type. The mux calls it and ignores any result, so there's nothing to return to. The only way out to the client is `w`:

```go
// at the end of the handler
w.Header().Set("Content-Type", "application/json")
json.NewEncoder(w).Encode(listings) // writes the slice as JSON into w
```

```
handler → writes into w → client
```

### Then what does `return` do inside a handler?

It doesn't return anything. It just means **"stop here"**:

```go
if err != nil {
	http.Error(w, "internal server error", 500) // write the error to w
	return                                      // stop, so nothing else gets written
}
```

Without that `return`, the code would carry on and try to send the listings after the error.

### The outer function is different

`ListListings(db) http.HandlerFunc` does have a return type, because it returns the handler to `main.go`.

| Function | Returns | How the result goes out |
|---|---|---|
| `ListListings(db)` | `http.HandlerFunc` | a real `return` to `main.go` |
| inner handler | nothing | written into `w` |

## Where does the business logic go?

In a small app, it can be written directly inside the handler. In bigger apps, the handler stays thin and calls another function for the real work:

1. Read what's needed from `r`.
2. Call the business logic, such as `service.GetProducts()`.
3. Write the result to `w`.

## Summary

Think of a restaurant:

- **Mux:** the host who sends you to the right table.
- **Handler:** the waiter who takes your order and brings the food.
- **Business logic:** the kitchen that cooks it.

See also: [Server Request and Response](server-request-response.md), which explains `w` and `r`.
