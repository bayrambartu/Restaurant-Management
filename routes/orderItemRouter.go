package routes

import (
	controller "golang-restaurant-management/controllers"
	"golang-restaurant-management/middleware"

	"github.com/gin-gonic/gin"
)

func OrderItemRoutes(incomingRoutes *gin.Engine) {

	incomingRoutes.GET("/orderItems", middleware.Authentication(), controller.GetOrderItems())
	incomingRoutes.GET("/orderItems/:order_item_id", middleware.Authentication(), controller.GetOrderItem())
	incomingRoutes.GET("/orderItems/order/:order_id", middleware.Authentication(), controller.GetOrderItemsByOrder())
	incomingRoutes.POST("/orderItems", middleware.Authentication(), controller.CreateOrderItem())
	incomingRoutes.PATCH("/orderItems/:order_item_id", middleware.Authentication(), controller.UpdateOrderItem())
}
