package http

import (
	"context"
	"tickets/worker"
)

type SpreadsheetsAPI interface {
	AppendRow(ctx context.Context, sheetName string, row []string) error
}

type ReceiptsService interface {
	IssueReceipt(ctx context.Context, ticketID string) error
}

type QueueWorker interface {
	Send(msgs ...worker.Message)
}

type Handler struct {
	spreadsheetsAPI SpreadsheetsAPI
	receiptsService ReceiptsService
	queueWorker     QueueWorker
}
