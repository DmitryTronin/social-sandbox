# Social Sandbox

Go 1.22+ tweet viewer. The application uses only the Go standard library.

- `main.go` serves the page and embedded avatars over HTTP.
- `tweets.go` defines the sample feed and reaction labels.
- `index.html` contains the Go HTML template, styles, and page-local button handling.
- `public/avatars/` holds the SVG images.

Run with `go run .`, test with `go test ./...`, and build with `go build .`.
