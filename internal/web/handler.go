package web

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"escapemanhattan/internal/github"
	"escapemanhattan/internal/submissions"
)

// ignore gpx files over 20MB...
const maxUploadBytes = 20 << 20
const metersPerMile = 1609.344

type submitResponse struct {
	Path     string `json:"path,omitempty"`
	Points   int    `json:"points,omitempty"`
	PRNumber int    `json:"pr_number,omitempty"`
	PRURL    string `json:"pr_url,omitempty"`
	Error    string `json:"error,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, payload submitResponse) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func formatDuration(seconds int64) string {
	h := seconds / 3600
	m := (seconds % 3600) / 60
	s := seconds % 60
	if h > 0 {
		return fmt.Sprintf("%dh %02dm %02ds", h, m, s)
	}
	return fmt.Sprintf("%dm %02ds", m, s)
}

// parse the uploaded .gpx file, construct a submission JSON,
// and open a pull request against the submissions repo.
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

	sub, err := submissions.Build(track, submissions.Metadata{
		AthleteName:     r.FormValue("athlete_name"),
		Category:        r.FormValue("category"),
		Title:           r.FormValue("title"),
		VerificationURL: r.FormValue("verification_url"),
	})
	if err != nil {
		writeJSON(w, http.StatusBadRequest, submitResponse{Error: err.Error()})
		return
	}

	subJSON, err := json.MarshalIndent(sub, "", "  ")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, submitResponse{Error: "failed to encode submission"})
		return
	}

	token := strings.TrimSpace(os.Getenv("GITHUB_TOKEN"))
	repo := strings.TrimSpace(os.Getenv("GITHUB_REPO"))
	if token == "" || repo == "" {
		writeJSON(w, http.StatusServiceUnavailable, submitResponse{Error: "GITHUB_TOKEN and GITHUB_REPO must be set"})
		return
	}

	gh := &github.Client{
		Token: token,
		Repo:  repo,
	}

	sum := sha256.Sum256([]byte(fmt.Sprintf("%s|%d|%s", sub.Category, time.Now().Unix(), sub.Polyline)))
	hash := hex.EncodeToString(sum[:])[:8]
	filePath := fmt.Sprintf("submissions/%s/%s.json", sub.Category, hash)

	escapeMiles := sub.EscapeMeters / metersPerMile
	pathMiles := sub.EscapePathMeters / metersPerMile
	var efficiencyPct, avgSpeedMph float64
	if sub.EscapePathMeters > 0 {
		efficiencyPct = (sub.EscapeMeters / sub.EscapePathMeters) * 100
	}
	if sub.DurationSeconds > 0 {
		avgSpeedMph = pathMiles / (float64(sub.DurationSeconds) / 3600)
	}

	prTitle := fmt.Sprintf("[%s] %s — %s (%.2f mi)", sub.Category, sub.AthleteName, sub.Title, escapeMiles)
	prBody := fmt.Sprintf(
		"- **Athlete:** %s\n"+
			"- **Category:** `%s`\n"+
			"- **Activity:** %s (%s)\n"+
			"- **Verification Link:** %s\n"+
			"- **Escape Distance:** %.2f mi (%.0f m)\n"+
			"- **Escape Path:** %.2f mi (%.1f%% efficiency)\n"+
			"- **Escape Duration:** %s (%.1f mph avg)\n"+
			"- **Trackpoints:** %d\n",
		sub.AthleteName,
		sub.Category,
		sub.Title, sub.Date,
		sub.VerificationURL,
		escapeMiles, sub.EscapeMeters,
		pathMiles, efficiencyPct,
		formatDuration(sub.DurationSeconds), avgSpeedMph,
		len(track.Points),
	)

	prRes, err := gh.CreateSubmissionPR(r.Context(), github.PRRequest{
		BranchName:    "submission/" + hash,
		FilePath:      filePath,
		FileContent:   subJSON,
		CommitMessage: fmt.Sprintf("submission(%s): %s - %s", sub.Category, sub.AthleteName, sub.Title),
		Title:         prTitle,
		Body:          prBody,
	})
	if err != nil {
		log.Printf("failed to open submission PR: %v", err)
		writeJSON(w, http.StatusBadGateway, submitResponse{Error: err.Error()})
		return
	}

	writeJSON(w, http.StatusCreated, submitResponse{
		Path:     filePath,
		Points:   len(track.Points),
		PRNumber: prRes.Number,
		PRURL:    prRes.URL,
	})
}
