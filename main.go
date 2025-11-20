package main

import (
	"crud/cmd/app/handler"
	"crud/cmd/app/resource"
	"crud/config"
	"crud/infrastructure/log"
	"crud/routes"
	"fmt"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.LoadConfig()
	resource.InitDB(&cfg)

	log.SetupLogger()

	crudHandler := handler.NewCrudHandler()

	port := cfg.App.Port
	router := gin.Default()
	routes.SetupRouter(router, *crudHandler)
	router.Run(":" + port)

	fmt.Println(cfg)

}
