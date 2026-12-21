package controller

import "github.com/gin-gonic/gin"

type SubscriptionController interface {
	GetPlans(c *gin.Context)
	GetCurrentSubscription(c *gin.Context)
	Upgrade(c *gin.Context)
	GetInvoices(c *gin.Context)
	GetInvoiceByNumber(c *gin.Context)
	CancelSubscription(c *gin.Context)
	HandlePaymentWebhook(c *gin.Context)
}
