with final as (
    select
        activity_type,
        count(*) as activity_count,
        max(distance_meters) as longest_escape_meters
    from escapes.details
    where emid = $1
    group by activity_type
)

select *
from final