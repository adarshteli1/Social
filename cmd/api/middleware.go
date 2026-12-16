package main

import (
	"Social/internal/store"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

func (app *application) AuthTokenMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			app.unAuthorizedErr(w, r, fmt.Errorf("authorization Header is Missing"))
			return
		}
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			app.unAuthorizedErr(w, r, fmt.Errorf("authorization Header is Malformed"))
			return
		}
		token := parts[1]
		jwtToken, err := app.authenticator.ValidateToken(token)
		if err != nil {
			app.unAuthorizedErr(w, r, fmt.Errorf("invalid Token"))
			return
		}
		claims, _ := jwtToken.Claims.(jwt.MapClaims)

		userID, err := strconv.ParseInt(fmt.Sprintf("%.f", claims["sub"]), 10, 64)
		if err != nil {
			app.unAuthorizedErr(w, r, err)
			return
		}
		ctx := r.Context()

		user, err := app.GetUser(ctx, userID)
		if err != nil {
			switch {
			case errors.Is(err, store.ErrNotFound):
				app.notFoundErr(w, r, err)
			default:
				app.internalServerError(w, r, err)
			}
			return
		}

		ctx = context.WithValue(ctx, userCtx, user)
		next.ServeHTTP(w, r.WithContext(ctx))

	})
}

func (app *application) BasicAuthentication() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				app.unAuthorizedBasicError(w, r, fmt.Errorf("authorization Header is Missing"))
				return
			}
			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Basic" {
				app.unAuthorizedBasicError(w, r, fmt.Errorf("authorization Header is Malformed"))
				return
			}
			decoded, err := base64.StdEncoding.DecodeString(parts[1])
			if err != nil {
				app.unAuthorizedBasicError(w, r, err)
				return
			}
			username := app.config.auth.basic.username
			password := app.config.auth.basic.password

			creds := strings.SplitN(string(decoded), ":", 2)
			if len(creds) != 2 || creds[0] != username || creds[1] != password {
				app.unAuthorizedBasicError(w, r, fmt.Errorf("invalid Credentials"))
				return
			}
			next.ServeHTTP(w, r)

		})
	}
}

func (app *application) CheckOwnership(RequiredRole string, next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user := getUserFromCtx(r)
		post := getPostFromCtx(r)

		if post.UserId == user.UserID {
			next.ServeHTTP(w, r)
			return
		}
		allowed, err := app.checkrole(r.Context(), user, RequiredRole)
		if err != nil {
			app.internalServerError(w, r, err)
			return
		}
		if !allowed {
			app.forbiddenError(w, r, fmt.Errorf("Forbidden"))
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (app *application) checkrole(ctx context.Context, user *store.User, RequiredRole string) (bool, error) {
	role, err := app.store.Roles.GetRoleByName(ctx, RequiredRole)
	if err != nil {
		return false, err
	}
	return user.Role.Level >= role.Level, nil
}

func (app *application) GetUser(ctx context.Context, UserId int64) (*store.User, error) {
	if !app.config.redisCfg.enabled {
		return app.store.Users.GetUserById(ctx, UserId)
	}

	user, err := app.cacheStorage.Users.GET(ctx, UserId)
	if err != nil {
		app.logger.Warnw("redis lookup failed; falling back to postgres", "user_id", UserId, "error", err)
	} else if user != nil {
		app.logger.Infow("cache hit", "user_id", UserId)
		return user, nil
	}

	app.logger.Infow("cache miss; fetching from postgres", "user_id", UserId)
	user, err = app.store.Users.GetUserById(ctx, UserId)
	if err != nil {
		return nil, err
	}

	if err := app.cacheStorage.Users.SET(ctx, user); err != nil {
		app.logger.Warnw("failed to populate redis cache", "user_id", UserId, "error", err)
	}

	return user, nil
}

func (app *application) RateLimiterMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if app.config.ratelimiter.Enabled {
			ip, _, err := net.SplitHostPort(r.RemoteAddr)
			if err != nil {
				ip = r.RemoteAddr
			}
			if allowed, retryAfter := app.rateLimiter.AllowIP(ip); !allowed {
				app.rateLimitExceededResponse(w, r, strconv.Itoa(int(retryAfter.Seconds())))
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
