package services

import (
	"encoding/json"
	"os"
	"rent-melbourne/models"
)

// DataLoader handles loading accommodation data
type DataLoader struct {
	dataPath string
}

// NewDataLoader creates a new data loader
func NewDataLoader(dataPath string) *DataLoader {
	return &DataLoader{dataPath: dataPath}
}

// LoadAccommodations loads all accommodations from JSON file
func (dl *DataLoader) LoadAccommodations() ([]models.Accommodation, error) {
	data, err := os.ReadFile(dl.dataPath)
	if err != nil {
		return nil, err
	}

	var accommodations []models.Accommodation
	if err := json.Unmarshal(data, &accommodations); err != nil {
		return nil, err
	}

	return accommodations, nil
}
