package handlers

import (
	"context"
	"log"
	"mycraft-api/internal/domain/task2"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type Task2ServiceInterface interface {
	GetOperationTimeInfo(ctx context.Context) ([]task2.OperationTimeInfo, error)
}

type task2Handler struct {
	service Task2ServiceInterface
}

func NewTask2Handler(service Task2ServiceInterface) *task2Handler {
	return &task2Handler{service: service}
}

func (h *task2Handler) RegisterRoutes(r chi.Router) {
	r.Get("/", h.GetOperationTimeInfo)
}

func (h *task2Handler) GetOperationTimeInfo(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	results, err := h.service.GetOperationTimeInfo(ctx)
	if err != nil {
		log.Printf("Error getting operation time info: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to get operation time information")
		return
	}

	respondJSON(w, http.StatusOK, results)
}
