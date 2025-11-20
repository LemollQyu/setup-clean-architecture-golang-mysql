package routes

import (
	"crud/cmd/app/handler"

	"github.com/gin-gonic/gin"
)

func SetupRouter(router *gin.Engine, crudHandler handler.CrudHandler) {
	router.GET("/ping", crudHandler.Ping)
}
