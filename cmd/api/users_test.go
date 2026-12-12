package main

import (
	"log"
	"net/http"
	"testing"
)

func TestGetUser(t *testing.T) {
	app := NewTestApplication(t)
	mux := app.mount()
	testtoken, err := app.authenticator.GenerateToken(nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Run("Should not Allow Unauthorized Requests", func(t *testing.T) {
		req, err := http.NewRequest(http.MethodGet, "/v1/users/1", nil)
		if err != nil {
			t.Errorf("Error Sending the Request")
		}

		rr := executeRequest(req, mux)
		checkResonse(t, http.StatusUnauthorized, rr.Code)
	})
	t.Run("Should Allow authenticated request", func(t *testing.T) {
		req, err := http.NewRequest(http.MethodGet, "/v1/users/1", nil)
		if err != nil {
			t.Errorf("Error Sneding the Request")
		}
		req.Header.Set("Authorization", "Bearer "+testtoken)
		rr := executeRequest(req, mux)

		checkResonse(t, http.StatusOK, rr.Code)
		log.Println(rr.Body)

	})
}
