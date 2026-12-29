package bank

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"

	"github.com/jackc/pgx/v5"
)

type issueCardInput struct {
	AccountID int64 `json:"account_id"`
	Limit     int64 `json:"limit"`
}

func issueCard(ctx context.Context, tx pgx.Tx, user string, p issueCardInput) (receipt, error) {
	if !validAmount(p.Limit) {
		return receipt{}, invalid("Set a monthly limit between 0.01 and 10,000,000.00.")
	}
	tag, err := tx.Exec(ctx, `SELECT id FROM accounts WHERE id=$1 AND owner=$2 AND in_cents FOR NO KEY UPDATE`, p.AccountID, user)
	if err != nil {
		return receipt{}, err
	}
	if tag.RowsAffected() != 1 {
		return receipt{}, invalid("Select one of your wallets.")
	}
	var count int
	if err = tx.QueryRow(ctx, `SELECT count(*) FROM cards WHERE account_id=$1`, p.AccountID).Scan(&count); err != nil {
		return receipt{}, err
	}
	if count >= 10 {
		return receipt{}, conflict("You can have up to ten cards per wallet.")
	}
	// These local virtual cards have only a four-digit display identifier.
	result := receipt{Message: "Virtual card issued."}
	for {
		n, err := rand.Int(rand.Reader, big.NewInt(10000))
		if err != nil {
			return receipt{}, err
		}
		err = tx.QueryRow(ctx, `INSERT INTO cards(account_id,last_four,monthly_limit)
			VALUES ($1,$2,$3) ON CONFLICT DO NOTHING RETURNING id`, p.AccountID, fmt.Sprintf("%04d", n.Int64()), p.Limit).Scan(&result.ID)
		if !errors.Is(err, pgx.ErrNoRows) {
			return result, err
		}
	}
}

type updateCardInput struct {
	CardID int64 `json:"card_id"`
	Limit  int64 `json:"limit"`
	Frozen *bool `json:"frozen"`
}

func updateCard(ctx context.Context, tx pgx.Tx, user string, p updateCardInput) (receipt, error) {
	if p.Frozen == nil || !validAmount(p.Limit) {
		return receipt{}, invalid("Choose a card status and monthly limit between 0.01 and 10,000,000.00.")
	}
	tag, err := tx.Exec(ctx, `UPDATE cards c SET monthly_limit=$3,frozen=$4 FROM accounts a
		WHERE c.id=$1 AND c.account_id=a.id AND a.owner=$2 AND a.in_cents`, p.CardID, user, p.Limit, *p.Frozen)
	if err != nil {
		return receipt{}, err
	}
	if tag.RowsAffected() != 1 {
		return receipt{}, invalid("Card unavailable.")
	}
	return receipt{ID: p.CardID, Message: "Card updated."}, nil
}

type paymentInput struct {
	CardID      int64  `json:"card_id"`
	Amount      int64  `json:"amount"`
	Recipient   string `json:"recipient"`
	Description string `json:"description"`
	Category    string `json:"category"`
}

func payment(ctx context.Context, tx pgx.Tx, user string, p paymentInput) (receipt, error) {
	var accountID, limit, spent int64
	var frozen bool
	err := tx.QueryRow(ctx, `SELECT c.account_id,c.frozen,c.monthly_limit FROM cards c JOIN accounts a ON c.account_id=a.id
		WHERE c.id=$1 AND a.owner=$2 AND a.in_cents FOR UPDATE OF c`, p.CardID, user).Scan(&accountID, &frozen, &limit)
	if errors.Is(err, pgx.ErrNoRows) {
		return receipt{}, invalid("Card unavailable.")
	}
	if err != nil {
		return receipt{}, err
	}
	if frozen {
		return receipt{}, conflict("This card is frozen.")
	}
	// Read after taking the card lock so a simultaneous payment cannot race the limit check.
	err = tx.QueryRow(ctx, `SELECT (`+cardSpent+`) FROM cards c WHERE c.id=$1`, p.CardID).Scan(&spent)
	if err != nil {
		return receipt{}, err
	}
	if p.Amount > limit-spent {
		return receipt{}, conflict("Monthly card limit exceeded.")
	}
	if p.Category == "" {
		p.Category = "Payment"
	}
	if p.Description == "" {
		p.Description = "Card payment"
	}
	result, err := send(ctx, tx, user, transferInput{accountID, p.Recipient, p.Amount, p.Description, p.Category}, p.CardID, 0, "payment")
	result.Message = "Payment complete."
	return result, err
}
