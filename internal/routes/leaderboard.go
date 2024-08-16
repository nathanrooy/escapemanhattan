package routes

import (
	"bytes"
	"escapemanhattan/internal/geo"
	"escapemanhattan/internal/leaderboard"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"sync"
)

type CachedPage struct {
	HTML       bytes.Buffer
	LastUpdate int64
}

type LeaderboardHTMLCache struct {
	sync.Mutex
	Bike struct {
		Page []CachedPage
	}
	Run struct {
		Page []CachedPage
	}
}

var LBCache LeaderboardHTMLCache
var t, _ = template.ParseFiles("web/templates/leaderboard.html")
var resultsPerPage int64 = 20

func InitializeLeaderboardCache() {
	LBCache.Bike.Page = make([]CachedPage, 10)
	for i := range LBCache.Bike.Page {
		LBCache.Bike.Page[i].LastUpdate = 0
	}
}

func activityURL(activityId string, platform string) string {
	switch platform {
	case "strava":
		return `https://www.strava.com/activities/` + activityId
	default:
		return ""
	}
}

func constructResultsTableHTML(pageNum int64, results []geo.Escape) string {
	table := ``
	for i := 0; i < len(results); i++ {
		if results[i].DistanceMeters > 0 {
			table += `
			<tr data-path-id="` + results[i].EMID + `-` + results[i].PlatformActivityId + `">
				<td>` + fmt.Sprintf("%v", (pageNum*resultsPerPage)+int64(i)+1) + `</td>
				<td><a href="/athlete/` + results[i].EMID + `">` + results[i].FirstName + ` ` + results[i].LastName + `</a></td>
				<td><a href="` + activityURL(results[i].PlatformActivityId, results[i].Platform) + `">` + results[i].PlatformActivityId + `</a></td>
				<td>` + results[i].ActivityName + `</td>
				<td>` + results[i].Date + `</td>
				<td>` + fmt.Sprintf("%.2f", results[i].ActivityDistanceMeters/geo.MetersInMile) + `</td>
				<td class="escape-dist-column">` + fmt.Sprintf("%.2f", results[i].DistanceMeters/geo.MetersInMile) + `</td>
				<td>` + fmt.Sprintf("%.2f", 100*results[i].DistanceMeters/results[i].ActivityDistanceMeters) + `</td>
			</tr>`
		} else {
			table += `
			<tr>
			<td>` + fmt.Sprintf("%v", (pageNum*resultsPerPage)+int64(i)+1) + `</td>
			<td></td>
			<td></td>
			<td></td>
			<td></td>
			<td></td>
			<td class="escape-dist-column"></td>
			<td></td>
		</tr>`
		}
	}
	return table
}

func polygonToString(polygon geo.Polygon) string {
	var pString string = "["
	for i := range polygon.Perimeter {
		pString += fmt.Sprintf("[%v, %v],", polygon.Perimeter[i].Lng, polygon.Perimeter[i].Lat)
	}
	pString = pString[:len(pString)-1] + "]"
	log.Printf("%v", pString)
	return pString
}

func Leaderboard(w http.ResponseWriter, r *http.Request) {

	// Parse out url parameters.
	urlParams := r.URL.Query()
	activityType := urlParams.Get("type")
	if activityType != "bike" && activityType != "run" {
		activityType = "bike"
	}

	// if no page number is present, we're probably on page 1
	pageNum, err := strconv.ParseInt(urlParams.Get("page"), 10, 8)
	if err != nil {
		pageNum = 1
	}

	// check that the current page is even valid
	if leaderboard.LB.Bike.Results[pageNum*resultsPerPage].DistanceMeters == 0 {
		pageNum = 1
	}

	// set the page cache
	pageNumCache := pageNum - 1

	// debug
	log.Printf("leaderboard/%s/page-%d\n", activityType, pageNum)

	// determine if the leaderboard cache is still valid by checking against the current leaderboard results
	LBCache.Lock()
	defer LBCache.Unlock()
	switch activityType {
	case "bike":
		log.Printf(">>>%v", LBCache.Bike.Page[pageNumCache].LastUpdate)
		if LBCache.Bike.Page[pageNumCache].LastUpdate < leaderboard.LB.Bike.LastUpdate {
			log.Println("Updating the leaderboard html cache!")

			// prepare data for template
			data := map[string]interface{}{
				"activityType":   activityType,
				"pageNum":        pageNum,
				"geofence":       template.JS(polygonToString(geo.GeoFence)),
				"resultsGeoJSON": template.JS(geo.EscapesToGeoJSON(leaderboard.LB.Bike.Results[pageNumCache*resultsPerPage : (pageNumCache+1)*resultsPerPage])),
				"resultsTable":   template.HTML(constructResultsTableHTML(pageNumCache, leaderboard.LB.Bike.Results[pageNumCache*resultsPerPage:(pageNumCache+1)*resultsPerPage])),
			}

			// pagination
			if 1 <= pageNum && pageNum < 10 && leaderboard.LB.Bike.Results[(pageNumCache+1)*resultsPerPage].DistanceMeters > 0 {

				// check to make sure we have at least one result for the next page
				data["nextPage"] = pageNum + 1
			}
			if 1 < pageNum && pageNum <= 10 {
				data["lastPage"] = pageNum - 1
			}

			err = t.Execute(&LBCache.Bike.Page[pageNumCache].HTML, data)
			if err != nil {
				log.Printf("> error rendering template")
			}
			LBCache.Bike.Page[pageNumCache].LastUpdate = leaderboard.LB.Bike.LastUpdate
		} else {
			log.Println("cache is still valid")
		}
	}

	switch activityType {
	case "bike":
		w.Write(LBCache.Bike.Page[pageNumCache].HTML.Bytes())
	}
}
