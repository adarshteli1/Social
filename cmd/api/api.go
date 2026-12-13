package main

import (
	"Social/docs"
	"Social/internal/auth"
	"Social/internal/env"
	"Social/internal/mailer"
	ratelimiter "Social/internal/rateLimiter"
	"Social/internal/store"
	"Social/internal/store/cache"
	"context"
	"errors"
	"expvar"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	httpSwagger "github.com/swaggo/http-swagger/v2"
	"go.uber.org/zap"
)

type application struct {
	config        config
	store         store.Storage
	cacheStorage  cache.Storage
	logger        *zap.SugaredLogger
	mailer        mailer.Client
	authenticator auth.Authenticator
	rateLimiter   ratelimiter.Limiter
}

type config struct {
	addr        string
	db          dbConfig
	env         string
	apiURL      string
	mail        mailConfig
	frontendURL string
	auth        authConfig
	redisCfg    redisConfig
	ratelimiter ratelimiter.Config
}
type redisConfig struct {
	addr    string
	pw      string
	db      int
	enabled bool
}
type authConfig struct {
	basic basicConfig
	token tokenConfig
}
type tokenConfig struct {
	secret string
	exp    time.Duration
	iss    string
	aud    string
}
type basicConfig struct {
	username string
	password string
}
type mailConfig struct {
	mailtrap mailtrapConfig
	// ResendMailer ResendMailerConfig
	fromEmail string
	exp       time.Duration
}

// type ResendMailerConfig struct {
// apiKey string
// }

type mailtrapConfig struct {
	apiKey string
}
type dbConfig struct {
	addr               string
	maxOpenConnections int
	maxIdleConnections int
	maxIdleTime        string
}

func (app *application) mount() http.Handler {
	router := chi.NewRouter()

	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)
	router.Use(middleware.Recoverer)
	router.Use(middleware.Logger)
	router.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{env.GetString("CORS_ALLOWED_ORIGIN", "http://localhost:5174")},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false,
		MaxAge:           300, // Maximum value not ignored by any of major browsers
	}))

	router.Use(app.RateLimiterMiddleware)
	router.Use(middleware.Timeout(60 * time.Second))

	router.Route("/v1", func(router chi.Router) {
		router.Get("/health", app.healthCheckHandler)
		router.With(app.BasicAuthentication()).Get("/debug/vars", expvar.Handler().ServeHTTP)
		docsURL := fmt.Sprintf("http://%s/v1/swagger/doc.json", app.config.apiURL)
		router.With(app.BasicAuthentication()).Get("/swagger/*", httpSwagger.Handler(httpSwagger.URL(docsURL)))

		router.Route("/posts", func(router chi.Router) {
			router.Use(app.AuthTokenMiddleware)
			router.Post("/", app.createPostHandler)

			router.Route("/{post_id}", func(router chi.Router) {
				router.Use(app.postContextMiddleware)
				router.Get("/", app.getPostHandler)
				router.Post("/comment", app.commentHandler)
				router.Delete("/", app.CheckOwnership("admin", app.deletePostHandler))
				router.Patch("/", app.CheckOwnership("moderator", app.updatePostHandler))
			})
		})
		//Public Routes
		router.Route("/authentication", func(router chi.Router) {
			router.Post("/user", app.registerUserHandler)
			router.Post("/token", app.createTokenHandler)
		})

		router.Route("/users", func(router chi.Router) {
			router.Put("/activate/{token}", app.activateUserhandler)
			router.Group(func(router chi.Router) {
				router.Use(app.AuthTokenMiddleware)
				router.Get("/feed", app.getUserFeedHandler)
			})
			router.Route("/{user_id}", func(router chi.Router) {
				router.Use(app.AuthTokenMiddleware)
				router.Get("/", app.getUserHandler)
				router.Put("/follow", app.followUserhandler)
				router.Put("/unfollow", app.unFollowUserhandler)
			})

		})

	})

	return router

}

func (app *application) run(mux http.Handler) error {

	docs.SwaggerInfo.Version = version
	docs.SwaggerInfo.Host = app.config.apiURL
	docs.SwaggerInfo.BasePath = "/v1"
	srv := &http.Server{
		Addr:         app.config.addr,
		Handler:      mux,
		WriteTimeout: time.Second * 30,
		ReadTimeout:  time.Second * 10,
	}
	//Unbuffered Channel
	shutdown := make(chan error)
	go func() {
		//Buffered Chanel With Cap 1
		quit := make(chan os.Signal, 1)
		//Signal Notification
		signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)
		s := <-quit //Channel Blocks Until Go routine Arrives

		ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
		defer cancel()

		app.logger.Infow("Signal Caught", "Signal", s.String())

		shutdown <- srv.Shutdown(ctx)
		//Blocks Until Receiver arrives
		// Stop accepting new requests

	}()

	err := srv.ListenAndServe()
	if err != nil {
		if !errors.Is(err, http.ErrServerClosed) { //If SIGTERM or SIGINT Arrives it returns with http.ErrServerClosed otherwise it goes ahead
			return err
		}
	}
	//RECEIVER IS READY: Pauses the main goroutine here until srv.Shutdown(ctx) finishes draining requests and sends its result
	err = <-shutdown
	if err != nil {
		return err
	}
	app.logger.Infow("Server has stopped", "addr", app.config.addr, "env", app.config.env)
	return nil
}
