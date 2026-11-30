SELECT s.player_id, s.display_name, s.rank, s.total_points, s.completed_count, p.leaderboard_removed
FROM player_leaderboard s JOIN players p ON p.id = s.player_id
WHERE ($1::bigint IS NULL AND NOT p.leaderboard_removed) OR s.player_id = $1
ORDER BY s.rank NULLS LAST, s.player_id
