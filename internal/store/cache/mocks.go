package cache

import (
	"Social/internal/store"
	"context"
)

type MockRedisStore struct {
	Users interface {
		GET(context.Context, int64) (*store.User, error)
		SET(context.Context, *store.User) error
	}
}

func NewMockRedis() Storage {
	return Storage{
		Users: &RedisMockStore{},
	}
}

type RedisMockStore struct{}

func (s *RedisMockStore) GET(ctx context.Context, UserID int64) (*store.User, error) {
	return nil, nil
}

func (s *RedisMockStore) SET(ctx context.Context, user *store.User) error {
	return nil
}
