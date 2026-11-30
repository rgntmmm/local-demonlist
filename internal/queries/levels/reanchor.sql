-- Preserve projected order when an official level leaves the list.
WITH successor AS (SELECT min(id) AS id FROM levels WHERE position = $2::integer + 1)
UPDATE levels l
SET before_classic_id = s.id, future_order = f.projected_position
FROM future_placements f, successor s
WHERE l.id = f.id AND l.status = 'upcoming'
  AND (l.before_classic_id = $1 OR l.before_classic_id IS NOT DISTINCT FROM s.id)
