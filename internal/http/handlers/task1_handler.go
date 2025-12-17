package handlers

import (
	"context"
	"log"
	"mycraft-api/internal/domain/task1"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
)

type Task1ServiceInterface interface {
	GetPartsByProductSQL(ctx context.Context, productCode string) ([]task1.PartUsageInfo, error)
	GetPartsByProductORM(ctx context.Context, productCode string) ([]task1.PartUsageInfo, error)
}

type task1Handler struct {
	service Task1ServiceInterface
}

func NewTask1Handler(service Task1ServiceInterface) *task1Handler {
	return &task1Handler{service: service}
}

func (h *task1Handler) RegisterRoutes(r chi.Router) {
	r.Get("/sql/{productCode}", h.GetPartsByProductSQL)
	r.Get("/orm/{productCode}", h.GetPartsByProductORM)
}

func (h *task1Handler) GetPartsByProductSQL(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	productCode := strings.TrimSpace(chi.URLParam(r, "productCode"))
	if productCode == "" {
		respondError(w, http.StatusBadRequest, "product code is required")
		return
	}

	results, err := h.service.GetPartsByProductSQL(ctx, productCode)
	if err != nil {
		log.Printf("Error getting parts by product (SQL): %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to get parts information")
		return
	}

	respondJSON(w, http.StatusOK, results)
}

func (h *task1Handler) GetPartsByProductORM(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	productCode := strings.TrimSpace(chi.URLParam(r, "productCode"))
	if productCode == "" {
		respondError(w, http.StatusBadRequest, "product code is required")
		return
	}

	results, err := h.service.GetPartsByProductORM(ctx, productCode)
	if err != nil {
		log.Printf("Error getting parts by product (ORM): %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to get parts information")
		return
	}

	respondJSON(w, http.StatusOK, results)
}
