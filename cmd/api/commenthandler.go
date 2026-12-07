package main

import (
	"Social/internal/store"
	"net/http"
)

type CreateCommentPayload struct {
	UserID  int64  `json:"user_id" validate:"required"`
	Content string `json:"content" validate:"required,max=1000"`
}

func (app *application) CommentHandler(w http.ResponseWriter, r *http.Request) {
	var payload CreateCommentPayload

	if err := readJson(w, r, &payload); err != nil {
		app.badRequest(w, r, err)
		return
	}
	if err := validate.Struct(&payload); err != nil {
		app.badRequest(w, r, err)
		return
	}

	post := getPostFromCtx(r)

	comment := &store.Comments{
		PostId:  post.PostID,
		UserId:  payload.UserID,
		Content: payload.Content,
	}
	ctx := r.Context()
	if err := app.store.Comments.Create(ctx, comment); err != nil {
		app.internalServerError(w, r, err)
		return
	}

	if err := jsonResponse(w, http.StatusCreated, comment); err != nil {
		app.internalServerError(w, r, err)
		return
	}
}
