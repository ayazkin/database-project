package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"mycraft-api/internal/domain/parts"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type PartsServiceInterface interface {
	GetAll(ctx context.Context) ([]parts.Part, error)
	GetByID(ctx context.Context, id int64) (*parts.Part, error)
	Create(ctx context.Context, p *parts.Part) (int64, error)
	Update(ctx context.Context, p *parts.Part) error
	Delete(ctx context.Context, id int64) error
}

type partsHandler struct {
	service PartsServiceInterface
}

func NewPartsHandlers(service PartsServiceInterface) *partsHandler {
	return &partsHandler{service: service}
}

func (h *partsHandler) RegisterRoutes(r chi.Router) {
	r.Get("/", h.GetAll)
	r.Get("/{id}", h.GetByID)
	r.Post("/", h.Create)
	r.Put("/{id}", h.Update)
	r.Delete("/{id}", h.Delete)
}

func (h *partsHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	partsList, err := h.service.GetAll(ctx)
	if err != nil {
		log.Printf("Error getting all parts: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to get parts")
		return
	}

	respondJSON(w, http.StatusOK, partsList)
}

func (h *partsHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		log.Printf("Invalid part ID: %v", err)
		respondError(w, http.StatusBadRequest, "Invalid part ID")
		return
	}

	part, err := h.service.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, parts.ErrPartNotFound) {
			respondError(w, http.StatusNotFound, err.Error())
			return
		}

		log.Printf("Error getting part by ID: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to get part")
		return
	}

	respondJSON(w, http.StatusOK, part)
}

func (h *partsHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	defer r.Body.Close()
	// запихнули в req тело джейсона
	var req partRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Валидация
	if req.PartCode == "" || req.PartType == "" || req.PartName == "" || req.Unit == "" {
		respondError(w, http.StatusBadRequest, "All fields are required")
		return
	}
	if req.PlanPrice <= 0 {
		respondError(w, http.StatusBadRequest, "Plan price must be greater than 0")
		return
	}

	part := &parts.Part{
		PartCode:  req.PartCode,
		PartType:  req.PartType,
		PartName:  req.PartName,
		Unit:      req.Unit,
		PlanPrice: req.PlanPrice,
	}

	id, err := h.service.Create(ctx, part)
	if err != nil {
		if errors.Is(err, parts.ErrPartCodeExists) {
			respondError(w, http.StatusConflict, err.Error())
			return
		}

		if errors.Is(err, parts.ErrInvalidPartCode) ||
			errors.Is(err, parts.ErrInvalidPartName) ||
			errors.Is(err, parts.ErrInvalidPlanPrice) ||
			errors.Is(err, parts.ErrInvalidUnit) ||
			errors.Is(err, parts.ErrInvalidPartType) {
			respondError(w, http.StatusBadRequest, err.Error())
			return
		}
		log.Printf("Error creating part: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to create part")
		return
	}

	part.PartID = id
	respondJSON(w, http.StatusCreated, part)
}

func (h *partsHandler) Update(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid part ID")
		return
	}

	var req partRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	defer r.Body.Close()

	//Валидация
	if req.PartCode == "" || req.PartType == "" || req.PartName == "" || req.Unit == "" {
		respondError(w, http.StatusBadRequest, "All fields are required")
		return
	}
	if req.PlanPrice <= 0 {
		respondError(w, http.StatusBadRequest, "Plan price must be greater than 0")
		return
	}

	part := &parts.Part{
		PartID:    id,
		PartCode:  req.PartCode,
		PartType:  req.PartType,
		PartName:  req.PartName,
		Unit:      req.Unit,
		PlanPrice: req.PlanPrice,
	}

	err = h.service.Update(ctx, part)
	if err != nil {
		if errors.Is(err, parts.ErrPartNotFound) {
			respondError(w, http.StatusNotFound, err.Error())
			return
		}
		log.Printf("Error updating part: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to update part")
		return
	}

	respondJSON(w, http.StatusOK, part)
}

func (h *partsHandler) Delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid part ID")
		return
	}

	err = h.service.Delete(ctx, id)
	if err != nil {
		if errors.Is(err, parts.ErrPartNotFound) {
			respondError(w, http.StatusNotFound, err.Error())
			return
		}
		log.Printf("Error deleting part: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to delete part")
		return
	}

}
