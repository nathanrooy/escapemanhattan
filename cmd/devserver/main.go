package main

import (
	"log"
	"net/http"

	"escapemanhattan/internal/web"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/submit", web.Submit)
	mux.Handle("/", http.FileServer(http.Dir("public/")))

	addr := "127.0.0.1:8080"
	log.Printf("devserver listening on http://%s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
