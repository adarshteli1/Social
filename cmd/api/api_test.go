package main

import (
	ratelimiter "Social/internal/rateLimiter"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRateLimit(t *testing.T) {
	cfg := config{
		ratelimiter: ratelimiter.Config{
			RequestsPerTimeFrame: 20,
			TimeFrame:            time.Second * 2,
			Enabled:              true,
		},
	}
	app := NewTestApplication(t, cfg)
	ts := httptest.NewServer(app.mount())
	defer ts.Close()

	client := &http.Client{}
	mockIP := "198.13.10.01"
	marginErr := 2

	for i := 0; i < cfg.ratelimiter.RequestsPerTimeFrame+marginErr; i++ {
		req, err := http.NewRequest(http.MethodGet, ts.URL+"/v1/health", nil)
		if err != nil {
			t.Fatalf("Error Create the Req: %v", err)
		}

		req.Header.Set("X-Forwarded-For", mockIP)

		resp, err := client.Do(req)
		if err != nil {
			t.Fatalf("Error Sending the Req: %v", err)
		}
		if i < cfg.ratelimiter.RequestsPerTimeFrame {
			if resp.StatusCode != http.StatusOK {
				t.Errorf("Before Rate Limit, Expected response code %v, recived response Code %v ", http.StatusOK, resp.Status)
			}
		} else {
			if resp.StatusCode != http.StatusTooManyRequests {
				t.Errorf("After Rate Limit, Expected response code %v, recived response Code %v ", http.StatusTooManyRequests, resp.Status)

			}
		}
	}
}
