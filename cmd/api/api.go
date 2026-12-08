package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/Prakash-Ravichandran/go-social-feed-api/docs" // This is required to generate swagger API
	"github.com/Prakash-Ravichandran/go-social-feed-api/internal/store"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger/v2" // http-swagger middleware
	"go.uber.org/zap"
)

type application struct {
	config config
	store  store.Storage
	logger *zap.SugaredLogger
}

type config struct {
	Addr   string
	db     dbconfig
	env    string
	apiURL string
}

func (app *application) mount() http.Handler {
	r := chi.NewRouter()
	// middlewares
	r.Use(middleware.RedirectSlashes) // Redirects /users/feed/ to /users/feed automatically
	r.Use(middleware.RequestID)
	r.Use(middleware.ClientIPFromRemoteAddr) // pick one ClientIPFrom* based on your infra, see below
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer) // recovers us from panic

	// handlers
	r.Get("/health", app.handleHealth)
	// swaggger route
	// dynamic address for different environments - local & prod
	docURL := fmt.Sprintf("%s/swagger/doc.json", app.config.Addr)
	r.Get("/swagger/*", httpSwagger.Handler(httpSwagger.URL(docURL)))
	// /posts handlers
	r.Route("/posts", func(r chi.Router) {
		r.Get("/", app.postsHealthCheckHandler)
		r.Post("/", app.createPostHandler)

		r.Route("/{id}", func(r chi.Router) {
			r.Use(app.postsContextMiddleware) // middleware accessible to /posts/:id
			r.Get("/", app.getPostsById)
			//https://stackoverflow.com/questions/28459418/use-of-put-vs-patch-methods-in-rest-api-real-life-scenarios
			r.Patch("/", app.updatePostsById)
			r.Delete("/", app.deletePostsById)
		})
	})

	r.Route("/users", func(r chi.Router) {
		r.Get("/health", app.usersHealthCheckHandler)

		r.Group(func(r chi.Router) {
			r.Get("/feed", app.getUserFeedHandler)
			r.Get("/dummyfeed", app.dummyFeedHandler)
		})

		r.Route("/{userId}", func(r chi.Router) {
			r.Use(app.userContextMiddleware)
			r.Get("/", app.getUserHandler)
			/* using PUT for users/{usersId}/follow because the action here is idempotent compared to POST.
			also whenever we follow the user, it should return the same output. if we are already following the user it should thrown an error */
			r.Put("/follow", app.followUserHandler)
			r.Put("/unfollow", app.unfollowUserHandler)
			r.Delete("/", app.deleteUser)

		})

	})

	return r
}

func (app *application) run(mux http.Handler) error {
	// Docs
	docs.SwaggerInfo.Version = version
	// docs.SwaggerInfo.Host = app.config.apiURL
	docs.SwaggerInfo.Host = "localhost:3000"
	docs.SwaggerInfo.BasePath = ""

	srv := &http.Server{
		Addr:         app.config.Addr,
		Handler:      mux,
		WriteTimeout: time.Second * 30,
		ReadTimeout:  time.Second * 10,
		IdleTimeout:  time.Minute,
	}

	app.logger.Infow("Server has started running", "addr", app.config.Addr, "env", app.config.env)

	if err := srv.ListenAndServe(); err != nil {
		app.logger.Fatal(err)
	}

	return nil
}
