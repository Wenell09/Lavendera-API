package controller

import (
	"io"
	"math"
	"net/http"
	"strconv"

	"github.com/Wenell09/lavendera-api/internal/shared/appcontext"
	"github.com/Wenell09/lavendera-api/internal/shared/apperror"
	"github.com/Wenell09/lavendera-api/internal/shared/response"
	"github.com/Wenell09/lavendera-api/internal/subscription/dto"
	"github.com/Wenell09/lavendera-api/internal/subscription/service"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

type SubscriptionControllerImpl struct {
	Service   service.SubscriptionService
	Validator *validator.Validate
}

func NewSubscriptionController(svc service.SubscriptionService, validator *validator.Validate) SubscriptionController {
	return &SubscriptionControllerImpl{
		Service:   svc,
		Validator: validator,
	}
}

func (ctrl *SubscriptionControllerImpl) GetPlans(c *gin.Context) {
	plans, err := ctrl.Service.GetPlans(c.Request.Context())
	if err != nil {
		apperror.NewHandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.NewResponseSuccess(http.StatusOK, "plans retrieved successfully", plans, response.ResponseMeta{}))
}

func (ctrl *SubscriptionControllerImpl) GetCurrentSubscription(c *gin.Context) {
	tenantID, ok := appcontext.TenantIDFromContext(c.Request.Context())
	if !ok || tenantID == uuid.Nil {
		apperror.NewHandleError(c, apperror.UnauthorizedError{Msg: "tenant_id tidak ditemukan dalam context"})
		return
	}

	sub, err := ctrl.Service.GetCurrentSubscription(c.Request.Context(), tenantID)
	if err != nil {
		apperror.NewHandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.NewResponseSuccess(http.StatusOK, "subscription retrieved successfully", sub, response.ResponseMeta{}))
}

func (ctrl *SubscriptionControllerImpl) Upgrade(c *gin.Context) {
	tenantID, ok := appcontext.TenantIDFromContext(c.Request.Context())
	if !ok || tenantID == uuid.Nil {
		apperror.NewHandleError(c, apperror.UnauthorizedError{Msg: "tenant_id tidak ditemukan dalam context"})
		return
	}

	var req dto.UpgradeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperror.NewHandleError(c, apperror.ValidationError{Msg: "invalid request body"})
		return
	}
	if err := ctrl.Validator.Struct(req); err != nil {
		if ve, ok := err.(validator.ValidationErrors); ok {
			apperror.NewHandleError(c, apperror.NewFieldError(ve))
			return
		}
		apperror.NewHandleError(c, err)
		return
	}

	res, err := ctrl.Service.Upgrade(c.Request.Context(), tenantID, req)
	if err != nil {
		apperror.NewHandleError(c, err)
		return
	}
	c.JSON(http.StatusCreated, response.NewResponseSuccess(http.StatusCreated, "invoice created", res, response.ResponseMeta{}))
}

func (ctrl *SubscriptionControllerImpl) GetInvoices(c *gin.Context) {
	tenantID, ok := appcontext.TenantIDFromContext(c.Request.Context())
	if !ok || tenantID == uuid.Nil {
		apperror.NewHandleError(c, apperror.UnauthorizedError{Msg: "tenant_id tidak ditemukan dalam context"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	filter := dto.InvoiceFilter{
		Page:  page,
		Limit: limit,
	}

	invoices, total, err := ctrl.Service.GetInvoices(c.Request.Context(), tenantID, filter)
	if err != nil {
		apperror.NewHandleError(c, err)
		return
	}

	totalPages := int(math.Ceil(float64(total) / float64(filter.Limit)))
	meta := response.ResponseMeta{
		Pagination: map[string]interface{}{
			"page":        filter.Page,
			"limit":       filter.Limit,
			"total":       total,
			"total_pages": totalPages,
		},
	}
	c.JSON(http.StatusOK, response.NewResponseSuccess(http.StatusOK, "invoices retrieved successfully", invoices, meta))
}

func (ctrl *SubscriptionControllerImpl) GetInvoiceByNumber(c *gin.Context) {
	tenantID, ok := appcontext.TenantIDFromContext(c.Request.Context())
	if !ok || tenantID == uuid.Nil {
		apperror.NewHandleError(c, apperror.UnauthorizedError{Msg: "tenant_id tidak ditemukan dalam context"})
		return
	}

	invoiceNumber := c.Param("invoice_number")
	if invoiceNumber == "" {
		apperror.NewHandleError(c, apperror.ValidationError{Msg: "invoice_number is required"})
		return
	}

	inv, err := ctrl.Service.GetInvoiceByNumber(c.Request.Context(), tenantID, invoiceNumber)
	if err != nil {
		apperror.NewHandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.NewResponseSuccess(http.StatusOK, "invoice retrieved successfully", inv, response.ResponseMeta{}))
}

func (ctrl *SubscriptionControllerImpl) CancelSubscription(c *gin.Context) {
	tenantID, ok := appcontext.TenantIDFromContext(c.Request.Context())
	if !ok || tenantID == uuid.Nil {
		apperror.NewHandleError(c, apperror.UnauthorizedError{Msg: "tenant_id tidak ditemukan dalam context"})
		return
	}

	res, err := ctrl.Service.CancelSubscription(c.Request.Context(), tenantID)
	if err != nil {
		apperror.NewHandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.NewResponseSuccess(http.StatusOK, "subscription canceled successfully", res, response.ResponseMeta{}))
}

func (ctrl *SubscriptionControllerImpl) HandlePaymentWebhook(c *gin.Context) {
	rawBody, err := io.ReadAll(c.Request.Body)
	if err != nil {
		apperror.NewHandleError(c, apperror.ValidationError{Msg: "failed to read request body"})
		return
	}

	if err := ctrl.Service.HandlePaymentWebhook(c.Request.Context(), rawBody); err != nil {
		apperror.NewHandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.NewResponseSuccess(http.StatusOK, "webhook processed", nil, response.ResponseMeta{}))
}
