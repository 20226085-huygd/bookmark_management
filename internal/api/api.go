package api

import (
	"context"
	"net/http"
	"time"

	"bookmark-management/pkg/logger"

	"github.com/gin-gonic/gin"
)

// @title Bookmark Management API
// @version 1.0
// @description API for managing bookmarks and generating passwords
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

type Engine interface {
	Start() error
	Shutdown(ctx context.Context) error
	ServeHttp(w http.ResponseWriter, r *http.Request)
}

type api struct {
	app *gin.Engine
	cfg *Config
	srv *http.Server
}

func New(cfg *Config, router *Router) Engine {
	gin.SetMode(gin.ReleaseMode)
	engine := gin.New()
	engine.Use(gin.Recovery())

	router.RegisterRoutes(engine)

	srv := &http.Server{
		Addr:              cfg.Port,
		Handler:           engine,
		ReadHeaderTimeout: 5 * time.Second,
	}

	return &api{
		app: engine,
		cfg: cfg,
		srv: srv,
	}
}

func (a *api) ServeHttp(w http.ResponseWriter, r *http.Request) {
	a.app.ServeHTTP(w, r)
}

func (a *api) Start() error {
	log := logger.Get()
	log.Info().Str("addr", a.cfg.Port).Msg("Server listening")
	return a.srv.ListenAndServe()
}

func (a *api) Shutdown(ctx context.Context) error {
	return a.srv.Shutdown(ctx)
}
