package http

import (
	"tickets/worker"
)

type Handler struct {
	queueWorker *worker.Worker
}
