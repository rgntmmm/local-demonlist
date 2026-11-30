ALTER TABLE levels
    ADD COLUMN status text NOT NULL DEFAULT 'classic',
    ADD COLUMN before_classic_id integer REFERENCES levels(id),
    ADD COLUMN future_order bigint,
    ALTER COLUMN game_id DROP NOT NULL,
    DROP CONSTRAINT levels_archive_position_check,
    ADD CONSTRAINT levels_list_state_check CHECK (
        (status = 'classic' AND game_id IS NOT NULL AND before_classic_id IS NULL AND future_order IS NULL
         AND ((archived_at IS NULL AND position IS NOT NULL AND position > 0)
           OR (archived_at IS NOT NULL AND position IS NULL)))
        OR (status = 'upcoming' AND position IS NULL AND archived_at IS NULL AND future_order IS NOT NULL
            AND game_id IS NULL AND verifier IS NULL AND verifier_player_id IS NULL AND video_url IS NULL)
    );

CREATE VIEW future_placements AS
SELECT l.id, row_number() OVER (
    ORDER BY COALESCE(l.position, anchor.position) NULLS LAST,
             l.future_order NULLS LAST, l.id
) AS projected_position,
COALESCE(l.position, anchor.position, (SELECT count(position) + 1 FROM levels)) AS classic_slot
FROM levels l LEFT JOIN levels anchor ON anchor.id = l.before_classic_id
WHERE l.archived_at IS NULL;
