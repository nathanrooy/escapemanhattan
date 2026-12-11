package web

import (
	"encoding/json"
	"net/http"

	"escapemanhattan/internal/submissions"
)

// ignore gpx files over 20MB...
const maxUploadBytes = 20 << 20

type submitResponse struct {
	Name   string `json:"name,omitempty"`
	Type   string `json:"type,omitempty"`
	Date   string `json:"date,omitempty"`
	Points int    `json:"points,omitempty"`
	Error  string `json:"error,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, payload submitResponse) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

// reads in an uploaded .gpx file and parses out the track
func Submit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeJSON(w, http.StatusMethodNotAllowed, submitResponse{Error: "method not allowed; use POST"})
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxUploadBytes)
	if err := r.ParseMultipartForm(maxUploadBytes); err != nil {
		writeJSON(w, http.StatusBadRequest, submitResponse{Error: "invalid multipart upload or file too large"})
		return
	}

	file, _, err := r.FormFile("gpx")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, submitResponse{Error: "missing GPX file ('gpx')"})
		return
	}
	defer file.Close()

	track, err := submissions.ParseGPX(file)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, submitResponse{Error: err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, submitResponse{
		Name:   track.Name,
		Type:   track.Type,
		Date:   track.Date,
		Points: len(track.Path.Points),
	})
}
