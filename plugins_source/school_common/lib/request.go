package lib

import (
	"context"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lariv-in/lariv/core"
	usersLib "github.com/lariv-in/lariv/plugins/users/lib"
)

const maxFormBodyBytes = 4 << 20

// ActorFromBus returns the current authenticated actor from the core.App bus.
func ActorFromBus(app *core.App, ctx context.Context) (usersLib.Actor, bool) {
	if app == nil {
		return usersLib.Actor{}, false
	}
	fn, ok := app.GetItem[func(context.Context) (int64, string, bool, bool)]("users", "current_user")
	if !ok || fn == nil {
		return usersLib.Actor{}, false
	}
	id, role, superuser, ok := fn(ctx)
	if !ok {
		return usersLib.Actor{}, false
	}
	return usersLib.Actor{UserID: id, Role: role, Superuser: superuser}, true
}

// PoolFromApp retrieves the shared PostgreSQL pool from the bus.
func PoolFromApp(app *core.App) (*pgxpool.Pool, error) {
	if app == nil {
		return nil, ValidationError{Message: "app bus is nil"}
	}
	pool, ok := app.GetItem[*pgxpool.Pool]("db", "pg")
	if !ok || pool == nil {
		return nil, ValidationError{Message: "database pool not found in app bus"}
	}
	return pool, nil
}

// RequestValues reads URL query parameters merged with POST/PUT/QUERY body parameters.
func RequestValues(r *http.Request) url.Values {
	vals := url.Values{}
	if r == nil {
		return vals
	}
	if r.URL != nil {
		for k, vs := range r.URL.Query() {
			vals[k] = append([]string(nil), vs...)
		}
	}
	if r.Body == nil || r.Method == http.MethodGet || r.Method == http.MethodHead {
		return vals
	}
	bodyVals := url.Values{}
	ct := r.Header.Get("Content-Type")
	mt, _, err := mime.ParseMediaType(ct)
	if err == nil && mt == "multipart/form-data" {
		if mr, err := r.MultipartReader(); err == nil {
			for {
				part, err := mr.NextPart()
				if err != nil {
					break
				}
				name := part.FormName()
				if name != "" && part.FileName() == "" {
					b, _ := io.ReadAll(io.LimitReader(part, maxFormBodyBytes))
					bodyVals.Add(name, string(b))
				}
				_ = part.Close()
			}
		}
	} else if (err == nil && (mt == "application/x-www-form-urlencoded" || mt == "")) || ct == "" {
		if b, err := io.ReadAll(io.LimitReader(r.Body, maxFormBodyBytes)); err == nil {
			if parsed, err := url.ParseQuery(string(b)); err == nil {
				for k, vs := range parsed {
					bodyVals[k] = append(bodyVals[k], vs...)
				}
			}
		}
	}
	for k, vs := range bodyVals {
		vals[k] = append([]string(nil), vs...)
	}
	return vals
}

// ParseIDParam parses a positive int64 route parameter.
func ParseIDParam(r *http.Request, name string) (int64, error) {
	id, err := strconv.ParseInt(strings.TrimSpace(r.PathValue(name)), 10, 64)
	if err != nil || id <= 0 {
		return 0, NotFoundError{Message: "record not found"}
	}
	return id, nil
}

// OptionalString trims s and returns nil when empty.
func OptionalString(s string) *string {
	t := strings.TrimSpace(s)
	if t == "" {
		return nil
	}
	return &t
}

// OptionalInt64 parses a positive int64 string or returns nil when blank.
func OptionalInt64(s string) (*int64, error) {
	t := strings.TrimSpace(s)
	if t == "" {
		return nil, nil
	}
	n, err := strconv.ParseInt(t, 10, 64)
	if err != nil {
		return nil, ValidationError{Message: "invalid numeric value"}
	}
	return &n, nil
}

// OptionalDate parses YYYY-MM-DD or returns nil when blank.
func OptionalDate(s string) (*time.Time, error) {
	t := strings.TrimSpace(s)
	if t == "" {
		return nil, nil
	}
	d, err := time.Parse("2006-01-02", t)
	if err != nil {
		return nil, ValidationError{Message: "invalid date format (expected YYYY-MM-DD)"}
	}
	return &d, nil
}

// DerefString safely dereferences a *string.
func DerefString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// ParseSortSpec splits a sort parameter like "-name" or "name:desc" into (col, dir).
func ParseSortSpec(spec string) (col string, dir string) {
	s := strings.TrimSpace(spec)
	if s == "" {
		return "", "asc"
	}
	if strings.HasPrefix(s, "-") {
		return strings.TrimSpace(s[1:]), "desc"
	}
	if parts := strings.SplitN(s, ":", 2); len(parts) == 2 {
		d := strings.ToLower(strings.TrimSpace(parts[1]))
		if d == "desc" {
			return strings.TrimSpace(parts[0]), "desc"
		}
		return strings.TrimSpace(parts[0]), "asc"
	}
	return s, "asc"
}

// ParsePage parses a 1-based page number defaulting to 1.
func ParsePage(s string) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil || n < 1 {
		return 1
	}
	return n
}

// ParsePageSize parses a page size clamped to [1, 100], defaulting to 20.
func ParsePageSize(s string) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil || n < 1 {
		return 20
	}
	if n > 100 {
		return 100
	}
	return n
}

// UserNamesByID loads user display names for the given IDs.
func UserNamesByID(ctx context.Context, pool *pgxpool.Pool, ids []int64) map[int64]string {
	out := map[int64]string{}
	if pool == nil || len(ids) == 0 {
		return out
	}
	seen := map[int64]bool{}
	uniq := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id > 0 && !seen[id] {
			seen[id] = true
			uniq = append(uniq, id)
		}
	}
	if len(uniq) == 0 {
		return out
	}
	rows, err := pool.Query(ctx, `SELECT id, name FROM users.users WHERE id = ANY($1)`, uniq)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var name string
		if err := rows.Scan(&id, &name); err == nil {
			out[id] = name
		}
	}
	return out
}

// FirstNonEmpty returns the first non-whitespace string in vals.
func FirstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if t := strings.TrimSpace(v); t != "" {
			return t
		}
	}
	return ""
}
