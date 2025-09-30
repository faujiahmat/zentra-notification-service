package restful

import (
	"github.com/faujiahmat/zentra-notification-service/src/core/restful/handler"
	"github.com/faujiahmat/zentra-notification-service/src/core/restful/middleware"
	"github.com/faujiahmat/zentra-notification-service/src/core/restful/server"
	"github.com/faujiahmat/zentra-notification-service/src/interface/service"
)

func InitServer(ns service.Notification) *server.Restful {
	notifHandler := handler.NewNotificationRESTful(ns)
	middleware := middleware.New()

	restfulServer := server.NewRestful(notifHandler, middleware)
	return restfulServer
}
