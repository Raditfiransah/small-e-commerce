package model

import "time"

type Product struct {
	ID               string    `json:"id"`
	Name             string    `json:"name"`
	Price            float64   `json:"price"`
	StockQuantity    int       `json:"stock_quantity"`
	UnallocatedStock int       `json:"unallocated_stock"`
	CatalogProductID string    `json:"catalog_product_id,omitempty"`
	Variants         []Variant `json:"variants,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
}

type Variant struct {
	ID               string     `json:"id"`
	ProductID        string     `json:"product_id"`
	SKU              string     `json:"sku"`
	Size             string     `json:"size"`
	Color            string     `json:"color"`
	Price            *float64   `json:"price"`
	StockQuantity    int        `json:"stock_quantity"`
	CatalogVariantID string     `json:"catalog_variant_id,omitempty"`
	ArchivedAt       *time.Time `json:"archived_at,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
}

type ReserveItem struct {
	ProductID string `json:"product_id,omitempty"`
	VariantID string `json:"variant_id,omitempty"`
	Quantity  int    `json:"quantity"`
}
