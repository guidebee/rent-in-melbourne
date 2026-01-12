package models

// StudentPreferences represents student accommodation search criteria
type StudentPreferences struct {
	University             string              `json:"university"`
	Campus                 string              `json:"campus"`
	AccommodationType      []AccommodationType `json:"accommodation_type"`
	MinPrice               int                 `json:"min_price"`
	MaxPrice               int                 `json:"max_price"`
	MaxDistance            float64             `json:"max_distance"` // km from campus
	MinBedrooms            int                 `json:"min_bedrooms"`
	RequiredAmenities      []string            `json:"required_amenities"`
	AdditionalRequirements string              `json:"additional_requirements"` // Free text for AI
	BillsIncluded          *bool               `json:"bills_included,omitempty"`
	MaxCommute             int                 `json:"max_commute"` // minutes
}

// SearchResult represents a matched accommodation with scoring
type SearchResult struct {
	Accommodation Accommodation `json:"accommodation"`
	Score         float64       `json:"score"`
	MatchReasons  []string      `json:"match_reasons"`
	AIAnalysis    string        `json:"ai_analysis"`
}
