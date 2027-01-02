package utils

import "github.com/google/uuid"

func NewSpieleID() string {
	return "S-" + uuid.NewString()
}
