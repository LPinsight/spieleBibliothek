package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	iface "github.com/LPinsight/spieleBibliothek/api/interface"
)

type GameLookupService struct {
	client *http.Client
}

type upcItemDBResponse struct {
	Items []iface.Product `json:"items"`
}

func NewGameLookupService() *GameLookupService {
	return &GameLookupService{
		client: &http.Client{Timeout: 8 * time.Second},
	}
}

func (s *GameLookupService) Lookup(ctx context.Context, barcode string) (iface.GameLookupResult, error) {
	endpoint := "https://api.upcitemdb.com/prod/trial/lookup?upc=" + url.QueryEscape(barcode)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return iface.GameLookupResult{}, err
	}
	req.Header.Set("Accept", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return iface.GameLookupResult{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return iface.GameLookupResult{Products: []iface.Product{}}, nil
	}
	if resp.StatusCode != http.StatusOK {
		return iface.GameLookupResult{}, fmt.Errorf("UPCitemdb antwortete mit HTTP %d", resp.StatusCode)
	}

	var body upcItemDBResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return iface.GameLookupResult{}, err
	}
	if body.Items == nil {
		body.Items = []iface.Product{}
	}

	return iface.GameLookupResult{Products: body.Items}, nil
}
