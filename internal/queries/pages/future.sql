SELECT l.id, l.name, l.author, l.difficulty, COALESCE(l.level_icon, ''),
       l.status = 'upcoming', f.projected_position, COALESCE(l.position, 0)
FROM future_placements f JOIN levels l ON l.id = f.id
ORDER BY f.projected_position
