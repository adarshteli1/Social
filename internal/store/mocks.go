package store

import (
	"context"
	"database/sql"
	"time"

	"github.com/stretchr/testify/mock"
)

func NewMockStore() Storage {
	return Storage{
		Users:    &MockUserStore{},
		Posts:    &MockPostStore{},
		Comments: &MockCommentStore{},
	}
}

type MockUserStore struct {
	mock.Mock
}
type MockPostStore struct{}
type MockCommentStore struct{}

func (s *MockCommentStore) Create(ctx context.Context, comment *Comments) error {
	return nil
}

func (s *MockCommentStore) GetPostById(ctx context.Context, postID int64) ([]Comments, error) {
	return []Comments{}, nil
}
func (s *MockUserStore) CreateAndInvite(ctx context.Context, user *User, token string, invitationeExpiry time.Duration) error {
	return nil
}

func (s *MockUserStore) Create(ctx context.Context, tx *sql.Tx, user *User) error {
	return nil

}

func (s *MockUserStore) Activate(ctx context.Context, token string) error {
	return nil

}

func (s *MockUserStore) Delete(ctx context.Context, UserId int64) error {
	return nil

}

func (s *MockUserStore) GetUserById(ctx context.Context, userId int64) (*User, error) {
	args := s.Called(userId)
	return nil, args.Error(1)

}

func (s *MockUserStore) GetUserByEmail(ctx context.Context, email string) (*User, error) {
	return nil, nil

}

func (s *MockPostStore) GetUserFeed(ctx context.Context, user_id int64, fq PaginatedFeedQuery) ([]PostWithMetadata, error) {
	return nil, nil
}
func (s *MockPostStore) Create(ctx context.Context, post *Post) error { return nil }

func (s *MockPostStore) GetPostById(ctx context.Context, postID int64) (*Post, error) {
	return &Post{}, nil
}

func (s *MockPostStore) Delete(ctx context.Context, postID int64) error { return nil }
func (s *MockPostStore) Update(ctx context.Context, post *Post) error   { return nil }
