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
