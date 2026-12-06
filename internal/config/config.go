package config

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
)

const configFileName = ".humidityTrackerDarwinConfig.json"

type Config struct {
	DBURL string `json:"db_url"`
}

// Read ...
func Read() (string, error) {
	fullPath, err := getConfigFilePath()
	if err != nil {
		return "", err
	}

	file, err := os.Open(fullPath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	cfg := Config{}
	err = decoder.Decode(&cfg)
	if err != nil {
		return "", err
	}

	return cfg.DBURL, nil
}

// getConfigFilePath ...
func getConfigFilePath() (string, error) {
	home := os.Getenv("HOME_DIR")
	fullPath := filepath.Join(home, configFileName)
	return fullPath, nil
}
