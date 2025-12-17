package handlers

import (
	"context"
	"log"
	"mycraft-api/internal/domain/task3"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type Task3ServiceInterface interface {
	GetTask3ProductCodes(ctx context.Context) ([]task3.Task3ProductCodes, error)
	GetTask3ProductCodesORM(ctx context.Context) ([]task3.Task3ProductCodes, error)
}

type task3Handler struct {
	service Task3ServiceInterface
}

func NewTask3Handler(service Task3ServiceInterface) *task3Handler {
	return &task3Handler{service: service}
}

func (h *task3Handler) RegisterRoutes(r chi.Router) {
	r.Get("/sql", h.GetTask3ProductCodes)
	r.Get("/orm", h.GetTask3ProductCodesORM)
}
func (h *task3Handler) GetTask3ProductCodes(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	productCodes, err := h.service.GetTask3ProductCodes(ctx)
	if err != nil {
		log.Printf("Error getting all parts: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to get task3ProductCodes")
		return
	}

	if productCodes == nil {
		productCodes = []task3.Task3ProductCodes{}
	}

	respondJSON(w, http.StatusOK, productCodes)
}

func (h *task3Handler) GetTask3ProductCodesORM(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	productCodes, err := h.service.GetTask3ProductCodesORM(ctx)
	if err != nil {
		log.Printf("Error getting all parts: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to get task3ProductCodes")
		return
	}

	if productCodes == nil {
		productCodes = []task3.Task3ProductCodes{}
	}

	respondJSON(w, http.StatusOK, productCodes)
}
