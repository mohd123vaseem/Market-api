# Server Request and Response in Go

## Why is `r` a pointer but `w` is not?

```go
func(w http.ResponseWriter, r *http.Request) {

}
```

Because they are two different kinds of types: `http.Request` is a **struct**, and `http.ResponseWriter` is an **interface**.

- **`r *http.Request` (struct):** a big box of data: URL, headers, and so on. Without the `*`, Go would copy the box each time you pass it. The pointer just says "the box is over there", so everyone shares the same one.
- **`w http.ResponseWriter` (interface):** an interface is a small wrapper that holds the real value inside it. In Go's server, that real value is already a pointer (`*http.response`). So `w` looks normal, but it has a pointer inside, and adding `*` would be pointless.

**Easy rule:** structs are often passed with `*`, interfaces almost never are.

## Where does all this happen?

Everything below (the boxes and the buffers) lives in the **server's RAM**, not on the client's computer. The client only sends and receives text over the network.

The server is the machine running our Go program. It can be a cloud machine that a company rents, a physical server it buys, or your own PC while learning. It has limited RAM, CPU and storage, so moving data in small pieces matters: many requests can be handled without filling up the RAM.

## Request and response flow

### Request

```
Client → [read buffer] → Go reads the URL + headers → fills REQUEST BOX → r → your function
                                                       └ r.Body: tap back to the
                                                         read buffer, for the body
```

1. The client's data lands in the read buffer.
2. Before your function runs, Go reads the **URL and headers** from the buffer and stores them in the request box.
3. Go calls your function with `r`, which points to that box.
4. `r.URL` comes straight from the box. The **body** isn't in the box, so `r.Body.Read` goes through the tap and gets it from the buffer.

### Response

```
your function → w → RESPONSE BOX (status + headers)
                     └ w.Write: body → [write buffer] → Client
```

1. `w.Header().Set(...)` and `w.WriteHeader(200)` store the headers and status in the response box.
2. `w.Write(...)` puts the body in the write buffer.
3. When it's time to send, Go takes the status and headers from the box, puts them in front of the body, and sends it all to the client.

## Summary

The **box holds the small details**, and the **body flows through the buffer**.

Think of a parcel: the box is the label (address, sender, type), and the body is the contents. Go reads the label for you first, then you take out the contents when you want them.
