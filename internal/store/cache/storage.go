package cache

import (
	"Social/internal/store"
	"context"

	"github.com/redis/go-redis/v9"
)

type Storage struct {
	Users interface {
		GET(context.Context, int64) (*store.User, error)
		SET(context.Context, *store.User) error
	}
}

func NewRedisStorage(rdb *redis.Client) Storage {
	return Storage{
		Users: &UsersStorage{rdb: rdb},
	}
}
