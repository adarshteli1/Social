package store

import (
	"context"
	"database/sql"
	"errors"

	"github.com/lib/pq"
)

var (
	ErrNotFound = errors.New("resouce not found")
)

type Post struct {
	PostID    int64      `json:"post_id"`
	Content   string     `json:"content"`
	Title     string     `json:"title"`
	UserId    int64      `json:"user_id"`
	Tags      []string   `json:"tags"`
	CreatedAt string     `json:"created_at"`
	UpdatedAt string     `json:"updated_at"`
	Comments  []Comments `json:"comments"`
}

type PostStore struct {
	db *sql.DB
}

func (s *PostStore) Create(ctx context.Context, post *Post) error {
	query := `	
		INSERT INTO posts(content,title,user_id,tags)
		VALUES($1,$2,$3,$4) RETURNING post_id,created_at,updated_at
	`
	err := s.db.QueryRowContext(
		ctx,
		query,
		post.Content,
		post.Title,
		post.UserId,
		pq.Array(post.Tags),
	).Scan(
		&post.PostID,
		&post.CreatedAt,
		&post.UpdatedAt,
	)
	if err != nil {
		return err
	}
	return nil

}

func (s *PostStore) GetPostById(ctx context.Context, postID int64) (*Post, error) {
	var post Post
	query := `
		SELECT post_id,content,title,user_id,tags,created_at,updated_at
		FROM posts  
		WHERE post_id=$1
	`

	err := s.db.QueryRowContext(
		ctx,
		query,
		postID,
	).Scan(
		&post.PostID,
		&post.Content,
		&post.Title,
		&post.UserId,
		pq.Array(&post.Tags),
		&post.CreatedAt,
		&post.UpdatedAt,
	)
	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return nil, ErrNotFound
		default:
			return nil, err
		}

	}

	return &post, nil
}

func (s *PostStore) Delete(ctx context.Context, postID int64) error {
	query := `
		DELETE FROM posts WHERE post_id=$1
	`
	res, err := s.db.ExecContext(ctx, query, postID)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *PostStore) Update(ctx context.Context, post *Post) error {
	query := `
		UPDATE posts
		SET title=$1 ,content=$2
		where post_id=$3
	`
	_, err := s.db.ExecContext(ctx, query, post.Title, post.Content, post.PostID)
	if err != nil {
		return err
	}
	return nil
}
