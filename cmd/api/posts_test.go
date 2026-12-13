package main

import (
	"net/http"
	"testing"
)

func TestPost(t *testing.T) {
	withRedis := config{
		redisCfg: redisConfig{
			enabled: true,
		},
	}
	app := NewTestApplication(t, withRedis)
	mux := app.mount()
	testtoken, err := app.authenticator.GenerateToken(nil)
	if err != nil {
		t.Fatal(err)

	}

	t.Run("Should Not allow Unauthoriedd Request", func(t *testing.T) {
		req, err := http.NewRequest(http.MethodGet, "/v1/posts/1", nil)
		if err != nil {
			t.Fatalf("Error Create the Req: %v", err)
		}
		rr := executeRequest(req, mux)
		checkResonse(t, http.StatusUnauthorized, rr.Code)
	})
	t.Run("Should allow authenticated request", func(t *testing.T) {
		req, err := http.NewRequest(http.MethodGet, "/v1/posts/1", nil)
		if err != nil {
			t.Fatalf("Error Create the Req: %v", err)
		}
		req.Header.Set("Authorization", "Bearer "+testtoken)
		rr := executeRequest(req, mux)
		checkResonse(t, http.StatusOK, rr.Code)
	})
}
