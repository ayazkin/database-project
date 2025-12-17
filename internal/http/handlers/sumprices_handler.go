package handlers

import (
	"context"
	"log"
	"mycraft-api/internal/domain/sumprices"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type SumpricesServiceInterface interface {
	GetSumPrice(ctx context.Context, productCode string) (*sumprices.SumPrice, error)
}

type sumpricesHandler struct {
	service SumpricesServiceInterface
}

func NewSumpricesHandlers(service SumpricesServiceInterface) *sumpricesHandler {
	return &sumpricesHandler{service: service}
}

func (h *sumpricesHandler) RegisterRoutes(r chi.Router) {
	r.Get("/", h.GetSumPrice)
}

func (h *sumpricesHandler) GetSumPrice(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	productCode := r.URL.Query().Get("product_code")
	if productCode == "" {
		respondError(w, http.StatusBadRequest, "product_code parameter is required")
		return
	}

	sumPrice, err := h.service.GetSumPrice(ctx, productCode)
	if err != nil {
		log.Printf("Error getting sum price: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to calculate sum price")
		return
	}

	respondJSON(w, http.StatusOK, sumPrice)
}
