package main

import (
	"log"
	"net/http"
	"testing"
)

func TestGetUser(t *testing.T) {
	withRedis := config{
		redisCfg: redisConfig{
			enabled: true,
		},
	}
	app := NewTestApplication(t, withRedis)
	mux := app.mount()
	// testtoken, err := app.authenticator.GenerateToken(nil)
	// if err != nil {
	// 	t.Fatal(err)
	// }
	testtoken := "abc123"
	t.Run("Should not Allow Unauthorized Requests", func(t *testing.T) {
		req, err := http.NewRequest(http.MethodGet, "/v1/users/1", nil)
		if err != nil {
			t.Fatalf("Error Create the Req: %v", err)
		}

		rr := executeRequest(req, mux)
		checkResonse(t, http.StatusUnauthorized, rr.Code)
	})
	t.Run("Should Allow authenticated request", func(t *testing.T) {
		req, err := http.NewRequest(http.MethodGet, "/v1/users/1", nil)
		if err != nil {
			t.Fatalf("Error Create the Req: %v", err)
		}
		req.Header.Set("Authorization", "Bearer "+testtoken)
		rr := executeRequest(req, mux)

		checkResonse(t, http.StatusOK, rr.Code)
		log.Println(rr.Body)

	})
}
