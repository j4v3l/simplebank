package bank

import (
	"context"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
)

type account struct {
	ID       int64  `json:"id"`
	Currency string `json:"currency"`
	Balance  int64  `json:"balance"`
}

type card struct {
	ID        int64  `json:"id"`
	AccountID int64  `json:"account_id"`
	LastFour  string `json:"last_four"`
	Frozen    bool   `json:"frozen"`
	Limit     int64  `json:"limit"`
	Spent     int64  `json:"spent"`
}

type entry struct {
	ID           int64     `json:"id"`
	AccountID    int64     `json:"account_id"`
	Amount       int64     `json:"amount"`
	Category     string    `json:"category"`
	Description  string    `json:"description"`
	Kind         string    `json:"kind"`
	Counterparty string    `json:"counterparty"`
	CreatedAt    time.Time `json:"created_at"`
}

type invoice struct {
	ID          int64     `json:"id"`
	Kind        string    `json:"kind"`
	Sender      string    `json:"sender"`
	Recipient   string    `json:"recipient"`
	Amount      int64     `json:"amount"`
	Currency    string    `json:"currency"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	DueDate     string    `json:"due_date"`
}

type snapshot struct {
	Accounts []account `json:"accounts"`
	Cards    []card    `json:"cards"`
	Entries  []entry   `json:"entries"`
	Invoices []invoice `json:"invoices"`
	Rates    *rates    `json:"rates"`
}

func list[T any](ctx context.Context, tx pgx.Tx, query string, user string) ([]T, error) {
	rows, err := tx.Query(ctx, query, user)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[T])
}

const cardSpent = `SELECT COALESCE(-sum(amount),0)::bigint FROM entries
	WHERE card_id=c.id AND created_at >= date_trunc('month',now(),'UTC')`

func (s service) snapshot(r *http.Request, user string) (any, error) {
	ctx := r.Context()
	// Accounts created with the original API may not yet have any wallets.
	if _, err := s.db.Exec(ctx, `INSERT INTO accounts(owner,currency,balance)
		SELECT $1::varchar,'USD',0 WHERE NOT EXISTS (SELECT 1 FROM accounts WHERE owner=$1 AND currency='USD') ON CONFLICT DO NOTHING`, user); err != nil {
		return nil, err
	}
	// Balances, activity and card totals must agree even during a concurrent payment.
	tx, err := s.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	var b snapshot
	b.Accounts, err = list[account](ctx, tx, `SELECT id,currency,balance FROM accounts
		WHERE owner=$1 AND in_cents ORDER BY id`, user)
	if err != nil {
		return nil, err
	}
	b.Cards, err = list[card](ctx, tx, `SELECT c.id,c.account_id,c.last_four,c.frozen,c.monthly_limit,(`+cardSpent+`)
		FROM cards c JOIN accounts a ON c.account_id=a.id WHERE owner=$1 AND in_cents ORDER BY c.id`, user)
	if err != nil {
		return nil, err
	}
	b.Entries, err = list[entry](ctx, tx, `SELECT e.id,e.account_id,e.amount,e.category,e.description,e.kind,e.counterparty,e.created_at
		FROM entries e JOIN accounts a ON e.account_id=a.id
		WHERE owner=$1 AND in_cents ORDER BY e.created_at DESC,e.id DESC`, user)
	if err != nil {
		return nil, err
	}
	b.Invoices, err = list[invoice](ctx, tx, `SELECT id,kind,issuer,payer,amount,currency,description,
		CASE WHEN paid_at IS NULL THEN 'pending' ELSE 'paid' END,created_at,COALESCE(to_char(due_date,'YYYY-MM-DD'),'')
		FROM invoices WHERE issuer=$1 OR payer=$1 ORDER BY created_at DESC,id DESC`, user)
	if err != nil {
		return nil, err
	}
	b.Rates, err = latest(ctx, tx)
	if err != nil {
		return nil, err
	}
	// The UI groups ISO dates by their calendar prefix. Normalize here even
	// when pgx is running on a host whose local timezone differs from UTC.
	for i := range b.Entries {
		b.Entries[i].CreatedAt = b.Entries[i].CreatedAt.UTC()
	}
	for i := range b.Invoices {
		b.Invoices[i].CreatedAt = b.Invoices[i].CreatedAt.UTC()
	}
	return b, tx.Commit(ctx)
}
