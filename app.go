package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/golangcollege/sessions"
	"github.com/jmoiron/sqlx"

	"github.com/makeict/MESSforMakers/controllers"
	"github.com/makeict/MESSforMakers/models"
	"github.com/makeict/MESSforMakers/util"
)

// database connection, cookie store, etc..
type application struct {
	Logger  *util.Logger
	DB      *sqlx.DB
	Router  http.Handler
	Config  *util.Config
	UserC   controllers.UserController
	StaticC controllers.StaticController
	Session *sessions.Session
	port    int
}

// initDB opens the database; tests replace it to run without PostgreSQL.
var initDB = models.InitDB

func newApplication(config *util.Config) (*application, error) {

	//Set up a logger middleware
	logger, err := util.NewLogger("makeict.log", config.Logger.DumpRequest, util.DEBUG)
	if err != nil {
		return nil, fmt.Errorf("Error creating logger :: %v", err)
	}

	//set up the database
	db, err := initDB(databaseDSN(config))
	if err != nil {
		logger.Close()
		return nil, fmt.Errorf("Error initializing database :: %v", err)
	}
	return buildApplication(config, logger, db)
}

// databaseDSN is the lib/pq connection string for the configured database.
func databaseDSN(config *util.Config) string {
	return fmt.Sprintf(
		"sslmode=%s user=%s password=%s host=%s port=%d dbname=%s",
		config.Database.SSL,
		config.Database.Username,
		config.Database.Password,
		config.Database.Host,
		config.Database.Port,
		config.Database.Database,
	)
}

// buildApplication wires the session store, controllers and routes around an
// open logger and database.
func buildApplication(config *util.Config, logger *util.Logger, db *sqlx.DB) (*application, error) {
	app := application{Logger: logger, Config: config}
	session := sessions.New([]byte(config.App.SessionSecret))
	session.Lifetime = 12 * time.Hour
	// HttpOnly and SameSite=Lax are the library defaults; Secure needs TLS.
	session.Secure = config.TLSEnabled()
	app.Session = session
	app.DB = db
	app.port = config.App.Port

	if err := app.UserC.Initialize(app.Config, &models.UserModel{DB: app.DB}, app.Logger, app.Session); err != nil {
		return nil, fmt.Errorf("Failed to initialize user controller: %v", err)
	}

	if err := app.StaticC.Initialize(app.Config, &models.UserModel{DB: app.DB}, app.Logger, app.Session); err != nil {
		return nil, fmt.Errorf("Failed to initialize controller for static routes: %v", err)
	}

	//initialize all the routes
	app.appRouter()

	return &app, nil
}
