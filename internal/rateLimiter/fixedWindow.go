package ratelimiter

import (
	"sync"
	"time"
)

type FixedWindowLimiter struct {
	sync.RWMutex
	clients map[string]int
	limit   int
	window  time.Duration
}

func NewFixedWindowLimiter(limit int, window time.Duration) *FixedWindowLimiter {
	return &FixedWindowLimiter{
		clients: make(map[string]int),
		limit:   limit,
		window:  window,
	}
}

func (r *FixedWindowLimiter) AllowIP(ip string) (bool, time.Duration) {
	r.RLock()
	defer r.RUnlock()

	count, exists := r.clients[ip]
	if !exists || count < r.limit {
		r.Lock()
		if !exists {
			go r.ResetCount(ip)
		}
		r.clients[ip]++
		r.Unlock()
		return true, 0
	}
	//if the req arrives 1st time then it will return false
	//if the count is more than the limit then it will return false
	return false, r.window
}

func (r *FixedWindowLimiter) ResetCount(ip string) {
	time.Sleep(r.window)
	r.Lock()
	delete(r.clients, ip)
	r.Unlock()
}
