package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

var (
	ErrDuplicateEmail    = errors.New("Email already exits")
	ErrDuplicateUsername = errors.New("Username already exists")
)

type User struct {
	UserID    int64    `json:"user_id"`
	Username  string   `json:"username"`
	Password  password `json:"-"`
	Email     string   `json:"email"`
	CreatedAt string   `json:"created_at"`
}

type UserStorage struct {
	db *sql.DB
}

func (s *UserStorage) Create(ctx context.Context, tx *sql.Tx, user *User) error {
	query := `	
		INSERT INTO users(username,password,email)
		VALUES($1,$2,$3) RETURNING user_id,created_at	
	`
	ctx, cancel := context.WithTimeout(ctx, QueryTimeOutDuration)
	defer cancel()
	err := s.db.QueryRowContext(
		ctx,
		query,
		user.Username,
		user.Password,
		user.Email,
	).Scan(
		&user.UserID,
		&user.CreatedAt,
	)
	if err != nil {
		switch {
		case err.Error() == `pq:duplicate key value violates unique constraints "users_email_key"`:
			return ErrDuplicateEmail
		case err.Error() == `pq:duplicate key value violates unique constraints "users_username_key"`:
			return ErrDuplicateUsername
		}
	}
	return nil
}

func (s *UserStorage) GetUserById(ctx context.Context, userId int64) (*User, error) {

	var user User

	query := `
		SELECT user_id,username,email,created_at
		FROM users
		where user_id=$1
	`
	ctx, cancel := context.WithTimeout(ctx, QueryTimeOutDuration)
	defer cancel()

	err := s.db.QueryRowContext(
		ctx,
		query,
		userId,
	).Scan(
		&user.UserID,
		&user.Username,
		&user.Email,
		&user.CreatedAt,
	)
	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return nil, ErrNotFound
		default:
			return nil, err
		}
	}
	return &user, nil
}

func (s *UserStorage) CreateAndInvite(ctx context.Context, user *User, token string, invitationeExpiry time.Duration) error {
	return withTx(s.db, ctx, func(tx *sql.Tx) error {
		if err := s.Create(ctx, tx, user); err != nil {
			return err
		}
		if err := s.createUserInvitation(ctx, tx, invitationeExpiry, user.UserID); err != nil {
			return err
		}
		return nil
	})
}

func (s *UserStorage) createUserInvitation(ctx context.Context, tx *sql.Tx, expiry time.Duration, userId int64) error {
	query := `INSERT INTO user_invitations (token,user_id,expiry)	VALUES($1,$2,$3)`
	ctx, cancel := context.WithTimeout(ctx, QueryTimeOutDuration)
	defer cancel()

	_, err := tx.ExecContext(ctx, query, userId, time.Now().Add(expiry))
	if err != nil {
		return err
	}
	return nil
}
