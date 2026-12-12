package cache

import (
	"github.com/redis/go-redis/v9"
)

func NewRedisClient(addr, pw string, db int) *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: pw,
		DB:       db,
	})
}

type User struct {
	user     int
	username string
}

func NewUser(userID int, name string) User {
	return User{
		user:     userID,
		username: name,
	}
}
