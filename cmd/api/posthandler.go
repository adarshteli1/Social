package main

import (
	"Social/internal/store"
	"net/http"
)

type CreatePostPayload struct {
	Title   string   `josn:"title"`
	Content string   `json:"content"`
	Tags    []string `json:"tags"`
}

func (app *application) createPostHandler(w http.ResponseWriter, r *http.Request) {
	var payload CreatePostPayload

	if err := readJson(w, r, &payload); err != nil {
		writeJSON(w, http.StatusInternalServerError, err.Error())
		return
	}

	userId := 1
	post := &store.Post{
		Title:   payload.Title,
		Content: payload.Content,
		Tags:    payload.Tags,
		UserId:  int64(userId),
	}

	ctx := r.Context()
	if err := app.store.Posts.Create(ctx, post); err != nil {
		writeJSON(w, http.StatusInternalServerError, err.Error())
		return
	}

	if err := writeJSON(w, http.StatusCreated, post); err != nil {
		writeJSON(w, http.StatusInternalServerError, err.Error())
		return
	}
}
