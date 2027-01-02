package iface

type GameLookupResult struct {
	Products []Product `json:"products"`
}

type Product struct {
	UPC         string   `json:"upc"`
	EAN         string   `json:"ean"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Brand       string   `json:"brand"`
	Category    string   `json:"category"`
	Images      []string `json:"images"`
}
