package api

import (
	"bookmark-management/internal/handler"
	"bookmark-management/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Engine interface {
	Start() error
	ServeHttp(w http.ResponseWriter, r *http.Request)
}

type api struct {
	app *gin.Engine
	cfg *Config
}

func New(cfg *Config) Engine {
	app := &api{
		app: gin.New(),
		cfg: cfg,
	}
	app.registerEndpoints()
	return app
}

func (a *api) ServeHttp(w http.ResponseWriter, r *http.Request) {
	a.app.ServeHTTP(w, r)
}

func (a *api) Start() error {
	return a.app.Run(a.cfg.PORT)
}

func (a *api) registerEndpoints() {
	passwordService := service.NewPasswordService()
	passwordHandler := handler.NewPasswordHandler(passwordService)
	a.app.GET("/password", passwordHandler.GenPass)
}
