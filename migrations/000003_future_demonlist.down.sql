-- Upcoming rows cannot be represented in the previous schema.
DO $$ BEGIN
    IF EXISTS (SELECT FROM levels WHERE status = 'upcoming') THEN
        RAISE EXCEPTION 'Resolve upcoming levels before downgrading';
    END IF;
END $$;
DROP VIEW future_placements;
ALTER TABLE levels DROP CONSTRAINT levels_list_state_check,
    ALTER COLUMN game_id SET NOT NULL,
    DROP COLUMN before_classic_id, DROP COLUMN future_order, DROP COLUMN status,
    ADD CONSTRAINT levels_archive_position_check CHECK (
        (archived_at IS NULL AND position IS NOT NULL AND position > 0)
        OR (archived_at IS NOT NULL AND position IS NULL)
    );
