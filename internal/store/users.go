package store

import (
	"context"
	"database/sql"
	"errors"
)

type User struct {
	UserID    int64  `json:"user_id"`
	Username  string `json:"username"`
	Password  string `json:"-"`
	Email     string `json:"email"`
	CreatedAt string `json:"created_at"`
}

type UserStorage struct {
	db *sql.DB
}


func (s *UserStorage) Create(ctx context.Context, user *User) error {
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
		return err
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
