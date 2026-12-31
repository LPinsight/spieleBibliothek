package main

import (
	"log"
	"net/http"

	"github.com/LPinsight/spieleBibliothek/api/internal/router"
)

func main() {
	log.Println("API läuft auf http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", router.New()))
}
