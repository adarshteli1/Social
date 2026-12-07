package main

import (
	"Social/internal/store"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type application struct {
	config config
	store  store.Storage
}

type config struct {
	addr string
	db   dbConfig
	env  string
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
	router.Use(middleware.Timeout(60 * time.Second))

	router.Route("/v1", func(router chi.Router) {
		router.Get("/health", app.healthCheckHandler)

		router.Route("/posts", func(router chi.Router) {
			router.Post("/", app.createPostHandler)

			router.Route("/{post_id}", func(router chi.Router) {
				router.Use(app.postContextMiddleware)
				router.Get("/", app.getPostHandler)
				router.Post("/comment", app.commentHandler)
				router.Delete("/", app.deletePostHandler)
				router.Patch("/", app.updatePostHandler)
			})
		})
		router.Route("/users", func(router chi.Router) {
			router.Group(func(router chi.Router) {
				router.Get("/feed", app.getUserFeedHandler)
			})
			router.Route("/{user_id}", func(router chi.Router) {
				router.Use(app.userMiddlerware)
				router.Get("/", app.getUserHandler)
				router.Put("/follow", app.followUserhandler)
				router.Put("/unfollow", app.unFollowUserhandler)
			})

		})

	})

	return router

}

func (app *application) run(mux http.Handler) error {
	srv := &http.Server{
		Addr:         app.config.addr,
		Handler:      mux,
		WriteTimeout: time.Second * 30,
		ReadTimeout:  time.Second * 10,
	}
	log.Printf("Listinening and Serving at %s", app.config.addr)

	return srv.ListenAndServe()
}
