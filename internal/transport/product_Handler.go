package transport

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/PatEche/BSMART-API/internal/model"
	"github.com/PatEche/BSMART-API/internal/service"
)

type ProductHandler struct {
	service *service.Service
}

func New(s *service.Service) *ProductHandler {
	return &ProductHandler{
		service: s,
	}
}

func (h *ProductHandler) HandlerProduct(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		products, err := h.service.GetAll()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError) //Enviamos una respuesta http con codigo de error
			return
		}

		w.Header().Set("Content-Type", "application/json") // Encabezado de la respuesta
		json.NewEncoder(w).Encode(products)                // Serializa products a JSON
		// return

	case http.MethodPost:
		var product model.Product
		if err := json.NewDecoder(r.Body).Decode(&product); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest) //Enviamos una respuesta http con codigo de error, manejamos el error
			return

		}

		created, err := h.service.Create(&product)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusCreated)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(created) // Hacemos un encode de lo que pasamos, osea lo convertimos a json.

	default:
		http.Error(w, "Error, method not allow", http.StatusMethodNotAllowed)
	}

}

func (h *ProductHandler) HandlerProductByID(w http.ResponseWriter, r *http.Request) {
	idString := strings.TrimPrefix(r.URL.Path, "/book/") // Quita todo el path y me da solo lo siguiente que es el ID.
	id, err := strconv.Atoi(idString)                    //Convertimos el id que viene como un string en un tipo int.

	if err != nil {
		http.Error(w, "Id Not found", http.StatusBadRequest)

	}

	switch r.Method {
	case http.MethodGet:
		product, err := h.service.GetByID(id)
		if err != nil {
			http.Error(w, "Id not found", http.StatusNotFound)
			return // Detengo el flujo
		}

		w.Header().Set("Content-Type", "applicaction/json")
		json.NewEncoder(w).Encode(product) //Serializo a JSON y escribe el JSON en w para enviar

	case http.MethodPut:
		var product model.Product
		if err := json.NewDecoder(r.Body).Decode(&product); err != nil {
			http.Error(w, "invalid input", http.StatusBadRequest)
			return
		}

		updated, err := h.service.Update(id, &product)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(updated) // Serializo a JSON y escribe el JSON en w para enviar

	case http.MethodDelete:
		err := h.service.Delete(id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK) // Solamente enviamos un status code 200

	default:
		http.Error(w, "method not allow", http.StatusMethodNotAllowed)

	}

}
