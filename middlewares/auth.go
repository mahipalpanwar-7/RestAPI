package middlewares

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mahipalpanwar-7/RestAPI/utils"
)

func Authenticate(context *gin.Context) {
	// jwt logic
	token := context.Request.Header.Get("Authorization")

	if token == "" {
		context.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "Not authorized user"})
		return
	}

	userId, err := utils.VerifyToken(token)
	if err != nil {
		context.JSON(http.StatusUnauthorized, gin.H{"message": "Not authorized user yet"})
		return
	}

	context.Set("userId", userId) // allow us to set some data to this context
	context.Next()                // for next requests
}
