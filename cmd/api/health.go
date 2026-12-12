package main

import (
	"net/http"
	"time"
)

// HealthCheck godoc
//
//	@Summary		Healthcheck
//	@Description	Healthcheck endpoint
//	@Tags			ops
//	@Produce		json
//	@Success		200	{object}	string	"ok"
//	@Router			/health [get]
func (app *application) healthCheckHandler(w http.ResponseWriter, r *http.Request) {
	data := map[string]string{
		"env":     app.config.env,
		"status":  "ok",
		"version": version,
	}
	time.Sleep(time.Second * 5)

	if err := writeJSON(w, http.StatusOK, data); err != nil {
		app.internalServerErrorErr(w, r, err)
	}

}
