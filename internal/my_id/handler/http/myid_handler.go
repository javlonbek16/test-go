package http

import (
	"myid-go-backend/internal/my_id/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type MyIDHandler struct {
	svc *service.MyIDService
}

// Constructor
func NewMyIDHandler(svc *service.MyIDService) *MyIDHandler {
	return &MyIDHandler{svc: svc}
}

// AccessToken handler
func (h *MyIDHandler) AccessToken(c *gin.Context) {
	result, err := h.svc.AccessToken()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Token yaratildi",
		"data":    result,
	})
}

