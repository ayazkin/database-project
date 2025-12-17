package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"mycraft-api/internal/domain/partsassembly"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type PartsassemblyServiceInterface interface {
	GetAll(ctx context.Context) ([]partsassembly.Partsassembly, error)
	GetByCompositeKey(ctx context.Context, productCode string, partCode string, operationNum int64) (*partsassembly.Partsassembly, error)
	Create(ctx context.Context, p *partsassembly.Partsassembly) error
	Update(ctx context.Context, p *partsassembly.Partsassembly) error
	Delete(ctx context.Context, productCode string, partCode string, operationNum int64) error
}

type partsassemblyHandler struct {
	service PartsassemblyServiceInterface
}

func NewPartsassemblyHandler(svc PartsassemblyServiceInterface) *partsassemblyHandler {
	return &partsassemblyHandler{service: svc}
}

func (h *partsassemblyHandler) RegisterRoutes(r chi.Router) {
	r.Get("/", h.GetAll)
	r.Get("/{productCode}/{partCode}/{operationNum}", h.GetByCompositeKey)
	r.Post("/", h.Create)
	r.Put("/{productCode}/{partCode}/{operationNum}", h.Update)
	r.Delete("/{productCode}/{partCode}/{operationNum}", h.Delete)
}

func (h *partsassemblyHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	partsassemblyList, err := h.service.GetAll(ctx)
	if err != nil {
		log.Printf("Error getting all partsassembly: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to get partsassembly")
		return
	}
	respondJSON(w, http.StatusOK, partsassemblyList)
}

func (h *partsassemblyHandler) GetByCompositeKey(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	productCode := chi.URLParam(r, "productCode")
	partCode := chi.URLParam(r, "partCode")
	operationNumStr := chi.URLParam(r, "operationNum")
	operationNum, err := strconv.ParseInt(operationNumStr, 10, 64)
	if err != nil {
		log.Printf("Invalid operation number: %v", err)
		respondError(w, http.StatusBadRequest, "Invalid operation number")
		return
	}

	p, err := h.service.GetByCompositeKey(ctx, productCode, partCode, operationNum)
	if err != nil {
		if errors.Is(err, partsassembly.ErrPartsassemblyNotFound) {
			respondError(w, http.StatusNotFound, err.Error())
			return
		}

		log.Printf("Error getting partsassembly by ProductCode, PartCode and OperationNum")
		respondError(w, http.StatusInternalServerError, "Failed to get partsassembly")
		return
	}

	respondJSON(w, http.StatusOK, p)
}

func (h *partsassemblyHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	defer r.Body.Close()

	var req partsassemblyCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := validatePartsassemblyCreateRequest(req); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	p := partsassembly.Partsassembly{
		ProductCode:     req.ProductCode,
		PartCode:        req.PartCode,
		OperationNum:    req.OperationNum,
		QuantityPerOper: req.QuantityPerOper,
	}

	err := h.service.Create(ctx, &p)
	if err != nil {
		if errors.Is(err, partsassembly.ErrPartsassemblyExists) {
			respondError(w, http.StatusConflict, err.Error())
			return
		}
		if errors.Is(err, partsassembly.ErrFieldIsNull) ||
			errors.Is(err, partsassembly.ErrValidationFailed) {
			respondError(w, http.StatusBadRequest, err.Error())
			return
		}
		log.Printf("Error creating partsassembly: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to create partsassembly")
		return
	}
	respondJSON(w, http.StatusCreated, p)
}

func (h *partsassemblyHandler) Update(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	defer r.Body.Close()

	productCode := chi.URLParam(r, "productCode")
	partCode := chi.URLParam(r, "partCode")
	operationNumStr := chi.URLParam(r, "operationNum")
	operationNum, err := strconv.ParseInt(operationNumStr, 10, 64)
	if err != nil {
		log.Printf("Invalid operation number: %v", err)
		respondError(w, http.StatusBadRequest, "Invalid operation number")
		return
	}

	var req partsassemblyUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := validatePartsassemblyUpdateRequest(req); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	p := partsassembly.Partsassembly{
		ProductCode:     productCode,
		PartCode:        partCode,
		OperationNum:    operationNum,
		QuantityPerOper: req.QuantityPerOper,
	}
	if err := h.service.Update(ctx, &p); err != nil {
		if errors.Is(err, partsassembly.ErrPartsassemblyNotFound) {
			respondError(w, http.StatusNotFound, err.Error())
			return
		}
		log.Printf("Error updating partsassembly: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to update partsassembly")
		return
	}

	respondJSON(w, http.StatusOK, p)
}

func (h *partsassemblyHandler) Delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	productCode := chi.URLParam(r, "productCode")
	partCode := chi.URLParam(r, "partCode")
	operationNumStr := chi.URLParam(r, "operationNum")
	operationNum, err := strconv.ParseInt(operationNumStr, 10, 64)
	if err != nil {
		log.Printf("Invalid operation number: %v", err)
		respondError(w, http.StatusBadRequest, "Invalid operation number")
		return
	}

	if err := h.service.Delete(ctx, productCode, partCode, operationNum); err != nil {
		if errors.Is(err, partsassembly.ErrPartsassemblyNotFound) {
			respondError(w, http.StatusNotFound, err.Error())
			return
		}
		log.Printf("Error deleting partsassembly: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to delete partsassembly")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func validatePartsassemblyCreateRequest(req partsassemblyCreateRequest) error {
	if req.ProductCode == "" {
		return errors.New("product code is required")
	}
	if len(req.ProductCode) > 30 {
		return errors.New("product code must be 30 characters or less")
	}

	if req.PartCode == "" {
		return errors.New("part code is required")
	}
	if len(req.PartCode) > 30 {
		return errors.New("part code must be 30 characters or less")
	}

	if req.OperationNum <= 0 {
		return errors.New("operation num must be greater than 0")
	}

	if req.QuantityPerOper <= 0 {
		return errors.New("quantity per oper must be greater than 0")
	}

	return nil
}

func validatePartsassemblyUpdateRequest(req partsassemblyUpdateRequest) error {
	if req.QuantityPerOper <= 0 {
		return errors.New("quantity per oper must be greater than 0")
	}

	return nil
}
