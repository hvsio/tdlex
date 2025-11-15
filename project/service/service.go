package service

import (
	"context"
	"errors"
	stdHTTP "net/http"

	"github.com/labstack/echo/v4"

	ticketsHttp "tickets/http"
	"tickets/worker"
)

type Service struct {
	echoRouter  *echo.Echo
	queueWorker *worker.Worker
}

func New(
	spreadsheetsAPI worker.SpreadsheetsAPI,
	receiptsService worker.ReceiptsService,
) Service {
	queueWorker := worker.NewWorker(spreadsheetsAPI, receiptsService)
	echoRouter := ticketsHttp.NewHttpRouter(queueWorker)

	return Service{
		echoRouter:  echoRouter,
		queueWorker: queueWorker,
	}
}

func (s Service) Run(ctx context.Context) error {
	go s.queueWorker.Run(ctx)

	err := s.echoRouter.Start(":8080")
	if err != nil && !errors.Is(err, stdHTTP.ErrServerClosed) {
		return err
	}

	return nil
}
