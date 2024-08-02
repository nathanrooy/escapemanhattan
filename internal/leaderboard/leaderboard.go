package leaderboard

import (
	"context"
	"escapemanhattan/internal/database"
	"escapemanhattan/internal/geo"
	"log"
	"sync"
	"time"
)

type Leaderboard struct {
	sync.Mutex
	Bike struct {
		LastUpdate int64
		Results    []geo.Escape
	}
	Run struct {
		LastUpdate int64
		Results    []geo.Escape
	}
}

// Initialize empty leaderboard object
var LB Leaderboard

func Update() {
	LB.Lock()
	defer LB.Unlock()

	log.Println("> updating leaderboard...")
	LB.Bike.Results = getTopEscapes(100, "bike")
	LB.Bike.LastUpdate = time.Now().Unix()
	log.Println("> finished updating leaderboard!")
}

func getTopEscapes(n int64, sport string) []geo.Escape {
	sql := `
		with all_escapes as (
			select
				*,
				row_number() over(partition by emid order by distance_meters desc) as escape_rank
			from escapes.details
			where activity_type = $1
		),

		personal_bests as (
			select *
			from all_escapes
			where escape_rank = 1
		),

		global_bests as (
			select
				personal_bests.emid,
				personal_bests.activity_id,
				to_char(personal_bests.activity_date, 'YYYY-MM-DD') as activity_date,
				personal_bests.activity_platform,
				personal_bests.start_idx,
				personal_bests.end_idx,
				personal_bests.geofence_contact_idx,
				personal_bests.distance_meters,
				personal_bests.duration_seconds,
				strava.first_name,
				strava.last_name
			from personal_bests
			inner join subscribers.strava using(emid)
			order by personal_bests.distance_meters desc
			limit $2
		),

        final as (
			select
				global_bests.*,
				paths.polyline
			from global_bests
			inner join escapes.paths using(emid, activity_id)
			order by global_bests.distance_meters desc
		)

		select * from final`

	rows, err := database.Pool.Query(context.Background(), sql, sport, n)
	if err != nil {
		log.Printf("error: %s\n", err)
	}
	defer rows.Close()

	var results = make([]geo.Escape, n)
	i := 0
	for rows.Next() {
		log.Printf("> leaderboard - row: %d", i)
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
			&results[i].FirstName,
			&results[i].LastName,
			&results[i].Polyline,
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
