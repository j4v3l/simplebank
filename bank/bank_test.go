package bank

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
)

type fixture struct {
	t   *testing.T
	mux *http.ServeMux
	db  *pgxpool.Pool
}

// A disposable schema isolates demo data, exchange snapshots and old accounts
// from other packages and from any pre-existing users in the test database.
func newFixture(t *testing.T) fixture {
	url := os.Getenv("DB_SOURCE")
	if url == "" {
		t.Skip("Set DB_SOURCE or run make test for PostgreSQL integration tests.")
	}
	ctx := t.Context()
	cfg, err := pgxpool.ParseConfig(url)
	require.NoError(t, err)
	schema := "bank_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	_, err = pool.Exec(ctx, "CREATE SCHEMA "+schema)
	require.NoError(t, err)
	t.Cleanup(func() {
		_, err := pool.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE")
		require.NoError(t, err)
	})
	files, err := filepath.Glob("../db/migration/*.up.sql")
	require.NoError(t, err)
	for _, file := range files {
		if strings.HasPrefix(filepath.Base(file), "000006_") {
			_, err = pool.Exec(ctx, `INSERT INTO users(username,full_name,email,hashed_password) VALUES
				('older','Legacy Account','older@example.test','!'),('alice','Alice Lee','alice@example.test','!'),('bobby','Bob Fox','bob@example.test','!');
				INSERT INTO accounts(owner,currency,balance) VALUES ('older','USD',777)`)
			require.NoError(t, err)
		}
		sql, err := os.ReadFile(file)
		require.NoError(t, err)
		_, err = pool.Exec(ctx, string(sql))
		require.NoError(t, err)
	}
	mux := http.NewServeMux()
	Register(mux, pool, func(r *http.Request) (string, error) { return r.Header.Get("X-User"), nil })
	return fixture{t, mux, pool}
}

func (f fixture) call(user, action string, body any, key string) *httptest.ResponseRecorder {
	raw, err := json.Marshal(body)
	if err != nil {
		panic(err)
	}
	method := "POST"
	if action == "" {
		method = "GET"
	}
	r := httptest.NewRequest(method, "/v1/bank"+action, bytes.NewReader(raw))
	r.Header.Set("Idempotency-Key", key)
	r.Header.Set("X-User", user)
	w := httptest.NewRecorder()
	f.mux.ServeHTTP(w, r)
	return w
}
func (f fixture) state(user string) snapshot {
	f.t.Helper()
	w := f.call(user, "", nil, "")
	require.Equal(f.t, 200, w.Code, w.Body.String())
	var b snapshot
	require.NoError(f.t, json.Unmarshal(w.Body.Bytes(), &b))
	return b
}
func (f fixture) post(user, action string, body any, code int) receipt {
	f.t.Helper()
	w := f.call(user, action, body, uuid.NewString())
	require.Equal(f.t, code, w.Code, w.Body.String())
	var result receipt
	require.NoError(f.t, json.Unmarshal(w.Body.Bytes(), &result))
	return result
}

func TestDemoAndLegacy(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	require.Equal(t, 401, f.call("", "", nil, "").Code)
	require.Empty(t, f.state("older").Accounts)
	var balance int64
	require.NoError(t, f.db.QueryRow(ctx, "SELECT balance FROM accounts WHERE owner='older' AND NOT in_cents").Scan(&balance))
	require.EqualValues(t, 777, balance)

	require.NoError(t, Seed(ctx, f.db))
	b := f.state("showcase")
	require.Len(t, b.Accounts, 4)
	require.EqualValues(t, 2067000, b.Accounts[0].Balance)
	require.Len(t, b.Cards, 3)
	require.Len(t, b.Invoices, 5)
	months := map[string]bool{}
	totals := map[int64]int64{}
	for _, e := range b.Entries {
		require.Equal(t, time.UTC, e.CreatedAt.Location())
		months[e.CreatedAt.UTC().Format("2006-01")] = true
		totals[e.AccountID] += e.Amount
	}
	require.Len(t, months, 12)
	for _, a := range b.Accounts {
		require.Equal(t, a.Balance, totals[a.ID])
	}
	require.NoError(t, Seed(ctx, f.db))
	require.Equal(t, b, f.state("showcase"))

	empty := f.state("alice")
	require.NotNil(t, empty.Entries)
	require.Empty(t, empty.Entries)
	require.EqualValues(t, 0, empty.Accounts[0].Balance)
	for user, recipient := range map[string]string{"showcase": "alice", "alice": "showcase"} {
		account := f.state(user).Accounts[0]
		f.post(user, "/transfer", transferInput{AccountID: account.ID, Recipient: recipient, Amount: 100}, 400)
		for _, kind := range []string{"invoice", "request"} {
			f.post(user, "/invoice", invoiceInput{Kind: kind, Recipient: recipient, Currency: "USD", Amount: 100, Description: "Test"}, 400)
		}
	}
	require.Equal(t, empty, f.state("alice"))
	require.Equal(t, b, f.state("showcase"))
}

