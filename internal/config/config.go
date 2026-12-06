package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"log"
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
	log.Println(os.Getenv("HOME_DIR"))
	home, err := os.UserHomeDir()
	log.Println(home)
	if err != nil {
		return "", err
	}

	fullPath := filepath.Join(home, configFileName)
	return fullPath, nil
}
