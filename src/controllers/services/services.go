package services

import (
	"github.com/shun944/shopping_app/models"
)

type ProductServicer interface {
	GetProducts(page int, limit int) ([]models.Product, error)
	GetProductByID(id int) (models.Product, error)
}
