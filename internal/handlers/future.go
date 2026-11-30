package handlers

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"local-demonlist/internal/middleware"
	"local-demonlist/internal/models"
	"local-demonlist/internal/queries"
)

type futureLevel struct {
	ID                             int
	Name, Author, Difficulty, Icon string
	Upcoming                       bool
	ProjectedPosition, Position    int
}

func projectedLevels(ctx context.Context, pool *pgxpool.Pool) ([]futureLevel, error) {
	rows, err := pool.Query(ctx, queries.Pages("future"))
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[futureLevel])
}

func futureListHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		levels, err := projectedLevels(c.Request.Context(), pool)
		if err != nil {
			pageError(c, err)
			return
		}
		renderPage(c, http.StatusOK, "future.html", gin.H{"Levels": levels})
	}
}

func renderLevelForm(c *gin.Context, pool *pgxpool.Pool, status int, form models.CreateLevelRequest, id int64, message string) {
	data := gin.H{"Form": form, "EditID": id, "Error": message}
	if form.List == "future" {
		options, err := projectedLevels(c.Request.Context(), pool)
		if err != nil {
			pageError(c, err)
			return
		}
		data["Options"] = options
	}
	renderPage(c, status, "add_level.html", data)
}

// The caller holds the list write lock. A target can be an official level,
// another forecast in the same group, or zero for the end of the list.
func saveUpcoming(ctx context.Context, tx pgx.Tx, id int64, form models.CreateLevelRequest) (int64, error) {
	var anchor *int
	var order *int64
	if form.BeforeID != 0 {
		err := tx.QueryRow(ctx, `SELECT CASE WHEN status='classic' THEN id ELSE before_classic_id END, future_order
			FROM levels WHERE id=$1 AND id<>$2 AND archived_at IS NULL`, form.BeforeID, id).Scan(&anchor, &order)
		if err != nil {
			return id, err
		}
	}
	if order == nil {
		err := tx.QueryRow(ctx, `SELECT COALESCE(max(future_order), 0)+1 FROM levels
			WHERE before_classic_id IS NOT DISTINCT FROM $1::integer`, anchor).Scan(&order)
		if err != nil {
			return id, err
		}
	} else {
		_, err := tx.Exec(ctx, `UPDATE levels SET future_order=future_order+1
			WHERE before_classic_id IS NOT DISTINCT FROM $1::integer AND future_order >= $2 AND id<>$3`, anchor, order, id)
		if err != nil {
			return id, err
		}
	}
	if id != 0 {
		_, err := tx.Exec(ctx, `UPDATE levels SET name=$1, author=$2, difficulty=$3, level_icon=NULLIF($4,''),
			before_classic_id=$5, future_order=$6 WHERE id=$7`, form.Name, form.Author, form.Difficulty, form.Icon, anchor, order, id)
		return id, err
	}
	err := tx.QueryRow(ctx, `INSERT INTO levels(name, author, difficulty, level_icon, before_classic_id, future_order, status)
		VALUES ($1,$2,$3,NULLIF($4,''),$5,$6,'upcoming') RETURNING id`,
		form.Name, form.Author, form.Difficulty, form.Icon, anchor, order).Scan(&id)
	return id, err
}

type promotionForm struct {
	GameID   int64  `form:"game_id" binding:"required,min=1,max=9007199254740991"`
	Position int    `form:"position" binding:"required,min=1"`
	Verifier string `form:"verifier" binding:"required,max=64"`
	VideoURL string `form:"video_url" binding:"required"`
}

func promoteLevelHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := levelID(c)
		if !ok {
			return
		}
		var form promotionForm
		fail := func(status int, message string) {
			renderPage(c, status, "promote.html", gin.H{"ID": id, "Form": form, "Error": message})
		}
		middleware.LimitRequestBody(c, 8192)
		err := c.ShouldBind(&form)
		form.Verifier = strings.TrimSpace(form.Verifier)
		form.VideoURL = strings.TrimSpace(form.VideoURL)
		video, parseErr := url.Parse(form.VideoURL)
		if err != nil || form.Verifier == "" || strings.ContainsRune(form.Verifier, 0) || parseErr != nil || video.Host == "" || (video.Scheme != "http" && video.Scheme != "https") {
			fail(400, "Enter the official placement, a positive game ID, the verifier and a full http(s) verification video URL.")
			return
		}
		ctx := c.Request.Context()
		tx, err := pool.Begin(ctx)
		if err != nil {
			pageError(c, err)
			return
		}
		defer tx.Rollback(ctx)
		if _, err = tx.Exec(ctx, "LOCK TABLE levels IN SHARE ROW EXCLUSIVE MODE"); err != nil {
			pageError(c, err)
			return
		}
		var upcoming bool
		var maxPosition int
		err = tx.QueryRow(ctx, `SELECT status='upcoming', (SELECT count(position)+1 FROM levels) FROM levels WHERE id=$1`, id).Scan(&upcoming, &maxPosition)
		if errors.Is(err, pgx.ErrNoRows) {
			c.String(404, "Level not found")
			return
		}
		if err != nil {
			pageError(c, err)
			return
		}
		if !upcoming {
			c.String(409, "This level is already in Classic.")
			return
		}
		if form.Position > maxPosition {
			tx.Rollback(ctx)
			fail(400, "Highest allowed placement number: "+strconv.Itoa(maxPosition))
			return
		}
		// When the official placement matches the forecast slot, keep preceding
		// siblings above this level in the projected list.
		_, err = tx.Exec(ctx, `UPDATE levels sibling SET before_classic_id=target.id
			FROM levels target JOIN future_placements f ON f.id=target.id
			WHERE target.id=$1 AND f.classic_slot=$2 AND sibling.future_order<target.future_order
			AND sibling.before_classic_id IS NOT DISTINCT FROM target.before_classic_id`, id, form.Position)
		if err == nil {
			_, err = tx.Exec(ctx, queries.Levels("shift_positions"), form.Position)
		}
		if err == nil {
			_, err = tx.Exec(ctx, `UPDATE levels SET status='classic', position=$2, game_id=$3, verifier=$4,
			video_url=$5, before_classic_id=NULL, future_order=NULL WHERE id=$1`, id, form.Position, form.GameID, form.Verifier, form.VideoURL)
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.ConstraintName == "levels_game_id_unique" {
				tx.Rollback(ctx)
				fail(409, "A level with this game ID already exists.")
				return
			}
			if pgErr.Code == "22023" {
				tx.Rollback(ctx)
				fail(400, "Check the verifier nickname. It must identify one player.")
				return
			}
		}
		if err == nil {
			err = tx.Commit(ctx)
		}
		if err != nil {
			pageError(c, err)
			return
		}
		c.Redirect(http.StatusSeeOther, "/levels/"+strconv.FormatInt(id, 10))
	}
}
