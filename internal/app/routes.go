package app

import (
	"net/http"

	authController "github.com/Wenell09/lavendera-api/internal/auth/controller"
	authRoutes "github.com/Wenell09/lavendera-api/internal/auth/routes"
	customerController "github.com/Wenell09/lavendera-api/internal/customer/controller"
	customerRoutes "github.com/Wenell09/lavendera-api/internal/customer/routes"
	discountController "github.com/Wenell09/lavendera-api/internal/discount/controller"
	discountRoutes "github.com/Wenell09/lavendera-api/internal/discount/routes"
	orderController "github.com/Wenell09/lavendera-api/internal/order/controller"
	orderRoutes "github.com/Wenell09/lavendera-api/internal/order/routes"
	OutletController "github.com/Wenell09/lavendera-api/internal/outlet/controller"
	OutletRoutes "github.com/Wenell09/lavendera-api/internal/outlet/routes"
	outletPaymentMethodController "github.com/Wenell09/lavendera-api/internal/outlet_payment_method/controller"
	outletPaymentMethodRoutes "github.com/Wenell09/lavendera-api/internal/outlet_payment_method/routes"
	outletUserController "github.com/Wenell09/lavendera-api/internal/outlet_user/controller"
	outletUserRoutes "github.com/Wenell09/lavendera-api/internal/outlet_user/routes"
	profileController "github.com/Wenell09/lavendera-api/internal/profile/controller"
	profileRoutes "github.com/Wenell09/lavendera-api/internal/profile/routes"
	reportController "github.com/Wenell09/lavendera-api/internal/report/controller"
	reportRoutes "github.com/Wenell09/lavendera-api/internal/report/routes"
	serviceController "github.com/Wenell09/lavendera-api/internal/service/controller"
	serviceRoutes "github.com/Wenell09/lavendera-api/internal/service/routes"
	serviceCategoryController "github.com/Wenell09/lavendera-api/internal/service_category/controller"
	serviceCategoryRoutes "github.com/Wenell09/lavendera-api/internal/service_category/routes"
	"github.com/Wenell09/lavendera-api/internal/shared/config"
	"github.com/Wenell09/lavendera-api/internal/shared/middleware"
	subscriptionController "github.com/Wenell09/lavendera-api/internal/subscription/controller"
	subscriptionRoutes "github.com/Wenell09/lavendera-api/internal/subscription/routes"
	subscriptionService "github.com/Wenell09/lavendera-api/internal/subscription/service"
	tenantController "github.com/Wenell09/lavendera-api/internal/tenant/controller"
	tenantRoutes "github.com/Wenell09/lavendera-api/internal/tenant/routes"
	userController "github.com/Wenell09/lavendera-api/internal/user/controller"
	userRoutes "github.com/Wenell09/lavendera-api/internal/user/routes"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func NewRouter(
	authController authController.AuthController,
	serviceCategoryController serviceCategoryController.ServiceCategoryController,
	serviceController serviceController.ServiceController,
	discountController discountController.DiscountController,
	customerController customerController.CustomerController,
	outletController OutletController.OutletController,
	outletPaymentMethodController outletPaymentMethodController.OutletPaymentMethodController,
	userController userController.UserController,
	outletUserController outletUserController.OutletUserController,
	tenantController tenantController.TenantController,
	orderController orderController.OrderController,
	reportController reportController.ReportController,
	profileController profileController.ProfileController,
	subscriptionController subscriptionController.SubscriptionController,
	subscriptionService subscriptionService.SubscriptionService,
	jwtConfig config.JWTConfig,
	logger *logrus.Logger,
) *gin.Engine {
	r := gin.New()
	r.Use(middleware.LoggerMiddleware(logger))
	r.Use(gin.Recovery())
	r.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "success",
			"message": "Lavendera API Gateway is running 🚀",
		})
	})
	api := r.Group("/api/v1")
	// Route public
	publicGroup := api.Group("")
	authRoutes.RegisterRoutes(publicGroup, authController)
	// Route protected
	protectedGroup := api.Group("")
	protectedGroup.Use(middleware.JWTMiddleware(jwtConfig))
	// Registrasi fitur yang membutuhkan autentikasi
	// Route khusus admin
	adminGroup := protectedGroup.Group("")
	adminGroup.Use(middleware.RequireRole("ADMIN"))
	// route khusus admin + staff
	staffGroup := protectedGroup.Group("")
	staffGroup.Use(middleware.RequireRole("ADMIN", "STAFF"))
	OutletRoutes.RegisterRoutes(adminGroup, outletController)
	serviceCategoryRoutes.RegisterRoutes(adminGroup, staffGroup, serviceCategoryController)
	serviceRoutes.RegisterRoutes(adminGroup, staffGroup, serviceController)
	discountRoutes.RegisterRoutes(adminGroup, staffGroup, discountController, subscriptionService)
	customerRoutes.RegisterRoutes(staffGroup, customerController)
	userRoutes.RegisterRoutes(adminGroup, userController)
	outletUserRoutes.RegisterRoutes(adminGroup, staffGroup, outletUserController)
	outletPaymentMethodRoutes.RegisterRoutes(adminGroup, staffGroup, outletPaymentMethodController, subscriptionService)
	tenantRoutes.RegisterRoutes(adminGroup, tenantController)
	orderRoutes.RegisterRoutes(publicGroup, staffGroup, orderController)
	reportRoutes.RegisterRoutes(staffGroup, reportController, subscriptionService)
	profileRoutes.RegisterRoutes(staffGroup, profileController)
	subscriptionRoutes.RegisterRoutes(publicGroup, adminGroup, staffGroup, subscriptionController)
	return r
}
