package products

import (
	"log"
	"net/http"

	"github.com/everestp/ecom-go/internal/products/json"
)

 type handler struct {
	service Service

 }

 func NewHandler(service Service) *handler {
	return &handler{
		 service: service,
	}
 }



 func ( h *handler) ListProduct(w http.ResponseWriter , r *http.Request){
	
	 product , err := h.service.ListProducts(r.Context())
	 if err != nil {
		log.Printf("Error : %s", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	


json.Write(w, http.StatusOK ,product)
 
 }