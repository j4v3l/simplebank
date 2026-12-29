package bank

import (
	"context"
	"errors"
	"math/big"
	"net/http"

	"github.com/jackc/pgx/v5"
)

type quoteInput struct {
	AccountID   int64 `json:"account_id"`
	ToAccountID int64 `json:"to_account_id"`
	Amount      int64 `json:"amount"`
}

type exchangeInput struct {
	quoteInput
	Rate     float64 `json:"rate"`
	Received int64   `json:"received"`
	Date     string  `json:"date"`
}

type Quote struct {
	Rate     float64 `json:"rate"`
	Received int64   `json:"received"`
	Source   string  `json:"source"`
	Date     string  `json:"date"`
	Cached   bool    `json:"cached"`
}

// Compute the cross rate from exact decimal ratios. The floating point value
// is for display only. Round the destination amount once, halves upward.
func (set *rates) convert(amount int64, from, to string) (*Quote, error) {
	src, ok1 := new(big.Rat).SetString(set.Rates[from].String())
	dst, ok2 := new(big.Rat).SetString(set.Rates[to].String())
	if !ok1 || !ok2 || src.Sign() <= 0 || dst.Sign() <= 0 {
		return nil, invalid("Unsupported currency.")
	}
	ratio := new(big.Rat).Quo(dst, src)
	display, _ := ratio.Float64()
	exact := new(big.Rat).Mul(big.NewRat(amount, 1), ratio)
	exact.Add(exact, big.NewRat(1, 2))
	rounded := new(big.Int).Quo(exact.Num(), exact.Denom())
	if !rounded.IsInt64() || rounded.Sign() <= 0 {
		return nil, invalid("The result must be at least one cent.")
	}
	return &Quote{display, rounded.Int64(), set.Source, set.Date, set.Cached}, nil
}

func price(ctx context.Context, tx pgx.Tx, user string, p quoteInput) (receipt, int64, error) {
	if p.AccountID == p.ToAccountID || !validAmount(p.Amount) {
		return receipt{}, 0, invalid("Choose two different wallets and enter a valid amount.")
	}
	var from, to string
	err := tx.QueryRow(ctx, `SELECT a.currency,b.currency FROM accounts a JOIN accounts b ON a.owner=b.owner
		WHERE a.id=$1 AND b.id=$2 AND a.owner=$3 AND a.in_cents AND b.in_cents`, p.AccountID, p.ToAccountID, user).Scan(&from, &to)
	if errors.Is(err, pgx.ErrNoRows) {
		return receipt{}, 0, invalid("Select two of your wallets.")
	}
	if err != nil {
		return receipt{}, 0, err
	}
	set, err := latest(ctx, tx)
	if err != nil {
		return receipt{}, 0, err
	}
	if set == nil {
		return receipt{}, 0, &apiError{http.StatusServiceUnavailable, "Rates are unavailable. Please refresh and try again."}
	}
	q, err := set.convert(p.Amount, from, to)
	return receipt{Quote: q, Amount: p.Amount, Currency: from, ToCurrency: to}, set.ID, err
}

func (s service) quote(r *http.Request, user string) (any, error) {
	var p quoteInput
	if err := decode(r, &p); err != nil {
		return nil, err
	}
	ctx := r.Context()
	tx, err := s.db.BeginTx(ctx, pgx.TxOptions{AccessMode: pgx.ReadOnly})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	result, _, err := price(ctx, tx, user, p)
	return result.Quote, err
}

func exchange(ctx context.Context, tx pgx.Tx, user string, p exchangeInput) (receipt, error) {
	// A new rate set cannot become current between checking and posting.
	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock_shared($1)", rateLock); err != nil {
		return receipt{}, err
	}
	result, rateID, err := price(ctx, tx, user, p.quoteInput)
	if err != nil {
		return receipt{}, err
	}
	if result.Date != p.Date || result.Rate != p.Rate || result.Received != p.Received {
		return receipt{}, conflict("Rates changed. Review the new quote and confirm again.")
	}
	move := posting{
		from: p.AccountID, to: p.ToAccountID, debit: p.Amount, credit: result.Received, kind: "exchange",
		category: "Exchange", description: result.Currency + " to " + result.ToCurrency, rateID: rateID,
	}
	result.ID, err = move.post(ctx, tx)
	result.Message = "Exchange complete."
	return result, err
}
