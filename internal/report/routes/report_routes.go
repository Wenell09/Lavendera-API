package routes

import (
	"github.com/Wenell09/lavendera-api/internal/report/controller"
	"github.com/Wenell09/lavendera-api/internal/shared/middleware"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(staffRouter *gin.RouterGroup, controller controller.ReportController, featureChecker middleware.FeatureChecker) {
	staffRouter.GET("/dashboard", controller.GetDashboard)
	staffRouter.GET("/reports/financial", middleware.RequireFeature(featureChecker, "financial_report"), controller.GetFinancialReport)
}
