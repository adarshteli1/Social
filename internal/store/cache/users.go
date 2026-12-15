package cache

import (
	"Social/internal/store"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type UsersStorage struct {
	rdb *redis.Client
}

const RedisExpiry = time.Minute * 5

func (s *UsersStorage) GET(ctx context.Context, UserID int64) (*store.User, error) {
	cachekey := fmt.Sprintf("user-%v", UserID)

	var user store.User
	data, err := s.rdb.Get(ctx, cachekey).Result()
	if err == redis.Nil {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	if data != "" {
		if err := json.Unmarshal([]byte(data), &user); err != nil {
			return nil, err
		}
	}

	return &user, nil
}
func (s *UsersStorage) SET(ctx context.Context, user *store.User) error {
	cacheKey := fmt.Sprintf("user-%v", user.UserID)
	jsonData, err := json.Marshal(user)
	if err != nil {
		return err
	}

	return s.rdb.Set(ctx, cacheKey, jsonData, RedisExpiry).Err()
}
