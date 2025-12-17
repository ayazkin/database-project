package handlers

import (
	"context"
	"log"
	"mycraft-api/internal/domain/productassemblylabor"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type ProductAssemblyLaborServiceInterface interface {
	GetAll(ctx context.Context) ([]productassemblylabor.ProductAssemblyLabor, error)
	GetByProductCode(ctx context.Context, productCode string) ([]productassemblylabor.ProductAssemblyLabor, error)
}

type productAssemblyLaborHandler struct {
	service ProductAssemblyLaborServiceInterface
}

func NewProductAssemblyLaborHandler(service ProductAssemblyLaborServiceInterface) *productAssemblyLaborHandler {
	return &productAssemblyLaborHandler{service: service}
}

func (h *productAssemblyLaborHandler) RegisterRoutes(r chi.Router) {
	r.Get("/", h.GetAll)
	r.Get("/{productCode}", h.GetByProductCode)
}

func (h *productAssemblyLaborHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	results, err := h.service.GetAll(ctx)
	if err != nil {
		log.Printf("Error getting all product assembly labor: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to get product assembly labor data")
		return
	}

	respondJSON(w, http.StatusOK, results)
}

func (h *productAssemblyLaborHandler) GetByProductCode(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	productCode := chi.URLParam(r, "productCode")
	if productCode == "" {
		respondError(w, http.StatusBadRequest, "product code is required")
		return
	}

	results, err := h.service.GetByProductCode(ctx, productCode)
	if err != nil {
		log.Printf("Error getting product assembly labor by product code: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to get product assembly labor data")
		return
	}

	respondJSON(w, http.StatusOK, results)
}
