package routes

import (
	controller "golang-restaurant-management/controllers"
	"golang-restaurant-management/middleware"

	"github.com/gin-gonic/gin"
)

func FoodRoutes(incomingRoutes *gin.Engine) {
	incomingRoutes.GET("/foods", middleware.Authentication(), controller.GetFoods())
	incomingRoutes.GET("/foods/:food_id", middleware.Authentication(), controller.GetFood())
	incomingRoutes.POST("/foods", middleware.Authentication(), controller.CreateFood())
	incomingRoutes.PATCH("/foods/:food_id", middleware.Authentication(), controller.UpdateFood())
	incomingRoutes.DELETE("/foods/:food_id", middleware.Authentication(), controller.DeleteFood())
}
