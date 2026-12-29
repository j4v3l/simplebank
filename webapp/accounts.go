package webapp

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/hibiken/asynq"
	"github.com/jackc/pgx/v5"
	db "github.com/techschool/simplebank/db/sqlc"
	"github.com/techschool/simplebank/pb"
	"github.com/techschool/simplebank/util"
	"github.com/techschool/simplebank/val"
	"github.com/techschool/simplebank/worker"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type profile struct {
	Username string    `json:"username"`
	FullName string    `json:"full_name"`
	Email    string    `json:"email"`
	Currency string    `json:"currency"`
	Demo     bool      `json:"is_demo"`
	Verified bool      `json:"is_email_verified"`
	Created  time.Time `json:"created_at"`
}

func (s server) profile(_ http.ResponseWriter, r *http.Request, name string) (any, error) {
	var p profile
	err := s.pool.QueryRow(r.Context(), `SELECT username,full_name,email,preferred_currency,is_demo,is_email_verified,created_at
        FROM users WHERE username=$1`, name).Scan(&p.Username, &p.FullName, &p.Email, &p.Currency, &p.Demo, &p.Verified, &p.Created)
	return p, err
}

func (s server) register(w http.ResponseWriter, r *http.Request) (any, error) {
	var input pb.CreateUserRequest
	if err := decode(r, &input); err != nil {
		return nil, err
	}
	input.FullName = strings.TrimSpace(input.FullName)
	input.Email = strings.TrimSpace(input.Email)
	if val.ValidateUsername(input.Username) != nil {
		return nil, invalid("Use 3–100 lowercase letters, digits or underscores for your username.")
	}
	if val.ValidateFullName(input.FullName) != nil {
		return nil, invalid("Enter your name using 3–100 letters and spaces.")
	}
	if val.ValidateEmail(input.Email) != nil {
		return nil, invalid("Enter a valid email address.")
	}
	if err := val.ValidatePassword(input.Password); err != nil {
		return nil, invalid("Use a password of 6–72 bytes.")
	}
	_, err := s.gateway.CreateUser(r.Context(), &input)
	if status.Code(err) == codes.AlreadyExists {
		return nil, problem{409, "This username or email is already registered."}
	}
	if err != nil {
		return nil, err
	}
	return s.authenticate(w, r, input.Username, input.Password)
}

func (s server) authenticate(w http.ResponseWriter, r *http.Request, username, password string) (any, error) {
	var hash string
	err := s.pool.QueryRow(r.Context(), "SELECT hashed_password FROM users WHERE username=$1 AND NOT is_demo", username).Scan(&hash)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	if err != nil || util.CheckPassword(password, hash) != nil {
		return nil, problem{401, "Invalid username or password."}
	}
	return s.issue(w, r, username, hash)
}

func (s server) login(w http.ResponseWriter, r *http.Request) (any, error) {
	var input pb.LoginUserRequest
	if err := decode(r, &input); err != nil {
		return nil, err
	}
	return s.authenticate(w, r, input.Username, input.Password)
}

func (s server) demo(w http.ResponseWriter, r *http.Request) (any, error) {
	var hash string
	err := s.pool.QueryRow(r.Context(), "SELECT hashed_password FROM users WHERE username='showcase' AND is_demo").Scan(&hash)
	if err != nil {
		return nil, problem{503, "The demo account is unavailable."}
	}
	return s.issue(w, r, "showcase", hash)
}

func (s server) verify(_ http.ResponseWriter, r *http.Request) (any, error) {
	var input pb.VerifyEmailRequest
	if err := decode(r, &input); err != nil {
		return nil, err
	}
	if _, err := s.gateway.VerifyEmail(r.Context(), &input); err != nil {
		return nil, invalid("This verification link is invalid or expired. Request another in Settings.")
	}
	return message{"Your email address is verified."}, nil
}

func (s server) resend(_ http.ResponseWriter, r *http.Request, name string) (any, error) {
	var verified bool
	if err := s.pool.QueryRow(r.Context(), "SELECT is_email_verified OR is_demo FROM users WHERE username=$1", name).Scan(&verified); err != nil {
		return nil, err
	}
	if verified {
		return nil, invalid("This email is already verified.")
	}
	err := s.tasks.DistributeTaskSendVerifyEmail(r.Context(), &worker.PayloadSendVerifyEmail{Username: name},
		asynq.MaxRetry(5), asynq.Queue(worker.QueueCritical))
	return message{"A verification link is on its way."}, err
}

type changes struct {
	FullName *string `json:"full_name"`
	Email    *string `json:"email"`
	Currency *string `json:"currency"`
	Current  string  `json:"current_password"`
	Password *string `json:"password"`
}

func (s server) update(w http.ResponseWriter, r *http.Request, name string) (any, error) {
	var input changes
	if err := decode(r, &input); err != nil {
		return nil, err
	}
	ctx := r.Context()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	var demo bool
	var hash, email string
	err = tx.QueryRow(ctx, "SELECT is_demo,hashed_password,email FROM users WHERE username=$1 FOR UPDATE", name).Scan(&demo, &hash, &email)
	if err != nil {
		return nil, err
	}
	if demo && (input.Password != nil || input.Email != nil || input.FullName != nil) {
		return nil, problem{403, "Demo profile details cannot be changed."}
	}
	if input.Currency != nil {
		var exists bool
		err = tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM accounts WHERE owner=$1 AND in_cents AND currency=$2)", name, *input.Currency).Scan(&exists)
		if err != nil {
			return nil, err
		}
		if !exists {
			return nil, invalid("Select a currency with an open wallet.")
		}
	}
	if input.FullName != nil && val.ValidateFullName(strings.TrimSpace(*input.FullName)) != nil {
		return nil, invalid("Enter your name using 3–100 letters and spaces.")
	}
	if input.Email != nil && val.ValidateEmail(*input.Email) != nil {
		return nil, invalid("Enter a valid email address.")
	}
	if input.Password != nil {
		if util.CheckPassword(input.Current, hash) != nil {
			return nil, invalid("The current password is incorrect.")
		}
		if val.ValidatePassword(*input.Password) != nil {
			return nil, invalid("Use a password of 6–72 bytes.")
		}
		hash, err = util.HashPassword(*input.Password)
		if err != nil {
			return nil, err
		}
	}
	_, err = tx.Exec(ctx, `UPDATE users SET full_name=coalesce(trim($1),full_name), email=coalesce($2,email),
        preferred_currency=coalesce($3,preferred_currency), hashed_password=$4::varchar,
        password_changed_at=CASE WHEN hashed_password<>$4::varchar THEN now() ELSE password_changed_at END WHERE username=$5`,
		input.FullName, input.Email, input.Currency, hash, name)
	if db.ErrorCode(err) == db.UniqueViolation {
		return nil, problem{409, "This email is already registered."}
	}
	if err != nil {
		return nil, err
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	if input.Email != nil && *input.Email != email {
		if _, err = s.resend(w, r, name); err != nil {
			return nil, problem{503, "Address saved. Please resend the verification link from Settings."}
		}
	}
	if input.Password != nil {
		return s.issue(w, r, name, hash)
	}
	return s.profile(w, r, name)
}
