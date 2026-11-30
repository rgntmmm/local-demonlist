CREATE OR REPLACE VIEW player_leaderboard AS
 WITH scores AS (
         SELECT p.id AS player_id,
            p.display_name,
            p.role,
            count(c.id) AS completed_count,
            COALESCE(sum(pp.points), (0)::bigint) AS total_points
           FROM (((players p
             LEFT JOIN player_completions c ON (((c.player_id = p.id) AND ((c.status)::text = 'approved'::text))))
             LEFT JOIN levels l ON ((l.id = c.level_id)))
             LEFT JOIN position_points pp ON ((pp."position" = l."position")))
          WHERE p.is_active
          GROUP BY p.id
        ), ranked AS (
         SELECT scores.player_id,
            rank() OVER (ORDER BY scores.total_points DESC) AS rank
           FROM scores
          WHERE (scores.completed_count > 0)
        )
 SELECT s.player_id,
    s.display_name,
    s.role,
    s.completed_count,
    s.total_points,
    r.rank
   FROM (scores s
     LEFT JOIN ranked r USING (player_id));
ALTER TABLE players DROP COLUMN leaderboard_removed;
