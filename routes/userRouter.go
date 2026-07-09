package routes

import (
	controller "golang-restaurant-management/controllers"
	"golang-restaurant-management/middleware"

	"github.com/gin-gonic/gin"
)

func UserRoutes(incomingRoutes *gin.Engine) {
	// Implementation for user routes
	incomingRoutes.GET("/users", middleware.Authentication(), controller.GetUsers())
	incomingRoutes.GET("/users/:user_id", middleware.Authentication(), controller.GetUser())
	incomingRoutes.POST("/users/signup", controller.SignUp())
	incomingRoutes.POST("/users/login", controller.Login())

}
