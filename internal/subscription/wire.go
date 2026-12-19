package subscription

import (
	"github.com/Wenell09/lavendera-api/internal/shared/config"
	"github.com/Wenell09/lavendera-api/internal/subscription/controller"
	"github.com/Wenell09/lavendera-api/internal/subscription/gateway"
	"github.com/Wenell09/lavendera-api/internal/subscription/repository"
	"github.com/Wenell09/lavendera-api/internal/subscription/service"
	"github.com/google/wire"
)

var WireSet = wire.NewSet(
	config.NewMidtransConfig,
	gateway.NewMidtransGateway,
	repository.NewSubscriptionRepository,
	service.NewSubscriptionService,
	controller.NewSubscriptionController,
)
