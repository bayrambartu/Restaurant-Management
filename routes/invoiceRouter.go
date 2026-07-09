package routes

import (
	controller "golang-restaurant-management/controllers"
	"golang-restaurant-management/middleware"

	"github.com/gin-gonic/gin"
)

func InvoiceRoutes(incomingRoutes *gin.Engine) {

	incomingRoutes.GET("/invoices", middleware.Authentication(), controller.GetInvoices())
	incomingRoutes.GET("/invoices/:invoice_id", middleware.Authentication(), controller.GetInvoice())
	incomingRoutes.POST("/invoices", middleware.Authentication(), controller.CreateInvoice())
	incomingRoutes.PATCH("/invoices/:invoice_id", middleware.Authentication(), controller.UpdateInvoice())

}
