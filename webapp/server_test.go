package webapp

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
	db "github.com/techschool/simplebank/db/sqlc"
	"github.com/techschool/simplebank/gapi"
	"github.com/techschool/simplebank/util"
	mock "github.com/techschool/simplebank/worker/mock"
	"go.uber.org/mock/gomock"
)

func TestBrowserSession(t *testing.T) {
	if os.Getenv("DB_SOURCE") == "" {
		t.Skip("Use make test for database tests")
	}
	t.Setenv("OLLAMA_URL", "")
	config, err := util.LoadConfig("..")
	require.NoError(t, err)
	ctx := t.Context()
	pool, err := pgxpool.New(ctx, config.DBSource)
	require.NoError(t, err)
	defer pool.Close()
	store := db.NewStore(pool)
	tasks := mock.NewMockTaskDistributor(gomock.NewController(t))
	tasks.EXPECT().DistributeTaskSendVerifyEmail(gomock.Any(), gomock.Any(), gomock.Any()).Times(3)
	gateway, err := gapi.NewServer(config, store, tasks)
	require.NoError(t, err)
	mux := http.NewServeMux()
	Register(ctx, mux, pool, gateway, tasks, false)

	type fields = map[string]any
	call := func(session, route string, body fields, code int) *httptest.ResponseRecorder {
		t.Helper()
		b, err := json.Marshal(body)
		require.NoError(t, err)
		method := http.MethodPost
		if body == nil {
			method = http.MethodGet
		}
		req := httptest.NewRequest(method, "/v1/"+route, bytes.NewReader(b))
		req.Header.Set(sessionHeader, session)
		req.Header.Set("Idempotency-Key", uuid.NewString())
		res := httptest.NewRecorder()
		mux.ServeHTTP(res, req)
		require.Equal(t, code, res.Code, res.Body.String())
		require.NotContains(t, res.Body.String(), "hashed_password")
		return res
	}
	name := "web" + strings.ReplaceAll(uuid.NewString(), "-", "")
	email := name + "@example.test"
	call("", "bank", nil, 401)
	call("", "assistant", fields{}, 401)
	result := call("", "auth/register", fields{"username": name, "email": email, "full_name": "Taylor Mason", "password": "testing123"}, 200)
	token := result.Header().Get(sessionHeader)
	require.Len(t, token, 43)
	require.NotContains(t, result.Body.String(), token)
	var id int64
	require.NoError(t, pool.QueryRow(ctx, "SELECT id FROM accounts WHERE owner=$1 AND currency='USD' AND balance=0", name).Scan(&id))
	require.Contains(t, call(token, "bank", nil, 200).Body.String(), `"entries":[]`)
	call(token, "bank/deposit", fields{"account_id": id, "amount": 1250}, 200)
	ai := call(token, "assistant", fields{"question": "What's my balance?", "currency": "USD"}, 200)
	require.Contains(t, ai.Body.String(), "USD balance 12.50")
	require.Contains(t, ai.Body.String(), `"available":false`)
	call(token, "assistant", fields{"question": "Balance", "currency": "CAD"}, 400)
	call(token, "assistant", fields{"question": "Balance", "currency": "USD", "username": "somebody"}, 400)

	link := func(email string) fields {
		secret := uuid.NewString()
		v, err := store.CreateVerifyEmail(ctx, db.CreateVerifyEmailParams{Username: name, Email: email, SecretCode: secret})
		require.NoError(t, err)
		return fields{"email_id": v.ID, "secret_code": secret}
	}
	old := link(email)
	call(token, "auth/resend", fields{}, 200)
	current := link(email)
	call("", "auth/verify", old, 400)
	call("", "auth/verify", current, 200)
	call("", "auth/verify", current, 400)
	require.Contains(t, call(token, "me", nil, 200).Body.String(), `"is_email_verified":true`)
	stale := link(email)
	email = "new" + email
	changed := call(token, "auth/update", fields{"email": email, "full_name": "Alex Mason"}, 200)
	require.Contains(t, changed.Body.String(), `"is_email_verified":false`)
	call("", "auth/verify", stale, 400)
	call("", "auth/verify", link(email), 200)
	call(token, "auth/update", fields{"current_password": "wrong", "password": "changed123"}, 400)
	call(token, "auth/update", fields{"currency": "GBP"}, 400)
	rotated := call(token, "auth/update", fields{"current_password": "testing123", "password": "changed123"}, 200).Header().Get(sessionHeader)
	require.NotEqual(t, token, rotated)
	call(token, "me", nil, 401)
	call(rotated, "me", nil, 200)
	call(rotated, "auth/logout", fields{}, 200)
	call(rotated, "bank", nil, 401)
	call("", "auth/login", fields{"username": name, "password": "testing123"}, 401)
	next := call("", "auth/login", fields{"username": name, "password": "changed123"}, 200).Header().Get(sessionHeader)
	_, err = pool.Exec(ctx, "UPDATE web_sessions SET expires_at=now()+interval '5 seconds' WHERE username=$1", name)
	require.NoError(t, err)
	call(next, "me", nil, 200)
	var renewed bool
	require.NoError(t, pool.QueryRow(ctx, "SELECT expires_at>now()+interval '23 hours' FROM web_sessions WHERE username=$1", name).Scan(&renewed))
	require.True(t, renewed)
	_, err = pool.Exec(ctx, "UPDATE web_sessions SET expires_at=now() WHERE username=$1", name)
	require.NoError(t, err)
	call(next, "bank", nil, 401)
}
