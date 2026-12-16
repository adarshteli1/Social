package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"time"

	"github.com/lib/pq"
)

var (
	ErrDuplicateEmail    = errors.New("email already exists")
	ErrDuplicateUsername = errors.New("username already exists")
)

type User struct {
	UserID    int64    `json:"user_id"`
	Username  string   `json:"username"`
	Password  Password `json:"-"`
	Email     string   `json:"email"`
	CreatedAt string   `json:"created_at"`
	IsActive  bool     `json:"is_active"`
	RoleId    int64    `json:"role_id"`
	Role      Roles    `json:"role"`
}

type UserStorage struct {
	db *sql.DB
}

func (s *UserStorage) CreateAndInvite(ctx context.Context, user *User, token string, invitationeExpiry time.Duration) error {
	return withTx(s.db, ctx, func(tx *sql.Tx) error {
		if err := s.Create(ctx, tx, user); err != nil {
			return err
		}
		if err := s.createUserInvitation(ctx, tx, token, invitationeExpiry, user.UserID); err != nil {
			return err
		}
		return nil
	})
}

func (s *UserStorage) Create(ctx context.Context, tx *sql.Tx, user *User) error {
	query := `	
		INSERT INTO users(username,password,email,role_id)
		VALUES($1,$2,$3,(SELECT id from roles where name=$4)) RETURNING user_id,created_at	
	`
	role := user.Role.Name
	if role == "" {
		role = "user"
	}
	ctx, cancel := context.WithTimeout(ctx, QueryTimeOutDuration)
	defer cancel()
	err := tx.QueryRowContext(
		ctx,
		query,
		user.Username,
		user.Password.Hash,
		user.Email,
		role,
	).Scan(
		&user.UserID,
		&user.CreatedAt,
	)
	var pqErr *pq.Error

	if errors.As(err, &pqErr) {
		switch pqErr.Constraint {
		case "users_email_key":
			return ErrDuplicateEmail
		case "users_username_key":
			return ErrDuplicateUsername
		}
		return err
	}
	return nil
}

func (s *UserStorage) createUserInvitation(ctx context.Context, tx *sql.Tx, token string, expiry time.Duration, userId int64) error {
	query := `INSERT INTO user_invitations (token,user_id,expiry)	VALUES($1,$2,$3)`
	ctx, cancel := context.WithTimeout(ctx, QueryTimeOutDuration)
	defer cancel()

	_, err := tx.ExecContext(ctx, query, token, userId, time.Now().Add(expiry))
	if err != nil {
		return err
	}
	return nil
}

func (s *UserStorage) Activate(ctx context.Context, token string) error {
	return withTx(s.db, ctx, func(tx *sql.Tx) error {
		user, err := s.getUserFromInvitaion(ctx, tx, token)
		if err != nil {
			return err
		}

		user.IsActive = true
		if err := s.update(ctx, tx, user); err != nil {
			return err
		}
		if err := s.deleteUserInvitation(ctx, tx, user.UserID); err != nil {
			return err
		}
		return nil
	})
}

func (s *UserStorage) getUserFromInvitaion(ctx context.Context, tx *sql.Tx, token string) (*User, error) {
	query := `
		SELECT u.user_id,u.username,u.email,u.created_at,u.is_active
		from users u
		LEFT JOIN user_invitations ui ON u.user_id=ui.user_id
		where ui.token=$1 and ui.expiry>$2
	`
	ctx, cancel := context.WithTimeout(ctx, QueryTimeOutDuration)
	defer cancel()
	hash := sha256.Sum256([]byte(token))
	hashtoken := hex.EncodeToString(hash[:])
	user := &User{}
	err := tx.QueryRowContext(
		ctx,
		query,
		hashtoken,
		time.Now(),
	).Scan(
		&user.UserID,
		&user.Username,
		&user.Email,
		&user.CreatedAt,
		&user.IsActive,
	)
	if err != nil {
		switch err {
		case sql.ErrNoRows:
			return nil, ErrNotFound
		default:
			return nil, err
		}
	}
	return user, nil
}

func (s *UserStorage) update(ctx context.Context, tx *sql.Tx, user *User) error {
	query := `
		UPDATE users 
		SET username=$1,email=$2,is_active=$3
		where user_id=$4
	`
	ctx, cancel := context.WithTimeout(ctx, QueryTimeOutDuration)
	defer cancel()

	_, err := tx.ExecContext(
		ctx,
		query,
		user.Username,
		user.Email,
		user.IsActive,
		user.UserID,
	)
	if err != nil {
		return err
	}
	return nil
}

func (s *UserStorage) Delete(ctx context.Context, UserId int64) error {
	return withTx(s.db, ctx, func(tx *sql.Tx) error {
		if err := s.deleteUserInvitation(ctx, tx, UserId); err != nil {
			return err
		}

		if err := s.delete(ctx, tx, UserId); err != nil {
			return err
		}

		return nil
	})
}

func (s *UserStorage) delete(ctx context.Context, tx *sql.Tx, userId int64) error {
	query := `
		DELETE FROM users
		WHERE user_id=$1
	`
	ctx, cancel := context.WithTimeout(ctx, QueryTimeOutDuration)
	defer cancel()

	_, err := tx.ExecContext(ctx, query, userId)
	if err != nil {
		return err
	}
	return nil
}

func (s *UserStorage) deleteUserInvitation(ctx context.Context, tx *sql.Tx, userId int64) error {
	query := `DELETE FROM user_invitations where user_id=$1 `
	ctx, cancel := context.WithTimeout(ctx, QueryTimeOutDuration)
	defer cancel()

	_, err := tx.ExecContext(ctx, query, userId)
	if err != nil {
		return err
	}
	return nil
}

func (s *UserStorage) GetUserById(ctx context.Context, userId int64) (*User, error) {

	var user User

	query := `
		SELECT user_id,username,email,created_at,roles.*
		FROM users
		JOIN roles on (users.role_id=roles.id)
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
		&user.Role.Id,
		&user.Role.Name,
		&user.Role.Level,
		&user.Role.Description,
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

func (s *UserStorage) GetUserByEmail(ctx context.Context, email string) (*User, error) {
	var user User
	query := `
		SELECT user_id,username,email,password,created_at,is_active
		FROM users
		where email=$1 AND is_active=true
	`
	ctx, cancel := context.WithTimeout(ctx, QueryTimeOutDuration)
	defer cancel()
	err := s.db.QueryRowContext(
		ctx,
		query,
		email,
	).Scan(
		&user.UserID,
		&user.Username,
		&user.Email,
		&user.Password.Hash,
		&user.CreatedAt,
		&user.IsActive,
	)
	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return nil, ErrNotFound
		default:
			return nil, err
		}
	}
	if !user.IsActive {
		return nil, ErrUserNotActive
	}
	return &user, nil
}
