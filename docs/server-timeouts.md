# Server Timeouts in Go

![Client and server timeline showing ReadTimeout, WriteTimeout and IdleTimeout](images/server-timeouts.png)

A timeout is a limit on how long the server will wait. Without timeouts, slow or stuck clients can hold connections open for a long time and use up the server's limited resources.

## The three timeouts

- **ReadTimeout (10s):** how long the client has to send the full request (headers + body).
- **WriteTimeout (30s):** how long the server has to finish the response. In Go, this clock starts once the request headers are read, so it **includes the time your handler takes**, not just the sending.
- **IdleTimeout (60s):** how long to keep a quiet connection open, waiting for the next request, before closing it.

## Read and write timeouts are fixed deadlines

You get a fixed total time, whether you are busy or not. Sending data **does not reset the clock**.

Think of a 3-hour exam: write or don't write, after 3 hours your sheet is taken.

**ReadTimeout: 10s**

| Client does | Result |
|---|---|
| Sends the full request in 5 seconds | OK |
| Uploads non-stop, but needs 30 seconds | Cut off at 10 seconds |
| Sends a little, then goes quiet | Cut off at 10 seconds |

**WriteTimeout: 30s**

| Server does | Result |
|---|---|
| Finishes the response in 5 seconds | OK |
| Handler works for 35 seconds, then responds | Too late, the response doesn't reach the client |
| Is still sending a big response at 30 seconds | Cut off, the client gets an incomplete response |

**IdleTimeout is different:** it only counts the quiet time **between** requests, like the break between two exams. A new request ends the break, and a fresh 60 seconds starts after its response.

> **Important:** for ReadTimeout and WriteTimeout, `0` (or not setting it) or a negative value means **no timeout**. IdleTimeout is different: a negative value means no timeout, but `0` means it uses the ReadTimeout value.

## What is keep-alive?

After a response, the connection stays open so the same client can reuse it for its next request. This is faster than connecting again each time. IdleTimeout decides how long that quiet connection is kept.

## In code

```go
srv := &http.Server{
	Addr:         ":8080",
	Handler:      mux,
	ReadTimeout:  10 * time.Second,
	WriteTimeout: 30 * time.Second,
	IdleTimeout:  60 * time.Second,
}

srv.ListenAndServe()
```

The short form `http.ListenAndServe(":8080", mux)` sets no timeouts, so create your own `http.Server` like this for real services.

**Note:** WriteTimeout does not stop your handler. The handler keeps running, but its response can no longer reach the client.

See also: [Server Request and Response](server-request-response.md) and [Mux and Handlers](mux-and-handlers.md).
