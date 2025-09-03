package models

type Dimensions struct {
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
	Depth  float64 `json:"depth"`
}

type Product struct {
	ID           int         `json:"id"`
	Name         string      `json:"name"`
	Price        float64     `json:"price"`
	Image        string      `json:"image"`
	Description  string      `json:"description"`
	Category_id  int         `json:"category_id"`
	Stock        int         `json:"stock"`
	Rating       float64     `json:"rating"`
	ReviewCount  int         `json:"reviewCount"`
	Discount     *float64    `json:"discount,omitempty"` // 割引はオプショナル
	Brand_id     int         `json:"brand_id"`
	CreatedAt    string      `json:"createdAt"`
	UpdatedAt    string      `json:"updatedAt"`
	Seller       string      `json:"seller"`
	Tags         []string    `json:"tags,omitempty"`         // タグはオプショナル
	Dimensions   *Dimensions `json:"dimensions,omitempty"`   // 寸法はオプショナル
	Weight       *float64    `json:"weight,omitempty"`       // 重量はオプショナル
	ShippingCost *float64    `json:"shippingCost,omitempty"` // 配送料はオプショナル
	IsFeatured   *bool       `json:"isFeatured,omitempty"`   // 特集商品フラグはオプショナル
}
