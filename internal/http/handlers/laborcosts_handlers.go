package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"mycraft-api/internal/domain/laborcosts"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type LaborcostsServiceInterface interface {
	GetAll(ctx context.Context) ([]laborcosts.Laborcost, error)
	GetByCompositeKey(ctx context.Context, productCode string, operationNum int64) (*laborcosts.Laborcost, error)
	Create(ctx context.Context, l *laborcosts.Laborcost) error
	Update(ctx context.Context, l *laborcosts.Laborcost) error
	Delete(ctx context.Context, productCode string, operationNum int64) error
}

type laborcostsHandler struct {
	service LaborcostsServiceInterface
}

func NewLaborcostsHandlers(service LaborcostsServiceInterface) *laborcostsHandler {
	return &laborcostsHandler{service: service}
}

func (h *laborcostsHandler) RegisterRoutes(r chi.Router) {
	r.Get("/", h.GetAll)
	r.Get("/{productCode}/{operationNum}", h.GetByCompositeKey)
	r.Post("/", h.Create)
	r.Put("/{productCode}/{operationNum}", h.Update)
	r.Delete("/{productCode}/{operationNum}", h.Delete)
}

func (h *laborcostsHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	laborcostsList, err := h.service.GetAll(ctx)
	if err != nil {
		log.Printf("Error getting all laborcosts: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to get laborcosts")
		return
	}
	respondJSON(w, http.StatusOK, laborcostsList)
}

func (h *laborcostsHandler) GetByCompositeKey(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	ProductCode := chi.URLParam(r, "productCode")
	OperationNumStr := chi.URLParam(r, "operationNum")

	OperationNum, err := strconv.ParseInt(OperationNumStr, 10, 64)
	if err != nil {
		log.Printf("Invalid operation number: %v", err)
		respondError(w, http.StatusBadRequest, "Invalid operation number")
		return
	}

	laborcost, err := h.service.GetByCompositeKey(ctx, ProductCode, OperationNum)
	if err != nil {
		if errors.Is(err, laborcosts.ErrLaborCostNotFound) {
			respondError(w, http.StatusNotFound, err.Error())
			return
		}

		log.Printf("Error getting laborcosts by ProductCode and OperationNum")
		respondError(w, http.StatusInternalServerError, "Failed to get laborcosts")
		return
	}

	respondJSON(w, http.StatusOK, laborcost)
}

func (h *laborcostsHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	defer r.Body.Close()

	var req laborcostCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := validateLaborcostCreateRequest(req); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	laborcost := laborcosts.Laborcost{
		ProductCode:    req.ProductCode,
		OperationNum:   req.OperationNum,
		JobCode:        req.JobCode,
		WorkerGrade:    req.WorkerGrade,
		TarrifCode:     req.TarrifCode,
		PrepTimeInMin:  req.PrepTimeInMin,
		PieceTimeInMin: req.PieceTimeInMin,
	}

	err := h.service.Create(ctx, &laborcost)
	if err != nil {
		if errors.Is(err, laborcosts.ErrLaborCostExists) {
			respondError(w, http.StatusConflict, err.Error())
			return
		}
		if errors.Is(err, laborcosts.ErrFieldIsNull) ||
			errors.Is(err, laborcosts.ErrValidationFailed) {
			respondError(w, http.StatusBadRequest, err.Error())
			return
		}
		log.Printf("Error creating laborcost: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to create laborcost")
		return
	}
	respondJSON(w, http.StatusCreated, laborcost)
}

func (h *laborcostsHandler) Update(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	defer r.Body.Close()

	ProductCode := chi.URLParam(r, "productCode")
	OperationNumStr := chi.URLParam(r, "operationNum")

	OperationNum, err := strconv.ParseInt(OperationNumStr, 10, 64)
	if err != nil {
		log.Printf("Invalid operation number: %v", err)
		respondError(w, http.StatusBadRequest, "Invalid operation number")
		return
	}

	var req laborcostUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := validateLaborcostUpdateRequest(req); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	laborcost := laborcosts.Laborcost{
		ProductCode:    ProductCode,
		OperationNum:   OperationNum,
		JobCode:        req.JobCode,
		WorkerGrade:    req.WorkerGrade,
		TarrifCode:     req.TarrifCode,
		PrepTimeInMin:  req.PrepTimeInMin,
		PieceTimeInMin: req.PieceTimeInMin,
	}

	if err := h.service.Update(ctx, &laborcost); err != nil {
		if errors.Is(err, laborcosts.ErrLaborCostNotFound) {
			respondError(w, http.StatusNotFound, err.Error())
			return
		}
		log.Printf("Error updating laborcost: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to update laborcost")
		return
	}
	respondJSON(w, http.StatusOK, laborcost)
}

func (h *laborcostsHandler) Delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	ProductCode := chi.URLParam(r, "productCode")
	OperationNumStr := chi.URLParam(r, "operationNum")

	OperationNum, err := strconv.ParseInt(OperationNumStr, 10, 64)
	if err != nil {
		log.Printf("Invalid operation number: %v", err)
		respondError(w, http.StatusBadRequest, "Invalid operation number")
		return
	}

	if err := h.service.Delete(ctx, ProductCode, OperationNum); err != nil {
		if errors.Is(err, laborcosts.ErrLaborCostNotFound) {
			respondError(w, http.StatusNotFound, err.Error())
			return
		}
		log.Printf("Error deleting laborcost: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to delete laborcost")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func validateLaborcostCreateRequest(req laborcostCreateRequest) error {
	if req.ProductCode == "" {
		return errors.New("product code is required")
	}
	if len(req.ProductCode) > 30 {
		return errors.New("product code must be 30 characters or less")
	}

	if req.OperationNum <= 0 {
		return errors.New("operation num must be greater than 0")
	}

	if req.JobCode <= 0 {
		return errors.New("job code must be greater than 0")
	}

	if req.WorkerGrade <= 0 {
		return errors.New("worker grade must be greater than 0")
	}

	if req.TarrifCode <= 0 {
		return errors.New("tarrif code must be greater than 0")
	}

	if req.PrepTimeInMin <= 0 {
		return errors.New("prep time in mins must be greater than 0")
	}

	if req.PieceTimeInMin <= 0 {
		return errors.New("piece time in mins must be greater than 0")
	}
	return nil
}

func validateLaborcostUpdateRequest(req laborcostUpdateRequest) error {
	if req.JobCode <= 0 {
		return errors.New("job code must be greater than 0")
	}

	if req.WorkerGrade <= 0 {
		return errors.New("worker grade must be greater than 0")
	}

	if req.TarrifCode <= 0 {
		return errors.New("tarrif code must be greater than 0")
	}

	if req.PrepTimeInMin <= 0 {
		return errors.New("prep time in mins must be greater than 0")
	}

	if req.PieceTimeInMin <= 0 {
		return errors.New("piece time in mins must be greater than 0")
	}

	return nil
}
