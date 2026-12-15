package store

import (
	"context"
	"database/sql"
)

type Comments struct {
	CommentId int64  `json:"comment_id"`
	PostId    int64  `json:"post_id"`
	UserId    int64  `json:"user_id"`
	Content   string `json:"content"`
	CreatedAt string `json:"created_at"`
	Users     *User  `json:"user,omitempty"`
}

type CommentStore struct {
	db *sql.DB
}

func (s *CommentStore) GetPostById(ctx context.Context, postId int64) ([]Comments, error) {
	query := `
		SELECT c.comment_id ,c.post_id,c.user_id,c.content,c.created_at,users.username,users.user_id FROM comments c
		LEFT JOIN users ON users.user_id=c.user_id
		WHERE c.post_id=$1
		ORDER BY c.created_at DESC
	`
	rows, err := s.db.QueryContext(ctx, query, postId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	comments := []Comments{}
	for rows.Next() {
		var c Comments
		err := rows.Scan(&c.CommentId, &c.PostId, &c.UserId, &c.Content, &c.CreatedAt, &c.Users.Username, &c.Users.UserID)
		if err != nil {
			return nil, err
		}
		comments = append(comments, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return comments, nil

}

func (s *CommentStore) Create(ctx context.Context, comment *Comments) error {
	query := `
		INSERT INTO comments (post_id, user_id, content)
		VALUES ($1, $2, $3)
		RETURNING comment_id, created_at
	`

	ctx, cancel := context.WithTimeout(ctx, QueryTimeOutDuration)
	defer cancel()

	err := s.db.QueryRowContext(
		ctx,
		query,
		comment.PostId,
		comment.UserId,
		comment.Content,
	).Scan(
		&comment.CommentId,
		&comment.CreatedAt,
	)
	if err != nil {
		return err
	}

	return nil
}
