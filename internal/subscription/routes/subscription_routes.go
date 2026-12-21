package routes

import (
	"github.com/Wenell09/lavendera-api/internal/subscription/controller"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(publicRouter *gin.RouterGroup, adminRouter *gin.RouterGroup, staffRouter *gin.RouterGroup, ctrl controller.SubscriptionController) {
	publicRouter.GET("/plans", ctrl.GetPlans)
	publicRouter.POST("/webhooks/subscription-payment", ctrl.HandlePaymentWebhook)

	staffRouter.GET("/subscription", ctrl.GetCurrentSubscription)

	adminRouter.POST("/subscription/upgrade", ctrl.Upgrade)
	adminRouter.GET("/subscription/invoices", ctrl.GetInvoices)
	adminRouter.GET("/subscription/invoices/:invoice_number", ctrl.GetInvoiceByNumber)
	adminRouter.POST("/subscription/cancel", ctrl.CancelSubscription)
}
