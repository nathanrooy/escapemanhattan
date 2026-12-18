package handler

import (
	"net/http"

	"escapemanhattan/internal/web"
)

func Handler(w http.ResponseWriter, r *http.Request) {
	web.Submit(w, r)
}
