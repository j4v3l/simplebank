// Package bank exposes the authenticated banking workspace on the HTTP gateway.
// All amounts crossing the API, including balances, are integer cents.
package bank

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog/log"
)

type service struct {
	db   *pgxpool.Pool
	auth func(*http.Request) (string, error)
}

type apiError struct {
	status  int
	message string
}

func (e *apiError) Error() string   { return e.message }
func invalid(message string) error  { return &apiError{http.StatusBadRequest, message} }
func conflict(message string) error { return &apiError{http.StatusConflict, message} }

func Register(mux *http.ServeMux, pool *pgxpool.Pool, auth func(*http.Request) (string, error)) {
	s := service{pool, auth}
	mux.HandleFunc("GET /v1/bank", s.handle(s.snapshot))
	mux.HandleFunc("POST /v1/bank/rates", s.handle(s.refresh))
	mux.HandleFunc("POST /v1/bank/quote", s.handle(s.quote))
	mutation(mux, s, "account", openAccount)
	mutation(mux, s, "deposit", deposit)
	mutation(mux, s, "transfer", transfer)
	mutation(mux, s, "payment", payment)
	mutation(mux, s, "card", issueCard)
	mutation(mux, s, "card/update", updateCard)
	mutation(mux, s, "invoice", issueInvoice)
	mutation(mux, s, "pay", payInvoice)
	mutation(mux, s, "exchange", exchange)
}

func (s service) handle(endpoint func(*http.Request, string) (any, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		username, err := s.auth(r)
		var result any
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && username == "") {
			err = &apiError{http.StatusUnauthorized, "Please sign in again."}
		} else if err == nil {
			r.Body = http.MaxBytesReader(w, r.Body, 8192)
			result, err = endpoint(r, username)
		}
		if err != nil {
			var problem *apiError
			if !errors.As(err, &problem) {
				log.Error().Err(err).Str("route", r.URL.Path).Msg("banking operation failed")
				problem = &apiError{http.StatusInternalServerError, "Could not complete this operation. Please retry."}
			}
			w.WriteHeader(problem.status)
			result = map[string]string{"message": problem.message}
		}
		_ = json.NewEncoder(w).Encode(result)
	}
}

func decode(r *http.Request, v any) error {
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if d.Decode(v) != nil || d.Decode(new(any)) != io.EOF {
		return invalid("Check your details and use whole cents for amounts.")
	}
	return nil
}

type receipt struct {
	ID         int64  `json:"id"`
	Message    string `json:"message"`
	Amount     int64  `json:"amount,omitempty"`
	Currency   string `json:"currency,omitempty"`
	ToCurrency string `json:"to_currency,omitempty"`
	*Quote
}

// Reserve the key in the same transaction as the ledger writes. The unique
// constraint serializes concurrent retries. A rollback frees the key, while a
// committed operation always has its original receipt available to replay.
func mutation[T any](mux *http.ServeMux, s service, action string,
	apply func(context.Context, pgx.Tx, string, T) (receipt, error)) {
	mux.HandleFunc("POST /v1/bank/"+action, s.handle(func(r *http.Request, user string) (any, error) {
		ctx := r.Context()
		key, err := uuid.Parse(r.Header.Get("Idempotency-Key"))
		if err != nil || key == uuid.Nil {
			return nil, invalid("Please supply a unique Idempotency-Key.")
		}
		var args T
		if err := decode(r, &args); err != nil {
			return nil, err
		}
		tx, err := s.db.Begin(ctx)
		if err != nil {
			return nil, err
		}
		defer tx.Rollback(ctx)
		tag, err := tx.Exec(ctx, `INSERT INTO bank_receipts (owner, request_id, action, request)
			VALUES ($1,$2,$3,$4) ON CONFLICT DO NOTHING`, user, key.String(), action, args)
		if err != nil {
			return nil, err
		}
		var result receipt
		if tag.RowsAffected() == 0 {
			var same bool
			var raw []byte
			err = tx.QueryRow(ctx, `SELECT action=$3 AND request=$4, response FROM bank_receipts
				WHERE owner=$1 AND request_id=$2`, user, key.String(), action, args).Scan(&same, &raw)
			if err != nil {
				return nil, err
			}
			if !same {
				return nil, conflict("This request key has already been used with different details.")
			}
			if err := json.Unmarshal(raw, &result); err != nil {
				return nil, err
			}
			return result, nil
		}
		result, err = apply(ctx, tx, user, args)
		if err != nil {
			return nil, err
		}
		if _, err = tx.Exec(ctx, `UPDATE bank_receipts SET response=$3 WHERE owner=$1 AND request_id=$2`,
			user, key.String(), result); err != nil {
			return nil, err
		}
		return result, tx.Commit(ctx)
	}))
}
