package routes

import (
	controller "golang-restaurant-management/controllers"
	"golang-restaurant-management/middleware"

	"github.com/gin-gonic/gin"
)

func MenuRoutes(incomingRoutes *gin.Engine) {

	incomingRoutes.GET("/menus", middleware.Authentication(), controller.GetMenus())
	incomingRoutes.GET("/menus/:menu_id", middleware.Authentication(), controller.GetMenu())
	incomingRoutes.POST("/menus", middleware.Authentication(), controller.CreateMenu())
	incomingRoutes.PATCH("/menus/:menu_id", middleware.Authentication(), controller.UpdateMenu())
	incomingRoutes.DELETE("/menus/:menu_id", middleware.Authentication(), controller.DeleteMenu())

}
