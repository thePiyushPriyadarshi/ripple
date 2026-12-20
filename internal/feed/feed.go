package feed

import (
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/thePiyushPriyadarshi/ripple/internal/platform/httpx"
	"github.com/thePiyushPriyadarshi/ripple/internal/users"
)

type Post struct {
	ID        int64     `json:"id"`
	Handle    string    `json:"handle"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
}

type Handler struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *Handler {
	return &Handler{
		db: db,
	}
}

// List returns a page of the caller's home feed, newest first

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))

	if limit < 1 {
		limit = 20
	}
	limit = min(limit, 100)

	offset, _ := strconv.Atoi(q.Get("offset"))
	rows, _ := h.db.Query(r.Context(),
		`select p.id, u.handle, p.body, p.created_at 
		from follows f 
		join posts p on p.user_id = f.followee_id 
		join users u on u.id = p.user_id 
		where f.follower_id = $1 
		order by p.id desc 
		limit $2 offset $3`,
		users.ID(r.Context()), limit, offset)

	posts, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Post])

	if err != nil {
		httpx.ServerError(w, r, err)
		return
	}

	httpx.JSON(w, http.StatusOK, map[string]any{"posts": posts})
}
