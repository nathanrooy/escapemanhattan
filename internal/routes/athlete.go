package routes

import (
	"context"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"strings"

	"escapemanhattan/internal/database"
	"escapemanhattan/internal/geo"
)

var athleteResultsSQL, athleteSummarySQL string

type AthleteSummaryRow struct {
	ActivityType          string
	ActivityCount         int
	ActivityLongestMeters float64
}

func init() {
	queryBytes1, _ := os.ReadFile("sql/athlete_results.sql")
	athleteResultsSQL = string(queryBytes1)

	queryBytes2, _ := os.ReadFile("sql/athlete_summary.sql")
	athleteSummarySQL = string(queryBytes2)
}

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

func getAthleteSummary(emid string) map[string]AthleteSummaryRow {

	rows, err := database.Pool.Query(context.Background(), athleteSummarySQL, emid)
	if err != nil {
		log.Printf("error: %s\n", err)
	}
	defer rows.Close()

	var results = map[string]AthleteSummaryRow{}

	for rows.Next() {
		var newRow AthleteSummaryRow
		rows.Scan(
			&newRow.ActivityType,
			&newRow.ActivityCount,
			&newRow.ActivityLongestMeters,
		)
		results[newRow.ActivityType] = newRow
	}

	return results
}

func getAthleteResults(emid string, sport string) []geo.Escape {

	rows, err := database.Pool.Query(context.Background(), athleteResultsSQL, sport, emid)
	if err != nil {
		log.Printf("error: %s\n", err)
	}
	defer rows.Close()

	var results = make([]geo.Escape, 20)
	i := 0
	for rows.Next() {
		log.Printf("> athete - row: %d", i)
		rows.Scan(
			&results[i].EMID,
			&results[i].PlatformActivityId,
			&results[i].Date,
			&results[i].Platform,
			&results[i].StartIdx,
			&results[i].EndIdx,
			&results[i].GeoFenceContactIdx,
			&results[i].DistanceMeters,
			&results[i].DurationSeconds,
			&results[i].Polyline,
			&results[i].FirstName,
			&results[i].LastName,
		)

		// sanity check
		if i > 0 {
			if results[i].DistanceMeters <= results[i+1].DistanceMeters {
				panic("bad ordering from database!")
			}
		}

		// munge polyline string back to an array of points
		coords := geo.DecodePolyline(results[i].Polyline)
		results[i].Path.Points = make([]geo.Point, len(coords))
		for j := range coords {
			results[i].Path.Points[j] = geo.Point{
				Lat: coords[j][0],
				Lng: coords[j][1],
			}
		}

		i++
	}
	return results
}

func Athlete(w http.ResponseWriter, r *http.Request) {
	emid, err := parseEMID(r.URL.Path)
	if err != nil {
		log.Println(err)
		// return error page -> "athlete not found"

	} else {
		log.Println("athete/" + emid)

	}

	t, _ := template.ParseFiles("web/templates/athlete.html")

	// collect user details in parallel
	resultsChan := make(chan []geo.Escape)
	summaryChan := make(chan map[string]AthleteSummaryRow)
	go func() {
		resultsChan <- getAthleteResults(emid, "bike")
	}()
	go func() {
		summaryChan <- getAthleteSummary(emid)
	}()

	// wait for results
	results := <-resultsChan
	summary := <-summaryChan

	log.Printf("%v", summary)

	// prepare data for template
	data := map[string]interface{}{
		// "athleteName":
		"emid":        emid,
		"firstName":   results[0].FirstName,
		"lastName":    results[0].LastName,
		"bikeLongest": fmt.Sprintf("%.2f", summary["bike"].ActivityLongestMeters/geo.MetersInMile),
		"bikeCount":   summary["bike"].ActivityCount,
		// "resultsGeoJSON": template.JS(geo.EscapesToGeoJSON(leaderboard.LB.Bike.Results[pageNumCache*resultsPerPage : (pageNumCache+1)*resultsPerPage])),
		// "resultsTable":   template.HTML(constructResultsTableHTML(pageNumCache, leaderboard.LB.Bike.Results[pageNumCache*resultsPerPage:(pageNumCache+1)*resultsPerPage])),
	}

	t.Execute(w, data)
}
