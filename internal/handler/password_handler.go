package handler

import (
	"bookmark-management/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type passwordHandler struct {
	svc service.Password
}

type PasswordHandler interface {
	GenPass(c *gin.Context)
	GenPassForMux(w http.ResponseWriter, r *http.Request)
}

func NewPasswordHandler(svc service.Password) PasswordHandler {
	return &passwordHandler{svc: svc}
}

func (h *passwordHandler) GenPass(c *gin.Context) {
	password, err := h.svc.GeneratePassword()
	if err != nil {
		c.String(http.StatusInternalServerError, "Fuck")
	}

	c.String(http.StatusOK, password)
}

func (h *passwordHandler) GenPassForMux(w http.ResponseWriter, r *http.Request) {
	password, err := h.svc.GeneratePassword()
	if err != nil {
		w.Write([]byte(err.Error()))
	}

	w.Write([]byte(password))
}
