[![progress-banner](https://backend.codecrafters.io/progress/http-server/83e56dc1-f0b6-4632-948f-4d8b25a93be4)](https://app.codecrafters.io/users/vedant-kokate?r=2qF)

# HTTP Server in Go

Hi, I'm [Vedant](https://github.com/vedant-kokate), a backend developer. This is my HTTP/1.1 server, written on top of raw TCP sockets in 177 lines of Go. It uses only the standard library, and it deliberately skips `net/http`: reading requests, choosing a route and writing the response bytes all happen in this repo.

I built it for the CodeCrafters [Build Your Own HTTP Server](https://app.codecrafters.io/courses/http-server/overview) challenge.

```console
$ curl -i http://localhost:4221/echo/hello
HTTP/1.1 200 OK
Content-Type: text/plain
Content-Length: 5

hello

$ curl -i -H 'Connection: close' --data 'hi from curl' http://localhost:4221/files/note.txt
HTTP/1.1 201 Created
Connection: close

$ curl http://localhost:4221/files/note.txt
hi from curl
```

## Routes

| Request | Response |
| --- | --- |
| `GET /` | `200` with no body |
| `GET /echo/{text}` | `200` with `{text}` as the body, gzipped if the client accepts it |
| `GET /user-agent` | `200` with the client's `User-Agent` as the body |
| `GET /files/{name}` | `200` with the file's contents, or `404` if it can't be read |
| `POST /files/{name}` | Saves the request body as a file and returns `201` |
| Anything else | `404` |

It also handles many clients at once, and keeps connections open between requests until the client sends `Connection: close`.

## Running it

You'll need Go 1.27 or newer. The server listens on port 4221.

```sh
./your_program.sh --directory /path/to/files
```

`--directory` is the folder that `/files/` reads from and writes to. It defaults to the current directory.

**Keep it on a network you trust.** It listens on every network interface, and anyone who can reach it can read and overwrite files in that folder.

There are no local tests. I checked it against the CodeCrafters tester with `codecrafters submit`.

## How it works

Everything is in [`app/main.go`](app/main.go).

**Connections.** The main loop accepts a TCP connection and hands it to its own goroutine, so an idle or slow client doesn't hold up the others. Each goroutine answers requests one after another on the same connection until the client closes it or asks to.

**Reading a request.** The request line is read up to the newline, then `net/textproto` parses the headers. The body is trickier. TCP is a stream with no marker for where a body ends, so for uploads the server reads exactly `Content-Length` bytes. All of this goes through a single `bufio.Reader` per connection. A new reader for each request could lose bytes the old one had already buffered.

**Compression.** `Accept-Encoding` is a comma-separated list, so the server looks for `gzip` among the entries and ignores encodings it doesn't know. The body is compressed in memory first, because `Content-Length` has to be the compressed size and it's sent before the body.

**File paths.** Names are checked with `filepath.IsLocal` before they're joined to the directory. Without that, a request for `/files/../secret.txt` would escape the folder.

## Known limitations

- **Replies without a body can leave clients waiting.** `/`, `404`s and uploads don't send `Content-Length: 0`, so on an open connection `curl` can't tell that the reply is over. Adding `-H 'Connection: close'` avoids it.
- **A huge `Content-Length` crashes the server.** Upload sizes aren't capped, and memory is reserved before the body arrives.
- **Methods are mostly ignored.** Only `POST` to `/files/` is special. A `DELETE` there returns the file, just like a `GET`.
- **Request bodies are only read for uploads.** A body sent to any other route is mistaken for the start of the next request.
- **Not supported:** HTTPS, chunked transfer encoding, timeouts, and quality values such as `gzip;q=0.5`.

## More from me

I've built a [shell in Go](https://github.com/vedant-kokate/codecrafters-shell-go) and a [web application firewall in Python](https://github.com/vedant-kokate/codecrafters-firewall-python) the same way.

This repo is also on [GitLab](https://gitlab.com/vedant-kokate/codecrafters-http-server-go) and [Codeberg](https://codeberg.org/vedant-kokate/codecrafters-http-server-go).
