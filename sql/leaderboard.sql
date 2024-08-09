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
        personal_bests.activity_name,
        personal_bests.activity_distance_meters,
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

select * from final