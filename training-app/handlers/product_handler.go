package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"

	"training-app/models"
	"training-app/services"
	"training-app/utils"
)

type ProductHandler struct {
	service *services.ProductService
}

func NewProductHandler(service *services.ProductService) *ProductHandler {
	return &ProductHandler{service: service}
}

func RegisterProductRoutes(router *mux.Router, handler *ProductHandler) {
	router.HandleFunc("/products", handler.Create).Methods(http.MethodPost)
	router.HandleFunc("/products", handler.List).Methods(http.MethodGet)
	router.HandleFunc("/products/{id}", handler.GetByID).Methods(http.MethodGet)
	router.HandleFunc("/products/{id}", handler.Update).Methods(http.MethodPut)
	router.HandleFunc("/products/{id}", handler.Delete).Methods(http.MethodDelete)
}

func (h *ProductHandler) Create(w http.ResponseWriter, r *http.Request) {
	var product models.Product
	if err := json.NewDecoder(r.Body).Decode(&product); err != nil {
		utils.WriteJSONError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}

	created, err := h.service.Create(r.Context(), product)
	if err != nil {
		utils.WriteJSONError(w, http.StatusInternalServerError, "could not create product")
		return
	}

	utils.WriteJSON(w, http.StatusCreated, created)
}

func (h *ProductHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, ok := productID(w, r)
	if !ok {
		return
	}

	product, err := h.service.GetByID(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		utils.WriteJSONError(w, http.StatusNotFound, "product not found")
		return
	}
	if err != nil {
		utils.WriteJSONError(w, http.StatusInternalServerError, "could not get product")
		return
	}

	utils.WriteJSON(w, http.StatusOK, product)
}

func (h *ProductHandler) List(w http.ResponseWriter, r *http.Request) {
	products, err := h.service.List(r.Context())
	if err != nil {
		utils.WriteJSONError(w, http.StatusInternalServerError, "could not list products")
		return
	}

	utils.WriteJSON(w, http.StatusOK, products)
}

func (h *ProductHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := productID(w, r)
	if !ok {
		return
	}

	var product models.Product
	if err := json.NewDecoder(r.Body).Decode(&product); err != nil {
		utils.WriteJSONError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	product.ID = id

	updated, err := h.service.Update(r.Context(), product)
	if errors.Is(err, sql.ErrNoRows) {
		utils.WriteJSONError(w, http.StatusNotFound, "product not found")
		return
	}
	if err != nil {
		utils.WriteJSONError(w, http.StatusInternalServerError, "could not update product")
		return
	}

	utils.WriteJSON(w, http.StatusOK, updated)
}

func (h *ProductHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := productID(w, r)
	if !ok {
		return
	}

	err := h.service.Delete(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		utils.WriteJSONError(w, http.StatusNotFound, "product not found")
		return
	}
	if err != nil {
		utils.WriteJSONError(w, http.StatusInternalServerError, "could not delete product")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func productID(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil || id < 1 {
		utils.WriteJSONError(w, http.StatusBadRequest, "invalid product ID")
		return 0, false
	}

	return id, true
}
