package model

type InventoryItem struct {
	ItemName string `json:"item_name" db:"item_name"`
	Quantity int    `json:"quantity" db:"quantity"`
	Price    int64  `json:"price" db:"price"`
}
