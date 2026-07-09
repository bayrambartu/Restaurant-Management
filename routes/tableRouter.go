package routes

import (
	controller "golang-restaurant-management/controllers"
	"golang-restaurant-management/middleware"

	"github.com/gin-gonic/gin"
)

func TableRoutes(incomingRoutes *gin.Engine) {

	incomingRoutes.GET("/tables", middleware.Authentication(), controller.GetTables())
	incomingRoutes.GET("/tables/:table_id", middleware.Authentication(), controller.GetTable())
	incomingRoutes.POST("/tables", middleware.Authentication(), controller.CreateTable())
	incomingRoutes.PATCH("/tables/:table_id", middleware.Authentication(), controller.UpdateTable())
	incomingRoutes.DELETE("/tables/:table_number", middleware.Authentication(), controller.DeleteTable())
}
