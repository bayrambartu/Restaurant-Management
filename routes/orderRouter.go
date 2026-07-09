package routes

import (
	controller "golang-restaurant-management/controllers"
	"golang-restaurant-management/middleware"

	"github.com/gin-gonic/gin"
)

func OrderRoutes(incomingRoutes *gin.Engine) {

	incomingRoutes.GET("/orders", middleware.Authentication(), controller.GetOrders())
	incomingRoutes.GET("/orders/:order_id", middleware.Authentication(), controller.GetOrder())
	incomingRoutes.POST("/orders", middleware.Authentication(), controller.CreateOrder())
	incomingRoutes.PATCH("/orders/:order_id", middleware.Authentication(), controller.UpdateOrder())
}
