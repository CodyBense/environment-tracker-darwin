package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"

	"github.com/CodyBense/environment-tracker-darwin/internal/database"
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
		log.Printf("Error Code: %d\nCouldn't decode params: %w\n", http.StatusInternalServerError, err)
	}

	envrionmental, err := cfg.db.CreateEnvironmental(context.Background(), database.CreateEnvironmentalParams{
		Humidity:    params.Humidity,
		Temperature: params.Temperature,
	})
	if err != nil {
		log.Printf("Error code:%d\nCouldn't create environmental: %w\n", http.StatusInternalServerError, err)
	}

	printEnvironmental(envrionmental)

}
