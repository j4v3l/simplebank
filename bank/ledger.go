package bank

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/techschool/simplebank/val"
)

const maxAmount = 1_000_000_000

// Stay within exact integer range in JavaScript, including during formatting.
const maxBalance = 1_000_000_000_000_000

func validAmount(n int64) bool { return n > 0 && n <= maxAmount }
func validCurrency(c string) bool {
	return c == "USD" || c == "EUR" || c == "CAD" || c == "GBP"
}
func validText(s string, n int) bool {
	return utf8.RuneCountInString(s) <= n && strings.IndexFunc(s, unicode.IsControl) == -1
}

type accountInput struct {
	Currency string `json:"currency"`
}

func openAccount(ctx context.Context, tx pgx.Tx, user string, p accountInput) (receipt, error) {
	if !validCurrency(p.Currency) {
		return receipt{}, invalid("Choose USD, EUR, CAD or GBP.")
	}
	result := receipt{Message: p.Currency + " wallet opened.", Currency: p.Currency}
	err := tx.QueryRow(ctx, `INSERT INTO accounts(owner,currency,balance) VALUES ($1,$2,0)
		ON CONFLICT DO NOTHING RETURNING id`, user, p.Currency).Scan(&result.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		return receipt{}, conflict("You already have a wallet in this currency.")
	}
	return result, err
}

type depositInput struct {
	AccountID int64 `json:"account_id"`
	Amount    int64 `json:"amount"`
}

func deposit(ctx context.Context, tx pgx.Tx, user string, p depositInput) (receipt, error) {
	if !validAmount(p.Amount) {
		return receipt{}, invalid("Enter a deposit between 0.01 and 10,000,000.00.")
	}
	result := receipt{Message: "Deposit complete.", Amount: p.Amount}
	err := tx.QueryRow(ctx, `UPDATE accounts SET balance=balance+$3
		WHERE id=$1 AND owner=$2 AND in_cents AND balance <= $4 RETURNING currency`, p.AccountID, user, p.Amount, maxBalance-p.Amount).Scan(&result.Currency)
	if errors.Is(err, pgx.ErrNoRows) {
		return receipt{}, invalid("Wallet unavailable or balance limit exceeded.")
	}
	if err != nil {
		return receipt{}, err
	}
	err = tx.QueryRow(ctx, `INSERT INTO entries(account_id,amount,kind,category,description)
		VALUES ($1,$2,'deposit','Income','Wallet deposit') RETURNING id`, p.AccountID, p.Amount).Scan(&result.ID)
	return result, err
}

type transferInput struct {
	AccountID   int64  `json:"account_id"`
	Recipient   string `json:"recipient"`
	Amount      int64  `json:"amount"`
	Description string `json:"description"`
	Category    string `json:"category"`
}

func transfer(ctx context.Context, tx pgx.Tx, user string, p transferInput) (receipt, error) {
	return send(ctx, tx, user, p, 0, 0, "transfer")
}

// Resolve both wallets with a single tenant check. A demo customer can only
// interact with other demo users, in either direction and in every currency.
func pair(ctx context.Context, tx pgx.Tx, user, recipient string, accountID int64, currency string) (int64, int64, string, error) {
	if user == recipient || val.ValidateUsername(recipient) != nil {
		return 0, 0, "", invalid("Choose another SimpleBank user.")
	}
	var source, dest int64
	var code string
	err := tx.QueryRow(ctx, `SELECT a.id,b.id,a.currency FROM accounts a
		JOIN users u ON u.username=a.owner
		JOIN users v ON v.is_demo=u.is_demo AND v.username=$2
		JOIN accounts b ON b.owner=v.username AND b.currency=a.currency
		WHERE a.owner=$1 AND a.in_cents AND b.in_cents
			AND (($3::bigint>0 AND a.id=$3) OR ($3=0 AND a.currency=$4))`,
		user, recipient, accountID, currency).Scan(&source, &dest, &code)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, 0, "", invalid("Check the recipient and make sure you both have a wallet in this currency.")
	}
	return source, dest, code, err
}

