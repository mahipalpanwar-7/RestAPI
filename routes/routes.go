package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/mahipalpanwar-7/RestAPI/middlewares"
)

func RegisterRoutes(server *gin.Engine) {
	server.GET("/events", getEvents)    // handling incoming get request   // these are routes
	server.GET("/events/:id", getEvent) //  geting single event

	authenticated := server.Group("/")
	authenticated.Use(middlewares.Authenticate)
	authenticated.POST("/events", CreateEvent)
	authenticated.PUT("/events/:id", UpdateEvent)
	authenticated.DELETE("/events/:id", DeleteEvent)

	server.POST("/signup", signup)
	server.POST("/login", login)

}

/*1. way
server.POST("/events", middlewares.Authentication,CreateEvent)
if we use this type then have to define for all specific
*/

/*2.way

authenticated := server.group("/")
authenticated.Use(middlewares.Authenticate)
authenticated.POST("/events", CreateEvent)

*/
