package main

import (
	"Social/docs"
	"Social/internal/auth"
	"Social/internal/mailer"
	"Social/internal/store"
	"Social/internal/store/cache"
	"fmt"
	"log"
	"net/http"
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
	router.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"https://*", "http://*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)
	router.Use(middleware.Recoverer)
	router.Use(middleware.Logger)
	router.Use(middleware.Timeout(60 * time.Second))

	router.Route("/v1", func(router chi.Router) {
		router.With(app.BasicAuthentication()).Get("/health", app.healthCheckHandler)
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
	log.Printf("Listinening and Serving at %s", app.config.addr)

	return srv.ListenAndServe()
}
