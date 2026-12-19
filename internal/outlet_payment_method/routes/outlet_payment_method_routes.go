package routes

import (
	"github.com/Wenell09/lavendera-api/internal/outlet_payment_method/controller"
	"github.com/Wenell09/lavendera-api/internal/shared/middleware"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(adminRouter *gin.RouterGroup, staffRouter *gin.RouterGroup, controller controller.OutletPaymentMethodController, featureChecker middleware.FeatureChecker) {
	adminOutletPaymentMethods := adminRouter.Group("/outlets/:id/payment-methods")
	adminOutletPaymentMethods.Use(middleware.RequireFeature(featureChecker, "outlet_payment_method"))
	adminOutletPaymentMethods.POST("", controller.Create)
	adminOutletPaymentMethods.PATCH("/:payment_method_id", controller.Update)
	adminOutletPaymentMethods.DELETE("/:payment_method_id", controller.Delete)
	adminOutletPaymentMethods.POST("/:payment_method_id/qr-image", controller.UploadQRImage)
	adminOutletPaymentMethods.DELETE("/:payment_method_id/qr-image", controller.DeleteQRImage)

	staffOutletPaymentMethods := staffRouter.Group("/outlets/:id/payment-methods")
	staffOutletPaymentMethods.GET("", controller.FindAll)
	staffOutletPaymentMethods.GET("/:payment_method_id", controller.FindByID)
}
