// Package webapp serves the first-party browser client alongside the gRPC gateway.
package webapp

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog/log"
	"github.com/techschool/simplebank/bank"
	"github.com/techschool/simplebank/gapi"
	"github.com/techschool/simplebank/worker"
)

const sessionHeader = "X-Bank-Session"

type server struct {
	pool    *pgxpool.Pool
	gateway *gapi.Server
	tasks   worker.TaskDistributor
	ai      *assistant
}

type message struct {
	Message string `json:"message"`
}
type problem struct {
	status  int
	message string
}

func (p problem) Error() string { return p.message }
func invalid(text string) error { return problem{400, text} }

func Register(ctx context.Context, mux *http.ServeMux, pool *pgxpool.Pool, gateway *gapi.Server, tasks worker.TaskDistributor, development bool) {
	s := server{pool, gateway, tasks, newAssistant(ctx)}
	mux.HandleFunc("POST /v1/auth/register", handler(s.register))
	mux.HandleFunc("POST /v1/auth/login", handler(s.login))
	mux.HandleFunc("POST /v1/auth/logout", handler(s.logout))
	mux.HandleFunc("POST /v1/auth/verify", handler(s.verify))
	if development {
		mux.HandleFunc("POST /v1/auth/demo", handler(s.demo))
	}
	mux.HandleFunc("GET /v1/me", s.private(s.profile))
	mux.HandleFunc("POST /v1/auth/resend", s.private(s.resend))
	mux.HandleFunc("POST /v1/auth/update", s.private(s.update))
	mux.HandleFunc("POST /v1/assistant", s.private(s.ask))
	bank.Register(mux, pool, s.authorize)
}

type endpoint func(http.ResponseWriter, *http.Request) (any, error)

func handler(next endpoint) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		r.Body = http.MaxBytesReader(w, r.Body, 16384)
		result, err := next(w, r)
		if err != nil {
			var p problem
			if !errors.As(err, &p) {
				log.Error().Err(err).Str("path", r.URL.Path).Msg("web request failed")
				p = problem{500, "SimpleBank could not complete this request."}
			}
			w.WriteHeader(p.status)
			result = message{p.message}
		}
		_ = json.NewEncoder(w).Encode(result)
	}
}

func decode(r *http.Request, data any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if dec.Decode(data) != nil || dec.Decode(new(any)) != io.EOF {
		return invalid("Please check the submitted fields.")
	}
	return nil
}

func digest(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

// The gateway stores only a digest of a random handle. A session expires after
// one day of inactivity or after 30 days even if continuously used.
func (s server) authorize(r *http.Request) (string, error) {
	token := r.Header.Get(sessionHeader)
	if len(token) != 43 {
		return "", pgx.ErrNoRows
	}
	var username string
	err := s.pool.QueryRow(r.Context(), `UPDATE web_sessions
        SET expires_at=least(now()+interval '1 day',created_at+interval '30 days')
        WHERE token_hash=$1 AND expires_at>now() RETURNING username`, digest(token)).Scan(&username)
	if expected := r.Header.Get("X-Expected-User"); err == nil && expected != "" && expected != username {
		return "", pgx.ErrNoRows
	}
	return username, err
}

func (s server) private(next func(http.ResponseWriter, *http.Request, string) (any, error)) http.HandlerFunc {
	return handler(func(w http.ResponseWriter, r *http.Request) (any, error) {
		username, err := s.authorize(r)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, problem{401, "Please sign in again."}
		}
		if err != nil {
			return nil, err
		}
		return next(w, r, username)
	})
}

func (s server) issue(w http.ResponseWriter, r *http.Request, username, hash string) (any, error) {
	token := base64.RawURLEncoding.EncodeToString(makeRandom())
	ctx := r.Context()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	_, err = tx.Exec(ctx, `DELETE FROM web_sessions WHERE token_hash=$1 OR expires_at<=now()`, digest(r.Header.Get(sessionHeader)))
	if err != nil {
		return nil, err
	}
	// Lock the user so that concurrent password changes also revoke this login.
	tag, err := tx.Exec(ctx, `INSERT INTO web_sessions(token_hash,username)
        SELECT $1,username FROM users WHERE username=$2 AND hashed_password=$3 FOR UPDATE`, digest(token), username, hash)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() != 1 {
		return nil, problem{401, "Please sign in again."}
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	w.Header().Set(sessionHeader, token)
	return s.profile(w, r, username)
}

func makeRandom() []byte {
	var secret [32]byte
	rand.Read(secret[:])
	return secret[:]
}

func (s server) logout(_ http.ResponseWriter, r *http.Request) (any, error) {
	_, err := s.pool.Exec(r.Context(), "DELETE FROM web_sessions WHERE token_hash=$1", digest(r.Header.Get(sessionHeader)))
	return message{"Signed out."}, err
}
