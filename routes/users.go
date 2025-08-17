package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mahipalpanwar-7/RestAPI/models"
	"github.com/mahipalpanwar-7/RestAPI/utils"
)

func signup(context *gin.Context) {
	var user models.User

	err := context.ShouldBindJSON(&user)
	if err != nil { // some data will be missing or binding data will be fail
		context.JSON(http.StatusBadRequest, gin.H{
			"message": "could not parse request data",
			"error":   err.Error(), // <-- This will tell us exactly what's wrong
		})
	}

	err = user.Save()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not save user"})
	}

	context.JSON(http.StatusCreated, gin.H{"message": "user created sucessfully"})

}

func login(context *gin.Context) {
	var user models.User
	err := context.ShouldBindJSON(&user)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "could not parse request data"})
		return
	}

	err = user.ValidateCredentials()
	if err != nil {
		context.JSON(http.StatusUnauthorized, gin.H{"message": "could not authenticate user."})
		return
	}

	token, err := utils.GenerateToken(user.Email, user.ID)
	if err != nil {
		context.JSON(http.StatusUnauthorized, gin.H{"message": "could not authenticate user."})
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "Login sucessfully", "token": token})
}
