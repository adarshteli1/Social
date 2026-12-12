package main

import (
	"Social/internal/auth"
	"Social/internal/store"
	"Social/internal/store/cache"
	"net/http"
	"net/http/httptest"
	"testing"

	"go.uber.org/zap"
)

func NewTestApplication(t *testing.T) *application {
	t.Helper()

	logger := zap.NewNop().Sugar()
	mockStore := store.NewMockStore()
	redis := cache.NewMockRedis()
	testauth := &auth.MockAuthenticator{}
	return &application{
		logger:        logger,
		store:         mockStore,
		cacheStorage:  redis,
		authenticator: testauth,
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
