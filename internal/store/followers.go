package store

import (
	"context"
	"database/sql"

	"github.com/lib/pq"
)

type Follower struct {
	FollowedTargetId int64  `json:"user_id"`
	FollowerId       int64  `json:"follower_id"`
	CreatedAt        string `json:"created_at"`
}

type Followerstore struct {
	db *sql.DB
}

func (s *Followerstore) Follow(ctx context.Context, FollowerId, FollowedTargetId int64) error {
	query := `
		INSERT INTO followers (user_id,follower_id)values($1,$2)
	`
	ctx, cancel := context.WithTimeout(ctx, QueryTimeOutDuration)
	defer cancel()
	_, err := s.db.ExecContext(ctx, query, FollowedTargetId, FollowerId)
	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok && pqErr.Code == "23505" {
			return ErrConflictFollow
		}
		return err
	}
	return nil
}

func (s *Followerstore) UnFollow(ctx context.Context, FollowerId, FollowedTargetId int64) error {
	query := `
		DELETE FROM followers 
		where follower_id=$1 and user_id=$2
	`
	ctx, cancel := context.WithTimeout(ctx, QueryTimeOutDuration)
	defer cancel()

	result, err := s.db.ExecContext(ctx, query, FollowerId, FollowedTargetId)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return ErrNotFound
	}

	return nil
}