func TestSeedDoesNotClaimExistingUser(t *testing.T) {
	f := newFixture(t)
	_, err := f.db.Exec(t.Context(), `INSERT INTO users(username,full_name,email,hashed_password)
		VALUES ('jordan','Jordan','jordan@example.test','unchanged')`)
	require.NoError(t, err)
	require.NoError(t, Seed(t.Context(), f.db))
	var count int
	require.NoError(t, f.db.QueryRow(t.Context(), `SELECT count(*) FROM users WHERE is_demo`).Scan(&count))
	require.Zero(t, count)
	var hash string
	require.NoError(t, f.db.QueryRow(t.Context(), `SELECT hashed_password FROM users WHERE username='jordan'`).Scan(&hash))
	require.Equal(t, "unchanged", hash)
}

func TestTransfers(t *testing.T) {
	f := newFixture(t)
	a := f.state("alice").Accounts[0].ID
	b := f.state("bobby").Accounts[0].ID
	f.post("bobby", "/deposit", depositInput{a, 500}, 400)
	f.post("alice", "/deposit", depositInput{a, -500}, 400)
	require.Equal(t, 400, f.call("alice", "/deposit", depositInput{a, 500}, "").Code)
	f.post("alice", "/deposit", depositInput{a, 10000}, 200)
	input := transferInput{AccountID: a, Recipient: "bobby", Amount: 1250}
	key := uuid.NewString()
	ch := make(chan *httptest.ResponseRecorder, 10)
	for range 10 {
		go func() { ch <- f.call("alice", "/transfer", input, key) }()
	}
	var original string
	for i := range 10 {
		w := <-ch
		require.Equal(t, 200, w.Code, w.Body.String())
		if i == 0 {
			original = w.Body.String()
		}
		require.Equal(t, original, w.Body.String())
	}
	before := f.state("alice")
	require.EqualValues(t, 8750, before.Accounts[0].Balance)
	require.EqualValues(t, -1250, before.Entries[0].Amount)
	require.EqualValues(t, 1250, f.state("bobby").Accounts[0].Balance)
	input.Amount = 20000
	require.Equal(t, 409, f.call("alice", "/transfer", input, key).Code)
	f.post("alice", "/transfer", input, 409)
	f.post("alice", "/transfer", transferInput{AccountID: a, Recipient: "alice", Amount: 1}, 400)
	f.post("bobby", "/transfer", transferInput{AccountID: a, Recipient: "alice", Amount: 1}, 400)
	require.Equal(t, before, f.state("alice"))
	c := f.post("alice", "/account", accountInput{"GBP"}, 200)
	f.post("alice", "/transfer", transferInput{AccountID: c.ID, Recipient: "bobby", Amount: 1}, 400)

	for range 5 {
		go func() {
			ch <- f.call("alice", "/transfer", transferInput{AccountID: a, Recipient: "bobby", Amount: 50}, uuid.NewString())
		}()
		go func() {
			ch <- f.call("bobby", "/transfer", transferInput{AccountID: b, Recipient: "alice", Amount: 50}, uuid.NewString())
		}()
	}
	for range 10 {
		w := <-ch
		require.Equal(t, 200, w.Code, w.Body.String())
	}
	require.EqualValues(t, 8750, f.state("alice").Accounts[0].Balance)
	var successes int
	for range 10 {
		go func() {
			ch <- f.call("alice", "/transfer", transferInput{AccountID: a, Recipient: "bobby", Amount: 5000}, uuid.NewString())
		}()
	}
	for range 10 {
		w := <-ch
		if w.Code == 200 {
			successes++
		} else {
			require.Equal(t, 409, w.Code, w.Body.String())
		}
	}
	require.Equal(t, 1, successes)
	require.EqualValues(t, 3750, f.state("alice").Accounts[0].Balance)
	require.EqualValues(t, 6250, f.state("bobby").Accounts[0].Balance)
}

