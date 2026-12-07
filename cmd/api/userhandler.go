package main

import (
	"Social/internal/store"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

func (app *application) getUserHandler(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "user_id")
	user_id, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		app.badRequest(w, r, err)
	}

	ctx := r.Context()
	user, err := app.store.Users.GetUserById(ctx, user_id)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			app.notFound(w, r, err)
			return
		default:
			app.internalServerError(w, r, err)
			return
		}
	}
	if err := jsonResponse(w, http.StatusOK, user); err != nil {
		app.internalServerError(w, r, err)
		return
	}

}
