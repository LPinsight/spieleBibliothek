package provider

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
)

//go:embed testdata/*.json
var lookupFixtures embed.FS

type Dummy struct{}

func NewDummy() *Dummy {
	return &Dummy{}
}

func (d *Dummy) Lookup(ctx context.Context, barcode string) (LookupResult, error) {
	if err := ctx.Err(); err != nil {
		return LookupResult{}, err
	}

	// Schützt auch dann vor Pfadbestandteilen, wenn der Dummy später
	// außerhalb des HTTP-Handlers aufgerufen wird.
	for _, char := range barcode {
		if char < '0' || char > '9' {
			return LookupResult{}, fmt.Errorf("ungültiger Barcode")
		}
	}

	filename := "testdata/" + barcode + ".json"

	data, err := lookupFixtures.ReadFile(filename)
	if errors.Is(err, fs.ErrNotExist) {
		return LookupResult{Products: []Product{}}, nil
	}
	if err != nil {
		return LookupResult{}, fmt.Errorf("Dummy-Daten für Barcode %s lesen: %w", barcode, err)
	}

	var result LookupResult
	if err := json.Unmarshal(data, &result); err != nil {
		return LookupResult{}, fmt.Errorf("Dummy-Daten für Barcode %s parsen: %w", barcode, err)
	}

	if result.Products == nil {
		result.Products = []Product{}
	}

	return result, nil
}
