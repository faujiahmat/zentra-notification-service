package service

import (
	"context"

	"github.com/faujiahmat/zentra-notification-service/src/model/entity"
)

type Notification interface {
	Midtrans(ctx context.Context, data *entity.Transaction)
	Shipper(ctx context.Context, data *entity.Shipper)
}
