package main

import (
	"Social/internal/mailer"
	"Social/internal/store"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type RegisterUserPayload struct {
	Username string `json:"username" validate:"required,max=255"`
	Password string `json:"password"  validate:"required,min=3,max=72"`
	Email    string `json:"email" validate:"required,email,max=255"`
}
type UserWithToken struct {
	*store.User
	Token string
}
type TokenPayload struct {
	Email    string `json:"email" validate:"required,email,max=255"`
	Password string `json:"password"  validate:"required,min=3,max=72"`
}

// RegisterUser godoc
//
//	@Summary		Registers a user
//	@Description	Registers a new user and sends an activation invitation
//	@Tags			authentication
//	@Accept			json
//	@Produce		json
//	@Param			payload	body		RegisterUserPayload	true	"User credentials"
//	@Success		201		{object}	store.User			"User registered"
//	@Failure		400		{object}	error
//	@Failure		500		{object}	error
//	@Router			/authentication/user [post]
func (app *application) registerUserHandler(w http.ResponseWriter, r *http.Request) {
	var payload RegisterUserPayload

	if err := readJson(w, r, &payload); err != nil {
		app.badRequestErr(w, r, err)
		return
	}
	if err := validate.Struct(&payload); err != nil {
		app.badRequestErr(w, r, err)
		return
	}

	user := &store.User{
		Username: payload.Username,
		Email:    payload.Email,
		Role: store.Roles{
			Name: "user",
		},
	}
	if err := user.Password.Set(payload.Password); err != nil {
		app.internalServerErrorErr(w, r, err)
		return
	}
	EmailActivationToken := uuid.New().String()
	hash := sha256.Sum256([]byte(EmailActivationToken))
	hashtoken := hex.EncodeToString(hash[:])

	ctx := r.Context()
	if err := app.store.Users.CreateAndInvite(ctx, user, hashtoken, app.config.mail.exp); err != nil {
		switch err {
		case store.ErrDuplicateEmail:
			app.badRequestErr(w, r, err)
		case store.ErrDuplicateUsername:
			app.badRequestErr(w, r, err)
		default:
			app.internalServerErrorErr(w, r, err)
		}
		return
	}
	usertoken := &UserWithToken{
		User:  user,
		Token: EmailActivationToken,
	}

	activationURL := fmt.Sprintf("%s/confirm/%s", app.config.frontendURL, EmailActivationToken)
	isProdEnv := app.config.env == "production"
	vars := struct {
		Username      string
		ActivationURL string
	}{
		Username:      user.Username,
		ActivationURL: activationURL,
	}
	// FOR MAILTRAP Testing
	status, err := app.mailer.Send(mailer.UserWelcomeTemplate, user.Username, user.Email, vars, !isProdEnv)
	//FOR RESEND
	// err := app.mailer.Send(mailer.UserWelcomeTemplate, user.Username, user.Email, vars, !isProdEnv)
	if err != nil {
		app.logger.Errorw("Error Sending Welcoming Email", "error", err)
		if err := app.store.Users.Delete(ctx, user.UserID); err != nil {
			app.logger.Errorw("Error Deleting the user")
		}
		app.internalServerErrorErr(w, r, err)
		return
	}
	app.logger.Infow("Email sent", "status code", status) // FOR MAILTRAP TESTING
	if err := jsonResponse(w, http.StatusCreated, usertoken); err != nil {
		app.internalServerErrorErr(w, r, err)
		return
	}
}

// createTokenHandler godoc
//
//	@Summary		Creates a token
//	@Description	Creates a token for a user
//	@Tags			authentication
//	@Accept			json
//	@Produce		json
//	@Param			payload	body		TokenPayload	true	"User credentials"
//	@Success		201		{string}	string			"Token"
//	@Failure		400		{object}	error
//	@Failure		401		{object}	error
//	@Failure		500		{object}	error
//	@Router			/authentication/token [post]
func (app *application) createTokenHandler(w http.ResponseWriter, r *http.Request) {
	var payload TokenPayload
	ctx := r.Context()
	if err := readJson(w, r, &payload); err != nil {
		app.badRequestErr(w, r, err)
		return
	}
	if err := validate.Struct(&payload); err != nil {
		app.badRequestErr(w, r, err)
		return
	}

	user, err := app.store.Users.GetUserByEmail(ctx, payload.Email)
	if err != nil {
		switch err {
		case store.ErrNotFound:
			app.unAuthorizedErr(w, r, err)
		default:
			app.internalServerErrorErr(w, r, err)
		}
		return
	}
	if err := user.Password.ValidatePassword(payload.Password, user.Password); err != nil {
		app.unAuthorizedErr(w, r, err)
		return
	}

	claims := jwt.MapClaims{
		"sub": user.UserID,
		"exp": time.Now().Add(app.config.auth.token.exp).Unix(),
		"iat": time.Now().Unix(),
		"nbf": time.Now().Unix(),
		"iss": app.config.auth.token.iss,
		"aud": app.config.auth.token.iss,
	}

	token, err := app.authenticator.GenerateToken(claims)
	if err != nil {
		app.internalServerErrorErr(w, r, err)
		return
	}

	if err := jsonResponse(w, http.StatusCreated, token); err != nil {
		app.internalServerErrorErr(w, r, err)
		return
	}

}
