package model

import "time"

type Product struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Material    string    `json:"material"`
	Brand       string    `json:"brand"`
	Categories  []string  `json:"categories"`
	Collections []string  `json:"collections"`
	Tags        []string  `json:"tags"`
	Images      []string  `json:"images"`
	Price       float64   `json:"price"`
	Variants    []Variant `json:"variants"`
	CreatedAt   time.Time `json:"created_at"`
}

type Variant struct {
	ID        string    `json:"id"`
	SKU       string    `json:"sku"`
	Size      string    `json:"size"`
	Color     string    `json:"color"`
	Price     float64   `json:"price"`
	Images    []string  `json:"images"`
	CreatedAt time.Time `json:"created_at"`
}
