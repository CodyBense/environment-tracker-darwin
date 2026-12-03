package main

import (
	"encoding/json"
	"log"
	"net/http"
)

// handlerPostEnv ...
func (cfg *apiConfig) handlerPostEnv(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Humidity    float32 `json:"humidity"`
		Temperature float32 `json:"temperature"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		log.Printf("Error Code: %d\nCouldn't decode params: %w", http.StatusInternalServerError, err)
	}

	environmental, err := cfg.
}
