package repositories

import (
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/shun944/shopping_app/models"
)

const ()

func unmarshalJSONField(jsonStr string, target interface{}) error {
	if err := json.Unmarshal([]byte(jsonStr), target); err != nil {
		return fmt.Errorf("error unmarshalling JSON field: %w", err)
	}
	return nil
}

func SelectProducts(db *sql.DB, page int, limit int) ([]models.Product, error) {
	const sqlStr = `
	SELECT * 
	FROM products
	limit ? offset ?;
	`

	products := make([]models.Product, 0)

	// rows, err := db.Query(sqlStr, limit, (page-1)*limit)
	rows, err := db.Query(sqlStr, limit, page)
	if err != nil {
		fmt.Println("Error executing query:", err)
		return nil, err
	}
	defer rows.Close()
	fmt.Println("rows:", rows)

	for rows.Next() {
		var product models.Product
		var tags string
		var dimensions string
		if err := rows.Scan(
			&product.ID,
			&product.Name,
			&product.Price,
			&product.Image,
			&product.Description,
			&product.Category_id,
			&product.Stock,
			&product.Rating,
			&product.ReviewCount,
			&product.Discount,
			&product.Brand_id,
			&product.CreatedAt,
			&product.UpdatedAt,
			&product.Seller,
			// &product.Tags,
			&tags,
			// &product.Dimensions,
			&dimensions,
			&product.Weight,
			&product.ShippingCost,
			&product.IsFeatured,
		); err != nil {
			fmt.Println("Error scanning row:", err)
			return nil, err
		}
		// for tags
		if err := unmarshalJSONField(tags, &product.Tags); err != nil {
			fmt.Println("Error unmarshalling tags:", err)
			return nil, err
		}

		// for dimensions
		if err := unmarshalJSONField(dimensions, &product.Dimensions); err != nil {
			fmt.Println("Error unmarshalling dimensions:", err)
			return nil, err
		}

		fmt.Println("product:", product)
		products = append(products, product)
	}
	return products, nil
}

func SelectProductByID(db *sql.DB, id int) (models.Product, error) {
	var product models.Product
	var tags string
	var dimensions string

	row := db.QueryRow("SELECT * FROM products WHERE id = ?", id)

	if err := row.Err(); err != nil {
		fmt.Println("Error executing query:", err)
		return models.Product{}, err
	}

	err := row.Scan(
		&product.ID,
		&product.Name,
		&product.Price,
		&product.Image,
		&product.Description,
		&product.Category_id,
		&product.Stock,
		&product.Rating,
		&product.ReviewCount,
		&product.Discount,
		&product.Brand_id,
		&product.CreatedAt,
		&product.UpdatedAt,
		&product.Seller,
		// &product.Tags,
		&tags,
		// &product.Dimensions,
		&dimensions,
		&product.Weight,
		&product.ShippingCost,
		&product.IsFeatured,
	)
	if err != nil {
		return models.Product{}, err
	}

	// for tags
	if err := unmarshalJSONField(tags, &product.Tags); err != nil {
		fmt.Println("Error unmarshalling tags:", err)
		return models.Product{}, err
	}

	// for dimensions
	if err := unmarshalJSONField(dimensions, &product.Dimensions); err != nil {
		fmt.Println("Error unmarshalling dimensions:", err)
		return models.Product{}, err
	}

	return product, nil

}
