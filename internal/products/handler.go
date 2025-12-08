package products

import (
	"log"
	"net/http"
	"strconv"

	"github.com/everestp/ecom-go/internal/products/json"
	"github.com/go-chi/chi/v5"
	
)

type handler struct {
	service Service
}

func NewHandler(service Service) *handler {
	return &handler{
		service: service,
	}
}

func (h *handler) ListProduct(w http.ResponseWriter, r *http.Request) {

	product, err := h.service.ListProducts(r.Context())
	if err != nil {
		log.Printf("Error : %s", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.Write(w, http.StatusOK, product)

}

func (h *handler) GetProductByID(w http.ResponseWriter, r *http.Request) {
	idParam := chi.URLParam(r, "productID")
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		log.Printf("Error : %s", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	product, err := h.service.GetProductByID(r.Context(), id)
	if err != nil {
		log.Printf("Error: %s", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return

	}
  json.Write(w, http.StatusOK, product)

}
