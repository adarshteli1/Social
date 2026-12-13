package main

import (
	"Social/internal/auth"
	ratelimiter "Social/internal/rateLimiter"
	"Social/internal/store"
	"Social/internal/store/cache"
	"net/http"
	"net/http/httptest"
	"testing"

	"go.uber.org/zap"
)

func NewTestApplication(t *testing.T, cfg config) *application {
	t.Helper()

	logger := zap.NewNop().Sugar()
	mockStore := store.NewMockStore()
	redis := cache.NewMockRedis()
	testauth := &auth.MockAuthenticator{}
	ratelimit := ratelimiter.NewFixedWindowLimiter(
		cfg.ratelimiter.RequestsPerTimeFrame,
		cfg.ratelimiter.TimeFrame,
	)
	return &application{
		config:        cfg,
		logger:        logger,
		store:         mockStore,
		cacheStorage:  redis,
		authenticator: testauth,
		rateLimiter:   ratelimit,
	}
}

func executeRequest(req *http.Request, mux http.Handler) *httptest.ResponseRecorder {
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	return rr
}
func checkResonse(t *testing.T, expected, actual int) {
	if expected != actual {
		t.Errorf("Expected Status code: %d, recieved status code: %d", expected, actual)
	}
}
