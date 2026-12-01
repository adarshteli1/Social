package main

import (
	"net/http"
)

func (app *application) healthCheckHandler(w http.ResponseWriter, r *http.Request) {
	data := map[string]string{
		"env":     app.config.env,
		"status":  "ok",
		"version": version,
	}
	if err := writeJSON(w, http.StatusOK, data); err == nil {
		writeJSONError(w, http.StatusInternalServerError, "err.Error()")
	}

}
