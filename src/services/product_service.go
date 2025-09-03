package services

import (
	"github.com/shun944/shopping_app/apperrors"
	"github.com/shun944/shopping_app/models"
	"github.com/shun944/shopping_app/repositories"
)

func (s *AppService) GetProducts(page int, limit int) ([]models.Product, error) {
	products, err := repositories.SelectProducts(s.db, page, limit)
	if err != nil {
		err = apperrors.GetDataFailed.Wrap(err, "failed to get data")
		return nil, err
	}

	if len(products) == 0 {
		err := apperrors.NAData.Wrap(err, "no data found")
		return nil, err
	}

	return products, nil
}

func (s *AppService) GetProductByID(id int) (models.Product, error) {
	product, err := repositories.SelectProductByID(s.db, id)
	if err != nil {
		err = apperrors.GetDataFailed.Wrap(err, "failed to get data")
		return models.Product{}, err
	}

	return product, nil
}
