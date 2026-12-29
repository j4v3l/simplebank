package bank

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog/log"
	"golang.org/x/sync/singleflight"
)

const frankfurter = "https://api.frankfurter.dev/v2/rates?base=EUR&quotes=USD,GBP,CAD"
const rateLock = 906182 // serialize rate changes against exchange confirmations

type rates struct {
	ID     int64                  `json:"-"`
	Source string                 `json:"source"`
	Date   string                 `json:"date"`
	Cached bool                   `json:"cached"`
	Rates  map[string]json.Number `json:"rates"`
}

type publishedRate struct {
	Base  string      `json:"base"`
	Quote string      `json:"quote"`
	Date  string      `json:"date"`
	Rate  json.Number `json:"rate"`
}

var decimalRate = regexp.MustCompile(`^(0|[1-9][0-9]?)(\.[0-9]{1,12})?$`)

func fetchRates(ctx context.Context) (*rates, error) {
	url := os.Getenv("FRANKFURTER_URL")
	if url == "" {
		url = frankfurter
	}
	if url == "off" {
		return nil, errors.New("rate feed disabled")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	client := http.Client{Timeout: 8 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("rate feed returned %s", resp.Status)
	}
	var records []publishedRate
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 8193))
	if err != nil {
		return nil, err
	}
	if len(raw) > 8192 || json.Unmarshal(raw, &records) != nil || len(records) != 3 {
		return nil, errors.New("incomplete exchange rates")
	}
	set := &rates{Source: "Frankfurter", Date: records[0].Date, Rates: map[string]json.Number{"EUR": "1"}}
	d, err := time.Parse(time.DateOnly, set.Date)
	if err != nil || d.After(time.Now().UTC()) {
		return nil, errors.New("invalid publication date")
	}
	for _, record := range records {
		n, err := record.Rate.Float64()
		if record.Base != "EUR" || record.Date != set.Date || !validCurrency(record.Quote) ||
			set.Rates[record.Quote] != "" || !decimalRate.MatchString(record.Rate.String()) || err != nil || n < 0.01 || n > 100 {
			return nil, errors.New("invalid exchange rate set")
		}
		set.Rates[record.Quote] = record.Rate
	}
	return set, nil
}

func latest(ctx context.Context, tx pgx.Tx) (*rates, error) {
	var usd, gbp, cad string
	var set rates
	err := tx.QueryRow(ctx, `SELECT id,source,to_char(published,'YYYY-MM-DD'),cached OR fetched_at<now()-interval '2 hours',
		usd::text,gbp::text,cad::text FROM exchange_rates ORDER BY id DESC LIMIT 1`).
		Scan(&set.ID, &set.Source, &set.Date, &set.Cached, &usd, &gbp, &cad)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	set.Rates = map[string]json.Number{"EUR": "1", "USD": json.Number(usd), "GBP": json.Number(gbp), "CAD": json.Number(cad)}
	return &set, nil
}

var updates singleflight.Group

func refreshRates(ctx context.Context, pool *pgxpool.Pool) error {
	_, err, _ := updates.Do(fmt.Sprintf("%p", pool), func() (any, error) {
		set, feedErr := fetchRates(ctx)
		tx, err := pool.Begin(ctx)
		if err != nil {
			return nil, err
		}
		defer tx.Rollback(ctx)
		if _, err = tx.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", rateLock); err != nil {
			return nil, err
		}
		prev, err := latest(ctx, tx)
		if err != nil {
			return nil, err
		}
		if feedErr == nil && prev != nil && set.Date < prev.Date {
			feedErr = errors.New("rate feed returned an older publication")
		}
		switch {
		case feedErr != nil && prev != nil:
			_, err = tx.Exec(ctx, "UPDATE exchange_rates SET cached=true WHERE id=$1", prev.ID)
		case feedErr != nil:
			return nil, feedErr
		case prev != nil && prev.Date == set.Date && prev.Rates["USD"] == set.Rates["USD"] &&
			prev.Rates["GBP"] == set.Rates["GBP"] && prev.Rates["CAD"] == set.Rates["CAD"]:
			_, err = tx.Exec(ctx, "UPDATE exchange_rates SET cached=false,fetched_at=now() WHERE id=$1", prev.ID)
		default:
			_, err = tx.Exec(ctx, `INSERT INTO exchange_rates(source,published,usd,gbp,cad)
				VALUES ($1,$2::text::date,$3::text::numeric,$4::text::numeric,$5::text::numeric)`,
				set.Source, set.Date, set.Rates["USD"].String(), set.Rates["GBP"].String(), set.Rates["CAD"].String())
		}
		if err != nil {
			return nil, err
		}
		if err = tx.Commit(ctx); err != nil {
			return nil, err
		}
		return nil, feedErr
	})
	return err
}

// RunRates never blocks service startup. A complete snapshot remains usable
// through failed refreshes, including across restarts.
func RunRates(ctx context.Context, pool *pgxpool.Pool) {
	for ctx.Err() == nil {
		wait := time.Hour
		if err := refreshRates(ctx, pool); err != nil {
			log.Warn().Err(err).Msg("exchange rates unavailable, keeping last complete set")
			wait = 5 * time.Minute
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
	}
}

func (s service) refresh(r *http.Request, _ string) (any, error) {
	if err := refreshRates(r.Context(), s.db); err != nil {
		return nil, &apiError{http.StatusServiceUnavailable, "Live rates unavailable. Saved rates remain valid if available."}
	}
	return map[string]string{"message": "Exchange rates refreshed."}, nil
}