func TestCardsAndInvoices(t *testing.T) {
	f := newFixture(t)
	a := f.state("alice").Accounts[0].ID
	f.state("bobby")
	f.post("alice", "/deposit", depositInput{a, 5000}, 200)
	card := f.post("alice", "/card", issueCardInput{a, 2000}, 200)
	frozen := true
	update := updateCardInput{card.ID, 2000, &frozen}
	f.post("bobby", "/card/update", update, 400)
	f.post("alice", "/card/update", update, 200)
	p := paymentInput{CardID: card.ID, Recipient: "bobby", Amount: 1200}
	f.post("alice", "/payment", p, 409)
	frozen = false
	f.post("alice", "/card/update", update, 200)
	ch := make(chan int, 2)
	for range 2 {
		go func() { ch <- f.call("alice", "/payment", p, uuid.NewString()).Code }()
	}
	require.ElementsMatch(t, []int{200, 409}, []int{<-ch, <-ch})
	require.EqualValues(t, 1200, f.state("alice").Cards[0].Spent)
	f.post("alice", "/payment", p, 409)
	for _, kind := range []string{"invoice", "request"} {
		inv := f.post("bobby", "/invoice", invoiceInput{kind, "alice", 1100, "USD", "Lunch", time.Now().UTC().AddDate(0, 0, 1).Format(time.DateOnly)}, 200)
		require.Equal(t, "pending", f.state("alice").Invoices[0].Status)
		f.post("bobby", "/pay", payInput{inv.ID}, 409)
		for range 2 {
			go func() { ch <- f.call("alice", "/pay", payInput{inv.ID}, uuid.NewString()).Code }()
		}
		require.ElementsMatch(t, []int{200, 409}, []int{<-ch, <-ch})
		f.post("alice", "/pay", payInput{inv.ID}, 409)
		require.Equal(t, "paid", f.state("bobby").Invoices[0].Status)
	}
	inv := f.post("bobby", "/invoice", invoiceInput{"invoice", "alice", 1700, "USD", "Dinner", ""}, 200)
	f.post("alice", "/pay", payInput{inv.ID}, 409)
	require.Equal(t, "pending", f.state("alice").Invoices[0].Status)
	require.EqualValues(t, 1600, f.state("alice").Accounts[0].Balance)
	require.EqualValues(t, 3400, f.state("bobby").Accounts[0].Balance)
}

func TestExchange(t *testing.T) {
	f := newFixture(t)
	a := f.state("alice").Accounts[0].ID
	b := f.post("alice", "/account", accountInput{"GBP"}, 200).ID
	input := quoteInput{a, b, 101}
	t.Setenv("FRANKFURTER_URL", "off")
	f.post("alice", "/rates", nil, 503)
	require.Nil(t, f.state("alice").Rates)
	f.post("alice", "/quote", input, 503)
	f.post("alice", "/deposit", depositInput{a, 1000}, 200)
	feed := func(gbp string) string {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, `[{"date":"2025-01-05","base":"EUR","quote":"CAD","rate":1.5},{"date":"2025-01-05","base":"EUR","quote":"USD","rate":1.2},{"date":"2025-01-05","base":"EUR","quote":"GBP","rate":%s}]`, gbp)
		}))
		t.Cleanup(server.Close)
		return server.URL
	}
	url := feed("0.6")
	t.Setenv("FRANKFURTER_URL", url)
	f.post("alice", "/rates", nil, 200)
	f.post("alice", "/quote", quoteInput{a, a, 101}, 400)
	f.post("bobby", "/quote", input, 400)
	q := f.post("alice", "/quote", input, 200)
	require.EqualValues(t, 51, q.Received)
	require.False(t, q.Cached)
	t.Setenv("FRANKFURTER_URL", feed("0"))
	f.post("alice", "/rates", nil, 503)
	require.True(t, f.state("alice").Rates.Cached)
	exchange := exchangeInput{input, q.Rate, q.Received, q.Date}
	key := uuid.NewString()
	w := f.call("alice", "/exchange", exchange, key)
	require.Equal(t, 200, w.Code, w.Body.String())
	require.Equal(t, w.Body.String(), f.call("alice", "/exchange", exchange, key).Body.String())
	t.Setenv("FRANKFURTER_URL", feed("0.48"))
	f.post("alice", "/rates", nil, 200)
	f.post("alice", "/quote", quoteInput{a, b, 1}, 400)
	f.post("alice", "/exchange", exchange, 409)
	require.Equal(t, w.Body.String(), f.call("alice", "/exchange", exchange, key).Body.String())
	s := f.state("alice")
	require.False(t, s.Rates.Cached)
	require.EqualValues(t, 899, s.Accounts[0].Balance)
	require.EqualValues(t, 51, s.Accounts[1].Balance)
	require.Equal(t, "exchange", s.Entries[0].Kind)
}
