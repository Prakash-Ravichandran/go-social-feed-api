package main

import (
	db "github.com/Prakash-Ravichandran/go-social-feed-api/internal/db"
	"github.com/Prakash-Ravichandran/go-social-feed-api/internal/env"
	"github.com/Prakash-Ravichandran/go-social-feed-api/internal/store"
	_ "github.com/lib/pq"
	"go.uber.org/zap"
)

type dbconfig struct {
	addr         string
	maxOpenConns int
	maxIdleConns int
	maxIdleTime  string
}

const version = "0.0.1"

// @title GO SOCIALFEED API
// @version 1.0
// @description API for Go SOcialFeed, a social network for feeders
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host petstore.swagger.io
// @BasePath /v1

// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name Authorization
// @description
func main() {
	cfg := config{
		Addr:   env.GetString("ADDR", ":8080"),
		env:    env.GetString("ENV", "development"),
		apiURL: env.GetString("EXTERNAL_URL", "localhost:8080"),
		db: dbconfig{
			addr:         env.GetString("DB_ADDR", "postgres://admin:adminpassword@localhost/socialfeed?sslmode=disable"),
			maxOpenConns: env.GetInt("DB_MAX_OPEN_CONNS", 30),
			maxIdleConns: env.GetInt("DB_MAX_IDLE_CONNS", 30),
			maxIdleTime:  env.GetString("DB_MAX_IDLE_TIME", "15m"),
		},
	}

	// Needed sugar for type free logging
	logger := zap.Must(zap.NewProduction()).Sugar()

	db, err := db.New(
		cfg.db.addr,
		cfg.db.maxOpenConns,
		cfg.db.maxIdleConns,
		cfg.db.maxIdleTime,
	)
	if err != nil {
		// log.Panic(err)
		logger.Fatal(err)
	}

	defer db.Close()
	logger.Infow("DB connection pool established successfull")

	store := store.NewStorage(db)

	app := &application{
		config: cfg,
		store:  store,
		logger: logger,
	}
	mux := app.mount()
	logger.Fatal(app.run(mux))
}
