package api

import (
	"bookmark-management/internal/handler"
	"bookmark-management/internal/service"
	"net/http"
)

type EngineMux interface {
	StartMux() error
}
type apiMux struct {
	mux *http.ServeMux
}

func NewMux() EngineMux {
	app := &apiMux{
		mux: http.NewServeMux(),
	}
	app.registerEndpoints()
	return app
}

func (a *apiMux) StartMux() error {
	return http.ListenAndServe(":8000", a.mux)
}

func (a *apiMux) registerEndpoints() {
	passwordService := service.NewPasswordService()
	passwordHandler := handler.NewPasswordHandler(passwordService)
	a.mux.HandleFunc("/password", passwordHandler.GenPassForMux)
}
