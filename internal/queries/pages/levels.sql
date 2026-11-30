SELECT COALESCE(l.game_id, 0), l.id, l.name, l.author, l.difficulty, COALESCE(l.position, 0),
       COALESCE(l.video_url, ''), COALESCE(l.verifier, ''),
       COALESCE(l.level_icon, ''), COALESCE(pp.points, 0), l.status = 'upcoming', COALESCE(f.projected_position, 0), COALESCE(f.classic_slot, 0)
FROM levels l
LEFT JOIN future_placements f ON f.id = l.id AND $1::integer IS NOT NULL
LEFT JOIN position_points pp ON pp.position = l.position
WHERE (($1::integer IS NULL AND l.position IS NOT NULL) OR l.id = $1)
  AND ($2 = '' OR strpos(lower(l.name), lower($2)) > 0
               OR strpos(lower(l.author), lower($2)) > 0)
ORDER BY l.position
