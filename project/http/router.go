package http

import (
	libHttp "github.com/ThreeDotsLabs/go-event-driven/v2/common/http"
	"github.com/labstack/echo/v4"
)

func NewHttpRouter(
	queueWorker QueueWorker,
) *echo.Echo {
	e := libHttp.NewEcho()

	handler := Handler{
		queueWorker: queueWorker,
	}

	e.POST("/tickets-confirmation", handler.PostTicketsConfirmation)

	return e
}
