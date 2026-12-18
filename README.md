# Social Sandbox

A five-tweet viewer built with Go 1.22 or later. It uses only the standard library.

Run `go run .` and open [localhost:8080](http://localhost:8080). To choose another
address, use `go run . -addr 127.0.0.1:9000`.

```sh
go test ./...
go build -o social-sandbox .
./social-sandbox
```

The binary includes the HTML template and SVG avatars. Rebuild or restart
`go run .` after changing them.

Go renders each tweet and both states of its Like and Retweet buttons. A small
inline script switches the label and pressed state on click. Each tab has its
own reactions, and reloading resets them. Reply displays the count only.
