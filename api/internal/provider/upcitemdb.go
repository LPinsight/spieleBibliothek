package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

type UPCItemDB struct {
	client *http.Client
}

type LookupResult struct {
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

type upcResponse struct {
	Code  string    `json:"code"`
	Items []Product `json:"items"`
}

func NewUPCItemDB() *UPCItemDB {
	return &UPCItemDB{
		client: &http.Client{Timeout: 8 * time.Second},
	}
}

func (p *UPCItemDB) Lookup(ctx context.Context, barcode string) (LookupResult, error) {
	endpoint := "https://api.upcitemdb.com/prod/trial/lookup?upc=" +
		url.QueryEscape(barcode)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return LookupResult{}, err
	}
	req.Header.Set("Accept", "application/json")

	resp, err := p.client.Do(req)
	if err != nil {
		return LookupResult{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return LookupResult{Products: []Product{}}, nil
	}
	if resp.StatusCode != http.StatusOK {
		return LookupResult{}, fmt.Errorf("UPCitemdb antwortete mit HTTP %d", resp.StatusCode)
	}

	var body upcResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return LookupResult{}, err
	}

	return LookupResult{Products: body.Items}, nil
}
