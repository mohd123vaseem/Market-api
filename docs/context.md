# Context in Go

![Context gives three things: a cancelation signal, deadlines, and request-bound values](images/context.png)

A `context.Context` is passed along with a piece of work, such as one request, to tell every function working on it three things:

- **Cancelation signal:** "stop, nobody needs this anymore", for example when the client disconnects.
- **Deadlines:** "stop if this isn't finished by a certain time", for example a 5-second limit on a database query.
- **Request-bound values:** small pieces of data that belong to this one request, such as a request ID or the logged-in user.

In a handler, the request's context is `r.Context()`.

See also: [Database Queries](database-queries.md), which mentions `QueryContext` and `ExecContext`.
