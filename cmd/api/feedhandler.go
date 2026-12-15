package main

import (
	"Social/internal/store"
	"net/http"
)

// GetUserFeed godoc
//
//	@Summary		Fetches the user feed
//	@Description	Fetches the user feed with pagination, search, tags, and date filters
//	@Tags			feed
//	@Accept			json
//	@Produce		json
//	@Param			since	query		string	false	"Since timestamp (YYYY-MM-DD HH:MM:SS)"
//	@Param			until	query		string	false	"Until timestamp (YYYY-MM-DD HH:MM:SS)"
//	@Param			limit	query		int		false	"Limit (1-20)"
//	@Param			offset	query		int		false	"Offset"
//	@Param			sort	query		string	false	"Sort order (asc or desc)"
//	@Param			tags	query		string	false	"Comma-separated tags"
//	@Param			search	query		string	false	"Search title or content"
//	@Success		200		{object}	[]store.PostWithMetadata
//	@Failure		400		{object}	error
//	@Failure		500		{object}	error
//	@Security		ApiKeyAuth
//	@Router			/users/feed [get]
func (app *application) getUserFeedHandler(w http.ResponseWriter, r *http.Request) {

	fq := store.PaginatedFeedQuery{
		Limit:  10,
		Offset: 0,
		Sort:   "desc",
	}

	fq, err := fq.Parse(r)
	if err != nil {
		app.badRequestErr(w, r, err)
		return
	}

	if err := validate.Struct(&fq); err != nil {
		app.badRequestErr(w, r, err)
		return
	}

	ctx := r.Context()
	user_id := getUserFromCtx(r)
	feed, err := app.store.Posts.GetUserFeed(ctx, int64(user_id.UserID), fq)
	if err != nil {
		app.badRequestErr(w, r, err)
		return
	}

	if err := jsonResponse(w, http.StatusOK, feed); err != nil {
		app.internalServerErrorErr(w, r, err)
		return
	}
}
