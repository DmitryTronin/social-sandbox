package main

import (
	"embed"
	"flag"
	"html/template"
	"log"
	"net/http"
	"time"
)

//go:embed index.html public/avatars/*.svg
var files embed.FS

func handler() http.Handler {
	page := template.Must(template.ParseFS(files, "index.html"))
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := page.Execute(w, sampleTweets); err != nil {
			log.Printf("render feed: %v", err)
		}
	})
	mux.HandleFunc("GET /avatars/{file}", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, files, "public/avatars/"+r.PathValue("file"))
	})
	return mux
}

func main() {
	addr := flag.String("addr", ":8080", "HTTP listen address")
	flag.Parse()
	server := &http.Server{
		Addr:              *addr,
		Handler:           handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("Serving Social Sandbox on %s", *addr)
	log.Fatal(server.ListenAndServe())
}
