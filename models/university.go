package models

// University represents a Melbourne university
type University struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Campuses []Campus `json:"campuses"`
}

// Campus represents a university campus
type Campus struct {
	Name      string  `json:"name"`
	Suburb    string  `json:"suburb"`
	Postcode  string  `json:"postcode"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// GetMelbourneUniversities returns the list of major Melbourne universities
func GetMelbourneUniversities() []University {
	return []University{
		{
			ID:   "unimelb",
			Name: "University of Melbourne",
			Campuses: []Campus{
				{Name: "Parkville Campus", Suburb: "Parkville", Postcode: "3010", Latitude: -37.7964, Longitude: 144.9612},
				{Name: "Southbank Campus", Suburb: "Southbank", Postcode: "3006", Latitude: -37.8282, Longitude: 144.9634},
			},
		},
		{
			ID:   "monash",
			Name: "Monash University",
			Campuses: []Campus{
				{Name: "Clayton Campus", Suburb: "Clayton", Postcode: "3800", Latitude: -37.9105, Longitude: 145.1362},
				{Name: "Caulfield Campus", Suburb: "Caulfield East", Postcode: "3145", Latitude: -37.8773, Longitude: 145.0453},
				{Name: "Parkville Campus", Suburb: "Parkville", Postcode: "3052", Latitude: -37.7833, Longitude: 144.9556},
			},
		},
		{
			ID:   "rmit",
			Name: "RMIT University",
			Campuses: []Campus{
				{Name: "City Campus", Suburb: "Melbourne", Postcode: "3000", Latitude: -37.8080, Longitude: 144.9633},
				{Name: "Bundoora Campus", Suburb: "Bundoora", Postcode: "3083", Latitude: -37.7167, Longitude: 145.0500},
			},
		},
		{
			ID:   "deakin",
			Name: "Deakin University",
			Campuses: []Campus{
				{Name: "Burwood Campus", Suburb: "Burwood", Postcode: "3125", Latitude: -37.8490, Longitude: 145.1149},
				{Name: "Melbourne Burwood Campus", Suburb: "Burwood", Postcode: "3125", Latitude: -37.8490, Longitude: 145.1149},
			},
		},
		{
			ID:   "latrobe",
			Name: "La Trobe University",
			Campuses: []Campus{
				{Name: "Bundoora Campus", Suburb: "Bundoora", Postcode: "3086", Latitude: -37.7197, Longitude: 145.0458},
				{Name: "Melbourne CBD Campus", Suburb: "Melbourne", Postcode: "3000", Latitude: -37.8136, Longitude: 144.9631},
			},
		},
		{
			ID:   "swinburne",
			Name: "Swinburne University of Technology",
			Campuses: []Campus{
				{Name: "Hawthorn Campus", Suburb: "Hawthorn", Postcode: "3122", Latitude: -37.8220, Longitude: 145.0389},
			},
		},
		{
			ID:   "vu",
			Name: "Victoria University",
			Campuses: []Campus{
				{Name: "Footscray Park Campus", Suburb: "Footscray", Postcode: "3011", Latitude: -37.7983, Longitude: 144.8925},
				{Name: "City Flinders Campus", Suburb: "Melbourne", Postcode: "3000", Latitude: -37.8183, Longitude: 144.9647},
			},
		},
	}
}
