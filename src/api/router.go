package api

import (
	"database/sql"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/shun944/shopping_app/controllers"
	"github.com/shun944/shopping_app/middlewares"
	"github.com/shun944/shopping_app/services"
)

func NewRouter(db *sql.DB) *mux.Router {
	ser := services.NewAppService(db)
	pCon := controllers.NewProductController(ser)

	r := mux.NewRouter()

	r.HandleFunc("/products", pCon.GetProducts).Methods(http.MethodGet)
	r.HandleFunc("/product/{id:[0-9]+}", pCon.GetProductByID).Methods(http.MethodGet)

	r.Use((middlewares.CorsMiddleware))

	return r
}
