with global_bests as (
    select
        *,
        row_number() over(order by distance_meters desc) as escape_rank
    from escapes.details
    where activity_type = $1
),


enriched as (
    select
        global_bests.emid,
        global_bests.activity_id,
        to_char(global_bests.activity_date, 'YYYY-MM-DD') as activity_date,
        global_bests.activity_platform,
        global_bests.activity_name,
        global_bests.activity_distance_meters,
        global_bests.start_idx,
        global_bests.end_idx,
        global_bests.geofence_contact_idx,
        global_bests.distance_meters,
        global_bests.duration_seconds,
        strava.first_name,
        strava.last_name
    from global_bests
    inner join subscribers.strava using(emid)
    order by global_bests.distance_meters desc
    limit $2
),

final as (
    select
        enriched.*,
        paths.polyline
    from enriched
    inner join escapes.paths using(emid, activity_id)
    order by enriched.distance_meters desc
)

select * from final