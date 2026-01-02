package handler

import (
	"bookmark-management/internal/service"
	"bookmark-management/pkg/logger"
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

// GenPass godoc
// @Summary Generate a random password
// @Description Generate a secure random password
// @Tags password
// @Accept json
// @Produce plain
// @Success 200 {string} string "Generated password"
// @Failure 500 {string} string "Internal server error"
// @Router /password [get]
func (h *passwordHandler) GenPass(c *gin.Context) {
	log := logger.Get()
	
	password, err := h.svc.GeneratePassword()
	if err != nil {
		log.Error().Err(err).Msg("Failed to generate password")
		c.String(http.StatusInternalServerError, "Internal server error")
		return
	}

	log.Debug().Msg("Password generated successfully")
	c.String(http.StatusOK, password)
}

func (h *passwordHandler) GenPassForMux(w http.ResponseWriter, r *http.Request) {
	log := logger.Get()
	
	password, err := h.svc.GeneratePassword()
	if err != nil {
		log.Error().Err(err).Msg("Failed to generate password")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(err.Error()))
		return
	}

	log.Debug().Msg("Password generated successfully")
	w.Write([]byte(password))
}
