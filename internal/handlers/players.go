package handlers

import (
	"context"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type verifiedLevel struct {
	ID   int
	Name string
}

type levelReader interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}

func verifiedClassicLevels(ctx context.Context, db levelReader, playerID int64) ([]verifiedLevel, error) {
	rows, err := db.Query(ctx, `SELECT id, name FROM levels
		WHERE verifier_player_id=$1 AND position IS NOT NULL ORDER BY position`, playerID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[verifiedLevel])
}

func removeFromLeaderboard(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil || id <= 0 {
			c.String(http.StatusNotFound, "Player not found")
			return
		}
		ctx := c.Request.Context()
		tx, err := pool.Begin(ctx)
		if err != nil {
			pageError(c, err)
			return
		}
		defer tx.Rollback(ctx)
		// Keep Classic placements and verifier assignments stable through commit.
		if _, err = tx.Exec(ctx, "LOCK TABLE levels IN SHARE MODE"); err != nil {
			pageError(c, err)
			return
		}
		levels, err := verifiedClassicLevels(ctx, tx, id)
		if err != nil {
			pageError(c, err)
			return
		}
		if len(levels) > 0 {
			c.String(http.StatusConflict, "This player verifies a Classic level: %s.", levels[0].Name)
			return
		}
		result, err := tx.Exec(ctx, "UPDATE players SET leaderboard_removed=true WHERE id=$1 AND is_active", id)
		if err != nil {
			pageError(c, err)
			return
		}
		if result.RowsAffected() == 0 {
			c.String(http.StatusNotFound, "Player not found")
			return
		}
		if err = tx.Commit(ctx); err != nil {
			pageError(c, err)
			return
		}
		c.Redirect(http.StatusSeeOther, "/leaderboard")
	}
}
