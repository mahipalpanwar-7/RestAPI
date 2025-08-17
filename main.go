package main

import (
	"github.com/gin-gonic/gin"
	"github.com/mahipalpanwar-7/RestAPI/db"
	"github.com/mahipalpanwar-7/RestAPI/routes"
)

func main() {
	db.InitDB()
	server := gin.Default() // built in middleware and logger
	routes.RegisterRoutes(server)
	server.Run(":8080") // for starting , port for listening incoming requests

}
