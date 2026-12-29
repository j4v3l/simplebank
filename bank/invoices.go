package bank

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

type invoiceInput struct {
	Kind        string `json:"kind"`
	Recipient   string `json:"recipient"`
	Amount      int64  `json:"amount"`
	Currency    string `json:"currency"`
	Description string `json:"description"`
	DueDate     string `json:"due_date"`
}

func issueInvoice(ctx context.Context, tx pgx.Tx, user string, p invoiceInput) (receipt, error) {
	if p.Kind != "invoice" && p.Kind != "request" {
		return receipt{}, invalid("Choose an invoice or payment request.")
	}
	if !validAmount(p.Amount) || !validCurrency(p.Currency) {
		return receipt{}, invalid("Check the amount and currency.")
	}
	if !validText(p.Description, 160) {
		return receipt{}, invalid("Use up to 160 characters for the note.")
	}
	if strings.TrimSpace(p.Description) == "" {
		if p.Kind == "invoice" {
			return receipt{}, invalid("Add an invoice description.")
		}
		p.Description = "Payment request"
	}
	var dueDate *time.Time
	if p.DueDate != "" {
		due, err := time.Parse(time.DateOnly, p.DueDate)
		if err != nil || p.DueDate < time.Now().UTC().Format(time.DateOnly) {
			return receipt{}, invalid("Enter a due date of today or later.")
		}
		dueDate = &due
	}
	if _, _, _, err := pair(ctx, tx, user, p.Recipient, 0, p.Currency); err != nil {
		return receipt{}, err
	}
	result := receipt{Message: "Invoice sent.", Amount: p.Amount, Currency: p.Currency}
	if p.Kind == "request" {
		result.Message = "Payment request sent."
	}
	err := tx.QueryRow(ctx, `INSERT INTO invoices(issuer,payer,kind,currency,amount,description,due_date)
		VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id`, user, p.Recipient, p.Kind, p.Currency, p.Amount, p.Description, dueDate).Scan(&result.ID)
	return result, err
}

type payInput struct {
	InvoiceID int64 `json:"invoice_id"`
}

func payInvoice(ctx context.Context, tx pgx.Tx, user string, p payInput) (receipt, error) {
	var kind, currency string
	var input transferInput
	// Claim the invoice first. A failed debit rolls this change back too.
	err := tx.QueryRow(ctx, `UPDATE invoices SET paid_at=now() WHERE id=$1 AND payer=$2 AND paid_at IS NULL
		RETURNING issuer,kind,currency,amount,description`, p.InvoiceID, user).
		Scan(&input.Recipient, &kind, &currency, &input.Amount, &input.Description)
	if errors.Is(err, pgx.ErrNoRows) {
		return receipt{}, conflict("This item is unavailable or has already been paid.")
	}
	if err != nil {
		return receipt{}, err
	}
	err = tx.QueryRow(ctx, `SELECT id FROM accounts WHERE owner=$1 AND currency=$2 AND in_cents`, user, currency).Scan(&input.AccountID)
	if errors.Is(err, pgx.ErrNoRows) {
		return receipt{}, invalid("Open a " + currency + " wallet to pay this item.")
	}
	if err != nil {
		return receipt{}, err
	}
	input.Category = "Transfer"
	if kind == "invoice" {
		input.Category = "Invoice"
	}
	result, err := send(ctx, tx, user, input, 0, p.InvoiceID, kind)
	result.Message = "Payment complete."
	return result, err
}
