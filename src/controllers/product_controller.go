package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/shun944/shopping_app/apperrors"
	"github.com/shun944/shopping_app/controllers/services"

	"github.com/gorilla/mux"
)

type ProductController struct {
	service services.ProductServicer
}

func NewProductController(service services.ProductServicer) *ProductController {
	return &ProductController{
		service: service,
	}
}

func getQueryParamAsInt(query map[string][]string, key string, defaultValue int) (int, error) {
	if val, ok := query[key]; ok && len(val) > 0 {
		parsedValue, err := strconv.Atoi(val[0])
		if err != nil {
			return 0, apperrors.InvalidQueryParam.Wrap(err, fmt.Sprintf("queryparam '%s' must be a number", key))
		}
		return parsedValue, nil
	}
	return defaultValue, nil
}

func (c *ProductController) GetProducts(w http.ResponseWriter, r *http.Request) {
	// get query params
	query := r.URL.Query()

	page, err := getQueryParamAsInt(query, "page", 1)
	if err != nil {
		apperrors.ErrorHandler(w, r, err)
		return
	}

	limit, err := getQueryParamAsInt(query, "limit", 10)
	if err != nil {
		apperrors.ErrorHandler(w, r, err)
		return
	}

	productList, err := c.service.GetProducts(page, limit)
	if err != nil {
		apperrors.ErrorHandler(w, r, err)
		return
	}
	json.NewEncoder(w).Encode(productList)
}

func (c *ProductController) GetProductByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		apperrors.ErrorHandler(w, r, apperrors.InvalidQueryParam.Wrap(err, "id must be a number"))
		apperrors.ErrorHandler(w, r, err)
		return
	}

	product, err := c.service.GetProductByID(id)
	if err != nil {
		apperrors.ErrorHandler(w, r, err)
		return
	}

	json.NewEncoder(w).Encode(product)
}
