package services

import (
	"math"
	"rent-melbourne/models"
	"sort"
)

// SearchService handles accommodation search and filtering
type SearchService struct {
	dataLoader *DataLoader
}

// NewSearchService creates a new search service
func NewSearchService(dataLoader *DataLoader) *SearchService {
	return &SearchService{
		dataLoader: dataLoader,
	}
}

// Search finds accommodations matching student preferences
func (s *SearchService) Search(prefs models.StudentPreferences) ([]models.Accommodation, error) {
	allAccommodations, err := s.dataLoader.LoadAccommodations()
	if err != nil {
		return nil, err
	}

	filtered := make([]models.Accommodation, 0)

	for _, acc := range allAccommodations {
		if s.matchesPreferences(acc, prefs) {
			filtered = append(filtered, acc)
		}
	}

	return filtered, nil
}

// matchesPreferences checks if accommodation matches student preferences
func (s *SearchService) matchesPreferences(acc models.Accommodation, prefs models.StudentPreferences) bool {
	// Must be available
	if !acc.Available {
		return false
	}

	// Price filter
	if acc.Price < prefs.MinPrice || acc.Price > prefs.MaxPrice {
		return false
	}

	// Accommodation type filter
	if len(prefs.AccommodationType) > 0 {
		typeMatch := false
		for _, prefType := range prefs.AccommodationType {
			if acc.Type == prefType {
				typeMatch = true
				break
			}
		}
		if !typeMatch {
			return false
		}
	}

	// University proximity filter
	if prefs.University != "" {
		uniMatch := false
		for _, uni := range acc.NearbyUnis {
			if uni == prefs.University {
				uniMatch = true
				break
			}
		}
		if !uniMatch && len(acc.NearbyUnis) > 0 {
			return false
		}
	}

	// Bills included filter
	if prefs.BillsIncluded != nil {
		if *prefs.BillsIncluded != acc.BillsIncluded {
			return false
		}
	}

	// Bedroom filter
	if prefs.MinBedrooms > 0 {
		if acc.Bedrooms < prefs.MinBedrooms {
			return false
		}
	}

	// Required amenities filter
	if len(prefs.RequiredAmenities) > 0 {
		for _, reqAmenity := range prefs.RequiredAmenities {
			found := false
			for _, accAmenity := range acc.Amenities {
				if reqAmenity == accAmenity {
					found = true
					break
				}
			}
			if !found {
				return false
			}
		}
	}

	return true
}

// SearchAndRank searches and ranks accommodations with AI assistance
func (s *SearchService) SearchAndRank(prefs models.StudentPreferences, aiService *AIService) ([]models.SearchResult, error) {
	accommodations, err := s.Search(prefs)
	if err != nil {
		return nil, err
	}

	results, err := aiService.RankAccommodations(prefs, accommodations)
	if err != nil {
		return nil, err
	}

	// Sort by score descending
	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	return results, nil
}

// CalculateDistance calculates distance between two coordinates (Haversine formula)
func CalculateDistance(lat1, lon1, lat2, lon2 float64) float64 {
	const R = 6371 // Earth's radius in kilometers

	lat1Rad := lat1 * math.Pi / 180
	lat2Rad := lat2 * math.Pi / 180
	deltaLat := (lat2 - lat1) * math.Pi / 180
	deltaLon := (lon2 - lon1) * math.Pi / 180

	a := math.Sin(deltaLat/2)*math.Sin(deltaLat/2) +
		math.Cos(lat1Rad)*math.Cos(lat2Rad)*
			math.Sin(deltaLon/2)*math.Sin(deltaLon/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return R * c
}
