with personal_bests as (
    select *
    from escapes.details
    where activity_type = $1
    and emid = $2
    limit 20
),

final as (
    select *
    from personal_bests
    inner join escapes.paths using(emid, activity_id)
    inner join subscribers.strava using(emid)
)

select
    emid,
    activity_id,
    to_char(activity_date, 'YYYY-MM-DD') as activity_date,
    activity_platform,
    start_idx,
    end_idx,
    geofence_contact_idx,
    distance_meters,
    duration_seconds,
    polyline,
    first_name,
    last_name
from final