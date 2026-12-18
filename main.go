package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
	"os"

	"escapemanhattan/internal/web"
)

//go:embed public
var publicFS embed.FS

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	sub, err := fs.Sub(publicFS, "public")
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/submit", web.Submit)
	mux.Handle("/", http.FileServer(http.FS(sub)))

	log.Printf("listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
