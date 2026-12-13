package ratelimiter

import "time"

type Limiter interface {
	AllowIP(ip string) (bool, time.Duration)
}
type Config struct {
	RequestsPerTimeFrame int
	TimeFrame            time.Duration
	Enabled              bool
}
