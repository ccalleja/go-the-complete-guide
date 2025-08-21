package routes

import (
	"Rest_API/models"
	"Rest_API/utils"
	"github.com/gin-gonic/gin"
	"net/http"
)

func signup(context *gin.Context) {
	var user models.User
	err := context.ShouldBind(&user)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{
			"message": "Could not bind user for signup!",
			"error":   err.Error(),
		})
		return
	}
	err = user.Save()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"message": "Could not complete signup!",
		})
		return
	}
	context.JSON(http.StatusCreated, gin.H{
		"message": "User created successfully!",
	})
}

func login(context *gin.Context) {
	var user models.User
	err := context.ShouldBind(&user)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{
			"message": "Could not bind uer for login!",
			"error":   err.Error(),
		})
		return
	}
	err = user.ValidateCredentials()
	if err != nil {
		context.JSON(http.StatusUnauthorized, gin.H{
			"message": "Could not login user!",
			"error":   err.Error(),
		})
		return
	}
	jwtToken, err := utils.GenerateToken(user.Email, user.ID)
	if err != nil {
		context.JSON(http.StatusUnauthorized, gin.H{
			"message": "Could not login user!",
			"error":   err.Error(),
		})
		return
	}
	context.JSON(http.StatusOK, gin.H{
		"message": "Login successful!",
		"token":   jwtToken,
	})
}
