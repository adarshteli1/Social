package store

import (
	"context"
	"database/sql"
	"errors"

	"github.com/lib/pq"
)

type Post struct {
	PostID    int64      `json:"post_id"`
	Content   string     `json:"content"`
	Title     string     `json:"title"`
	UserId    int64      `json:"user_id"`
	Tags      []string   `json:"tags"`
	Version   int        `json:"version"`
	CreatedAt string     `json:"created_at"`
	UpdatedAt string     `json:"updated_at"`
	Comments  []Comments `json:"comments"`
	User      *User      `json:"user,omitempty"`
}

type PostStore struct {
	db *sql.DB
}

type PostWithMetadata struct {
	Post         Post
	CommentCount int `json:"comment_count"`
}

func (s *PostStore) GetUserFeed(ctx context.Context, user_id int64, fq PaginatedFeedQuery) ([]PostWithMetadata, error) {
	query := `
		SELECT
            p.post_id,
            p.content,
            p.title,
            p.user_id,
            p.tags,
            p.created_at,
            p.version,
            u.username,
            COUNT(DISTINCT c.comment_id) AS comments_count
        FROM posts p
        LEFT JOIN comments c ON c.post_id = p.post_id
        LEFT JOIN users u ON p.user_id = u.user_id
        WHERE
            (
                p.user_id = $1
                OR EXISTS (
                    SELECT 1
                    FROM followers f
                    WHERE f.follower_id = $1
                      AND f.user_id = p.user_id
                )
            )
            AND (p.title ILIKE '%' || $4 || '%' OR p.content ILIKE '%' || $4 || '%')
            AND ($5::varchar[] IS NULL OR cardinality($5::varchar[]) = 0 OR p.tags @> $5)
          	AND (NULLIF($6, '') IS NULL OR p.created_at >= NULLIF($6, '')::timestamp)
			AND (NULLIF($7, '') IS NULL OR p.created_at <= NULLIF($7, '')::timestamp)
        GROUP BY p.post_id, u.username
        ORDER BY p.created_at desc
        LIMIT $2 OFFSET $3;
	`
	ctx, cancel := context.WithTimeout(ctx, QueryTimeOutDuration)
	defer cancel()
	rows, err := s.db.QueryContext(ctx, query, user_id, fq.Limit, fq.Offset, fq.Search, pq.Array(fq.Tags), fq.Since, fq.Until)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// var feed []PostWithMetadata  if a user has no posts in their feed yet, the API returns null
	feed := []PostWithMetadata{} //   if a user has no posts in their feed yet, the API returns []
	for rows.Next() {
		var post PostWithMetadata
		post.Post.User = &User{}
		err := rows.Scan(
			&post.Post.PostID,
			&post.Post.Content,
			&post.Post.Title,
			&post.Post.UserId,
			pq.Array(&post.Post.Tags),
			&post.Post.CreatedAt,
			&post.Post.Version,
			&post.Post.User.Username,
			&post.CommentCount,
		)
		if err != nil {
			return nil, err
		}
		feed = append(feed, post)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return feed, nil

}

func (s *PostStore) Create(ctx context.Context, post *Post) error {
	query := `	
		INSERT INTO posts(content,title,user_id,tags)
		VALUES($1,$2,$3,$4) RETURNING post_id,created_at,updated_at,version
	`
	ctx, cancel := context.WithTimeout(ctx, QueryTimeOutDuration)
	defer cancel()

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
		&post.Version,
	)
	if err != nil {
		return err
	}
	return nil

}

func (s *PostStore) GetPostById(ctx context.Context, postID int64) (*Post, error) {
	var post Post
	query := `
		SELECT post_id,content,title,user_id,tags,version,created_at,updated_at
		FROM posts  
		WHERE post_id=$1
	`

	ctx, cancel := context.WithTimeout(ctx, QueryTimeOutDuration)
	defer cancel()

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
		&post.Version,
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
	ctx, cancel := context.WithTimeout(ctx, QueryTimeOutDuration)
	defer cancel()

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
		SET title=$1 ,content=$2,version=version+1,updated_at=NOW()
		where post_id=$3 AND version=$4
		RETURNING version
	`
	ctx, cancel := context.WithTimeout(ctx, QueryTimeOutDuration)
	defer cancel()

	err := s.db.QueryRowContext(ctx,
		query,
		post.Title,
		post.Content,
		post.PostID,
		post.Version,
	).Scan(&post.Version)
	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return ErrEditConflict
		default:
			return err
		}
	}
	return nil
}
