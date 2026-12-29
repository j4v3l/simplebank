package bank

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog/log"
)

// Seed creates the complete showroom in one transaction. A conflicting name or
// address cancels the whole seed, never converting a personal customer to demo.
func Seed(ctx context.Context, pool *pgxpool.Pool) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, "SELECT pg_advisory_xact_lock(906183)"); err != nil {
		return err
	}
	var exists bool
	if err = tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM users WHERE username='showcase' AND is_demo)").Scan(&exists); err != nil {
		return err
	}
	if exists {
		return nil
	}
	now := time.Now().UTC()
	first := time.Date(now.Year(), now.Month()-11, 1, 0, 0, 0, 0, time.UTC)
	tag, err := tx.Exec(ctx, `INSERT INTO users(username,full_name,email,hashed_password,is_email_verified,is_demo,created_at)
		SELECT username,full_name,username||'@demo.simplebank.test','!',true,true,$1 FROM (VALUES
			('showcase','Alex Morgan'),('studio','North Studio'),('jordan','Jordan Allen'),('taylor','Taylor Green')
		) AS people(username,full_name) ON CONFLICT DO NOTHING`, first)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 4 {
		log.Warn().Msg("demo disabled because a demo username or address is already in use")
		return nil
	}
	wallets := map[string]int64{}
	for _, owner := range []string{"showcase", "studio", "jordan", "taylor"} {
		for i, code := range []string{"USD", "EUR", "GBP", "CAD"} {
			amount := int64(12_000_000)
			if owner == "showcase" {
				amount = []int64{171370, 384965, 241850, 79225}[i]
			}
			var id int64
			err = tx.QueryRow(ctx, `INSERT INTO accounts(owner,currency,balance,created_at) VALUES ($1,$2,$3,$4)
				RETURNING id`, owner, code, amount, first).Scan(&id)
			if err != nil {
				return err
			}
			wallets[owner+code] = id
			_, err = tx.Exec(ctx, `INSERT INTO entries(account_id,amount,kind,category,description,created_at)
				VALUES ($1,$2,'deposit','Income','Opening deposit',$3)`, id, amount, first)
			if err != nil {
				return err
			}
		}
	}
	var primary int64
	err = tx.QueryRow(ctx, `INSERT INTO cards(account_id,last_four,monthly_limit,created_at) VALUES ($1,'4829',550000,$2) RETURNING id`, wallets["showcaseUSD"], first).Scan(&primary)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO cards(account_id,last_four,monthly_limit,created_at)
		VALUES ($1,'7351',250000,$3), ($2,'1084',150000,$3)`, wallets["showcaseUSD"], wallets["showcaseEUR"], first)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO invoices(issuer,payer,kind,currency,amount,description,due_date,created_at) VALUES
		('studio','showcase','invoice','USD',48000,'Studio rental',current_date+4,now()-interval '2 days'),
		('showcase','taylor','invoice','EUR',33500,'Consulting',current_date+10,now()-interval '1 day'),
		('showcase','studio','request','USD',8150,'Printing costs',NULL,now()-interval '3 days'),
		('jordan','showcase','request','USD',7250,'Dinner share',NULL,now()-interval '6 hours')`)
	if err != nil {
		return err
	}
	var paidID int64
	err = tx.QueryRow(ctx, `INSERT INTO invoices(issuer,payer,kind,currency,amount,description,due_date,created_at,paid_at)
		VALUES ('showcase','jordan','invoice','USD',182000,'Brand design',current_date+2,now()-interval '14 days',now())
		RETURNING id`).Scan(&paidID)
	if err != nil {
		return err
	}

	for month, pay := range []int64{565000, 638000, 490000, 650000, 705000, 592000, 692000, 570000, 683000, 625000, 620000, 520000} {
		start := first.AddDate(0, month, 0)
		end := start.AddDate(0, 1, 0)
		if end.After(now) {
			end = now
		}
		i := int64(month)
		events := []struct {
			other, kind, category, description string
			amount                             int64
		}{
			{"studio", "transfer", "Income", "Studio payroll", pay},
			{"taylor", "transfer", "Housing", "Apartment rent", -179000},
			{"studio", "payment", "Software", "Creative suite", -18995},
			{"jordan", "payment", "Food", "Fresh Market", -(58950 + i*1725)},
			{"taylor", "payment", "Travel", "Rail pass", -(29750 + i%5*27900)},
			{"jordan", "payment", "Shopping", "Home & living", -(60490 + i%4*27300)},
			{"studio", "payment", "Entertainment", "Theater tickets", -(16800 + i%3*6450)},
		}
		for n, event := range events {
			created := start.Add(end.Sub(start) * time.Duration(n+1) / 8)
			move := posting{
				from: wallets["showcaseUSD"], to: wallets[event.other+"USD"], sender: "showcase", recipient: event.other,
				kind: event.kind, category: event.category, description: event.description,
				debit: -event.amount, credit: -event.amount, createdAt: &created,
			}
			if event.amount > 0 {
				move.from, move.to = move.to, move.from
				move.sender, move.recipient = move.recipient, move.sender
				move.debit, move.credit = event.amount, event.amount
			}
			if event.kind == "payment" {
				move.cardID = primary
			}
			if _, err = move.post(ctx, tx); err != nil {
				return err
			}
		}
	}
	last := posting{from: wallets["jordanUSD"], to: wallets["showcaseUSD"], sender: "jordan", recipient: "showcase",
		debit: 182000, credit: 182000, kind: "invoice", category: "Income", description: "Brand design", invoiceID: paidID, createdAt: &now}
	if _, err = last.post(ctx, tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
