package routes

import (
	"fmt"
	"log"
	"net/http"
	"strings"
)

func parseEMID(path string) (string, error) {
	athletePath := strings.Split(strings.Trim(path, "/"), "/")
	if len(athletePath) == 2 {
		if len(athletePath[1]) == 6 {
			return athletePath[1], nil
		} else {
			return "", fmt.Errorf("incorrectly specified athlete emid: %s", athletePath[1])
		}
	} else {
		return "", fmt.Errorf("incorrectly formed path: %s", path)
	}
}

func getAthleteResults(emid string) {
	// sql := ``

}

func Athlete(w http.ResponseWriter, r *http.Request) {
	emid, err := parseEMID(r.URL.Path)
	if err != nil {
		log.Println(err)
		// return error page -> "athlete not found"
	} else {
		log.Println("athete/" + emid)

	}
}
