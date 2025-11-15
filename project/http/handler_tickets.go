package http

import (
	"net/http"
	"tickets/worker"

	"github.com/labstack/echo/v4"
)

type ticketsConfirmationRequest struct {
	Tickets []string `json:"tickets"`
}

func (h Handler) PostTicketsConfirmation(c echo.Context) error {
	var request ticketsConfirmationRequest
	err := c.Bind(&request)
	if err != nil {
		return err
	}

	for _, ticketId := range request.Tickets {
		h.queueWorker.Send(worker.Message{Task: worker.TaskAppendToTracker, TicketID: ticketId})
		h.queueWorker.Send(worker.Message{Task: worker.TaskIssueReceipt, TicketID: ticketId})
	}

	return c.NoContent(http.StatusOK)
}
