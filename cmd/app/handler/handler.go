package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type CrudHandler struct {
}

func NewCrudHandler() *CrudHandler {
	return &CrudHandler{}
}

func (h *CrudHandler) Ping(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "status OK",
	})
}
