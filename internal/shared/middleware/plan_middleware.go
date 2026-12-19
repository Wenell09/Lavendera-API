package middleware

import (
	"context"
	"net/http"

	"github.com/Wenell09/lavendera-api/internal/shared/appcontext"
	"github.com/Wenell09/lavendera-api/internal/shared/apperror"
	"github.com/Wenell09/lavendera-api/internal/shared/response"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// FeatureChecker memeriksa apakah tenant berhak mengakses fitur tertentu sesuai paket aktifnya.
type FeatureChecker interface {
	CheckFeature(ctx context.Context, tenantID uuid.UUID, featureKey string) error
}

// RequireFeature memblokir akses endpoint apabila fitur belum tersedia pada paket tenant.
func RequireFeature(checker FeatureChecker, featureKey string) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID, ok := appcontext.TenantIDFromContext(c.Request.Context())
		if !ok || tenantID == uuid.Nil {
			c.AbortWithStatusJSON(
				http.StatusUnauthorized,
				response.NewResponseError(
					http.StatusUnauthorized,
					"Unauthorized",
					"Tenant ID not found in context",
				),
			)
			return
		}

		if err := checker.CheckFeature(c.Request.Context(), tenantID, featureKey); err != nil {
			apperror.NewHandleError(c, err)
			c.Abort()
			return
		}

		c.Next()
	}
}
