package main

import (
	"Social/internal/store"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type userkey string

const userCtx userkey = "user"

// GetUser godoc
//
//	@Summary		Fetch a user Profile
//	@Description	Fetchs a user Profile
//	@Tags			users
//	@Accept			json
//	@Produce		json
//	@Param			user_id	path		int	true	"User ID"
//	@Success		200		{object}	store.User
//	@Failure		400		{object}	error
//	@Failure		404		{object}	error
//	@Failure		500		{object}	error
//	@Security		ApiKeyAuth
//	@Router			/users/{user_id} [get]
func (app *application) getUserHandler(w http.ResponseWriter, r *http.Request) {
	userId, err := strconv.ParseInt(chi.URLParam(r, "user_id"), 10, 64)
	if err != nil || userId < 1 {
		app.badRequestErr(w, r, err)
		return
	}
	ctx := r.Context()
	user, err := app.GetUser(ctx, userId)
	if err != nil {
		switch err {
		case store.ErrNotFound:
			app.notFoundErr(w, r, err)
		default:
			app.internalServerErrorErr(w, r, err)
		}
		return
	}
	if err := jsonResponse(w, http.StatusOK, user); err != nil {
		app.internalServerErrorErr(w, r, err)
		return
	}
}

// FollowUser godoc
//
//	@Summary		Follows a user
//	@Description	Follows a user by ID
//	@Tags			users
//	@Accept			json
//	@Produce		json
//	@Param			user_id	path		int		true	"User ID"
//	@Success		204		{string}	string	"User followed"
//	@Failure		400		{object}	error	"User payload missing"
//	@Failure		404		{object}	error	"User not found"
//	@Failure		409		{object}	error	"Already following user"
//	@Failure		500		{object}	error
//	@Security		ApiKeyAuth
//	@Router			/users/{user_id}/follow [put]
func (app *application) followUserhandler(w http.ResponseWriter, r *http.Request) {
	Follower := getUserFromCtx(r)
	FollowedID, err := strconv.ParseInt(chi.URLParam(r, "user_id"), 10, 64)
	if err != nil {
		app.badRequestErr(w, r, err)
		return
	}
	ctx := r.Context()
	if err := app.store.Followers.Follow(ctx, FollowedID, Follower.UserID); err != nil {
		switch err {
		case store.ErrConflictFollow:
			app.conflictErr(w, r, err)
			return
		default:
			app.internalServerErrorErr(w, r, err)
			return
		}

	}
	if err := jsonResponse(w, http.StatusNoContent, nil); err != nil {
		app.internalServerErrorErr(w, r, err)
		return
	}
}

// UnfollowUser godoc
//
//	@Summary		Unfollows a user
//	@Description	Unfollows a user by ID
//	@Tags			users
//	@Accept			json
//	@Produce		json
//	@Param			user_id	path		int		true	"User ID"
//	@Success		204		{string}	string	"User unfollowed"
//	@Failure		400		{object}	error	"User payload missing"
//	@Failure		404		{object}	error	"User not found"
//	@Failure		500		{object}	error
//	@Security		ApiKeyAuth
//	@Router			/users/{user_id}/unfollow [put]
func (app *application) unFollowUserhandler(w http.ResponseWriter, r *http.Request) {
	followerUser := getUserFromCtx(r)

	unfollowedID, err := strconv.ParseInt(chi.URLParam(r, "userID"), 10, 64)
	if err != nil {
		app.badRequestErr(w, r, err)
		return
	}
	ctx := r.Context()

	if err := app.store.Followers.UnFollow(ctx, followerUser.UserID, unfollowedID); err != nil {
		app.badRequestErr(w, r, err)
		return
	}

	if err := jsonResponse(w, http.StatusNoContent, nil); err != nil {
		app.badRequestErr(w, r, err)
	}
}

// ActivateUser godoc
//
//	@Summary		Activates/Register a user
//	@Description	Activates/Register a user by invitation token
//	@Tags			users
//	@Produce		json
//	@Param			token	path		string	true	"Invitation token"
//	@Success		200		{string}	string	"User activated"
//	@Failure		404		{object}	error
//	@Failure		500		{object}	error
//	@Router			/users/activate/{token} [put]
func (app *application) activateUserhandler(w http.ResponseWriter, r *http.Request) {
	token := chi.URLParam(r, "token")
	ctx := r.Context()
	if err := app.store.Users.Activate(ctx, token); err != nil {
		switch err {
		case store.ErrNotFound:
			app.notFoundErr(w, r, err)
		default:
			app.internalServerErrorErr(w, r, err)
		}
		return
	}
	if err := jsonResponse(w, http.StatusOK, "Activated"); err != nil {
		app.internalServerErrorErr(w, r, err)
	}

}

func getUserFromCtx(r *http.Request) *store.User {
	user, _ := r.Context().Value(userCtx).(*store.User)
	return user
}

// func (app *application) userMiddlerware(next http.Handler) http.Handler {
// 	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

// 		id := chi.URLParam(r, "user_id")
// 		user_id, err := strconv.ParseInt(id, 10, 64)
// 		if err != nil {
// 			app.badRequestErr(w, r, err)
// 			return
// 		}

// 		ctx := r.Context()
// 		user, err := app.store.Users.GetUserById(ctx, user_id)
// 		if err != nil {
// 			switch {
// 			case errors.Is(err, store.ErrNotFound):
// 				app.notFoundErr(w, r, err)
// 				return
// 			default:
// 				app.internalServerErrorErr(w, r, err)
// 				return
// 			}
// 		}
// 		ctx = context.WithValue(ctx, userCtx, user)
// 		next.ServeHTTP(w, r.WithContext(ctx))
// 	})
// }