func send(ctx context.Context, tx pgx.Tx, user string, p transferInput, cardID, invoiceID int64, kind string) (receipt, error) {
	if !validAmount(p.Amount) {
		return receipt{}, invalid("Enter an amount between 0.01 and 10,000,000.00.")
	}
	if !validText(p.Description, 160) || !validText(p.Category, 40) {
		return receipt{}, invalid("Use up to 160 characters for the note and 40 for the category.")
	}
	description := strings.TrimSpace(p.Description)
	if description == "" {
		description = "Transfer"
	}
	category := strings.TrimSpace(p.Category)
	if category == "" {
		category = "Transfer"
	}
	if p.AccountID <= 0 {
		return receipt{}, invalid("Select a wallet.")
	}
	from, to, code, err := pair(ctx, tx, user, p.Recipient, p.AccountID, "")
	if err != nil {
		return receipt{}, err
	}
	move := posting{
		from: from, to: to, debit: p.Amount, credit: p.Amount, kind: kind,
		sender: user, recipient: p.Recipient, category: category, description: description,
		cardID: cardID, invoiceID: invoiceID,
	}
	id, err := move.post(ctx, tx)
	return receipt{ID: id, Amount: p.Amount, Currency: code, Message: "Transfer complete."}, err
}

// Each movement posts both entries and updates both balances in the caller's
// transaction. A conversion has unequal debit and credit, linked by its rate set.
type posting struct {
	from, to, debit, credit                        int64
	kind, sender, recipient, category, description string
	cardID, invoiceID, rateID                      int64
	createdAt                                      *time.Time
}

func (p posting) post(ctx context.Context, tx pgx.Tx) (int64, error) {
	if p.from == p.to || p.debit <= 0 || p.credit <= 0 {
		return 0, invalid("Invalid wallet movement.")
	}
	// Always lock the smaller wallet ID first, even on reciprocal transfers.
	tag, err := tx.Exec(ctx, `SELECT id FROM accounts WHERE id IN ($1,$2) AND in_cents ORDER BY id FOR NO KEY UPDATE`, p.from, p.to)
	if err != nil {
		return 0, err
	}
	if tag.RowsAffected() != 2 {
		return 0, invalid("Wallet unavailable.")
	}
	tag, err = tx.Exec(ctx, `UPDATE accounts SET balance=balance-$2 WHERE id=$1 AND balance >= $2`, p.from, p.debit)
	if err != nil {
		return 0, err
	}
	if tag.RowsAffected() != 1 {
		return 0, conflict("Insufficient funds in this wallet.")
	}
	tag, err = tx.Exec(ctx, `UPDATE accounts SET balance=balance+$2 WHERE id=$1 AND balance <= $3`, p.to, p.credit, maxBalance-p.credit)
	if err != nil {
		return 0, err
	}
	if tag.RowsAffected() != 1 {
		return 0, conflict("Destination balance limit exceeded.")
	}
	var id int64
	err = tx.QueryRow(ctx, `INSERT INTO transfers(from_account_id,to_account_id,amount,created_at)
		VALUES ($1,$2,$3,COALESCE($4::timestamptz,now())) RETURNING id`, p.from, p.to, p.debit, p.createdAt).Scan(&id)
	if err != nil {
		return 0, err
	}
	_, err = tx.Exec(ctx, `INSERT INTO entries(account_id,amount,kind,description,category,counterparty,card_id,invoice_id,rate_id,transfer_id,created_at)
		VALUES ($1,$2,$3,$4,$5,$6,NULLIF($7::bigint,0),NULLIF($8::bigint,0),NULLIF($9::bigint,0),$10,COALESCE($11::timestamptz,now())),
		       ($12,$13,$3,$4,$5,$14,NULL,NULLIF($8::bigint,0),NULLIF($9::bigint,0),$10,COALESCE($11::timestamptz,now()))`,
		p.from, -p.debit, p.kind, p.description, p.category, p.recipient, p.cardID, p.invoiceID, p.rateID, id, p.createdAt, p.to, p.credit, p.sender)
	return id, err
}
