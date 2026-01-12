package models

// AccommodationType represents the type of accommodation
type AccommodationType string

const (
	SharedRoom  AccommodationType = "shared"
	PrivateRoom AccommodationType = "private"
	Studio      AccommodationType = "studio"
	Apartment   AccommodationType = "apartment"
	EntireHouse AccommodationType = "house"
)

// Accommodation represents a rental property listing
type Accommodation struct {
	ID            string            `json:"id"`
	Title         string            `json:"title"`
	Type          AccommodationType `json:"type"`
	Price         int               `json:"price"` // Weekly price in AUD
	Location      Location          `json:"location"`
	Bedrooms      int               `json:"bedrooms"`
	Bathrooms     int               `json:"bathrooms"`
	Description   string            `json:"description"`
	Amenities     []string          `json:"amenities"`
	NearbyUnis    []string          `json:"nearby_unis"`
	Available     bool              `json:"available"`
	BillsIncluded bool              `json:"bills_included"`
	MinStay       int               `json:"min_stay"` // Minimum stay in months
	Images        []string          `json:"images"`
	ContactInfo   ContactInfo       `json:"contact"`
}

// Location represents geographical information
type Location struct {
	Suburb         string  `json:"suburb"`
	Postcode       string  `json:"postcode"`
	Address        string  `json:"address"`
	Latitude       float64 `json:"latitude"`
	Longitude      float64 `json:"longitude"`
	DistanceToCity float64 `json:"distance_to_city"` // km
}

// ContactInfo represents landlord/agent contact details
type ContactInfo struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone"`
}
