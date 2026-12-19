package app

import (
	"context"
	"time"

	subscriptionService "github.com/Wenell09/lavendera-api/internal/subscription/service"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type App struct {
	Router              *gin.Engine
	DB                  *gorm.DB
	Logger              *logrus.Logger
	SubscriptionService subscriptionService.SubscriptionService
}

func NewApp(
	router *gin.Engine,
	db *gorm.DB,
	logger *logrus.Logger,
	subscriptionService subscriptionService.SubscriptionService,
) *App {
	return &App{
		Router:              router,
		DB:                  db,
		Logger:              logger,
		SubscriptionService: subscriptionService,
	}
}

// StartSubscriptionExpiryWorker menjalankan pengecekan berkala untuk subscription yang kedaluwarsa.
func (a *App) StartSubscriptionExpiryWorker(ctx context.Context) {
	ticker := time.NewTicker(6 * time.Hour)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				affected, err := a.SubscriptionService.ExpireOverdueSubscriptions(ctx)
				if err != nil {
					a.Logger.WithError(err).Error("failed to expire overdue subscriptions")
					continue
				}
				if affected > 0 {
					a.Logger.WithField("expired_count", affected).Info("expired overdue subscriptions")
				}
			}
		}
	}()
}
