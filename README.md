# RentMelbourne - AI-Powered Student Accommodation Finder

A command-line application that helps students in Melbourne find suitable accommodation using AI-powered recommendations.

## Features

- **Interactive CLI**: User-friendly command-line interface for searching accommodations
- **University-Specific Search**: Filter by Melbourne universities (UniMelb, Monash, RMIT, Deakin, La Trobe, Swinburne, VU)
- **Smart Filtering**: Search by price range, accommodation type, location, and amenities
- **AI-Powered Recommendations**: Uses Anthropic's Claude AI to provide personalized recommendations
- **Detailed Match Analysis**: Get explanations for why each accommodation matches your needs

## Melbourne Universities Supported

- University of Melbourne (Parkville, Southbank campuses)
- Monash University (Clayton, Caulfield, Parkville campuses)
- RMIT University (City, Bundoora campuses)
- Deakin University (Burwood campus)
- La Trobe University (Bundoora, Melbourne CBD campuses)
- Swinburne University of Technology (Hawthorn campus)
- Victoria University (Footscray Park, City Flinders campuses)

## Installation

### Prerequisites

- Go 1.21 or higher
- (Optional) Anthropic API key for AI-powered recommendations

### Build from Source

```bash
# Clone the repository
cd RentMelbourne

# Download dependencies
go mod download

# Build the application
go build -o rent-melbourne

# Run the application
./rent-melbourne
```

### Windows

```bash
go build -o rent-melbourne.exe
rent-melbourne.exe
```

## Usage

### Basic Usage

Simply run the application and follow the interactive prompts:

```bash
./rent-melbourne
```

The application will guide you through:

1. **University Selection**: Choose your university from the list
2. **Campus Selection**: Select your specific campus
3. **Accommodation Type**: Choose room types (shared, private, studio, apartment)
4. **Budget**: Enter your weekly budget range
5. **Preferences**: Specify bills preference and additional requirements
6. **Results**: View matched accommodations with AI recommendations

### AI-Powered Recommendations

To enable AI-powered recommendations, set your Anthropic API key:

```bash
# Linux/Mac
export ANTHROPIC_API_KEY=your_api_key_here

# Windows (PowerShell)
$env:ANTHROPIC_API_KEY="your_api_key_here"

# Windows (CMD)
set ANTHROPIC_API_KEY=your_api_key_here
```

Get your API key from: https://console.anthropic.com/

Without an API key, the application will still work but provide basic recommendations.

## Example Session

```
╔════════════════════════════════════════════════════════════╗
║        🏠 RentMelbourne - Student Accommodation Finder      ║
║              AI-Powered Recommendations                     ║
╚════════════════════════════════════════════════════════════╝

📚 Select your university:
  1. University of Melbourne
  2. Monash University
  3. RMIT University
  4. Deakin University
  5. La Trobe University
  6. Swinburne University of Technology
  7. Victoria University

Enter number (1-7): 1

🏛️  Select campus:
  1. Parkville Campus (Parkville)
  2. Southbank Campus (Southbank)

Enter number (1-2): 1

🏡 Select accommodation type (comma-separated numbers or 'all'):
  1. Shared
  2. Private
  3. Studio
  4. Apartment

Enter choices (e.g., '1,2' or 'all'): 1,2

💰 Enter your weekly budget:
Minimum price (AUD/week): $150
Maximum price (AUD/week): $300

💡 Do you prefer bills included? (y/n/skip): y

📝 Any additional requirements? (e.g., 'quiet area', 'close to gym', 'pet-friendly')
Enter requirements (or press Enter to skip): quiet study environment

🔍 Searching for accommodations...

✨ FOUND 5 MATCHING ACCOMMODATIONS

━━━ 1. Modern Shared Room in Carlton - Close to UniMelb ━━━
   📍 Location: Carlton, 3053
   💵 Price: $180/week (bills included)
   🏠 Type: Shared
   🛏️  Bedrooms: 1 | 🚿 Bathrooms: 1
   ✨ Amenities: wifi, heating, air_conditioning, shared_kitchen, laundry
   📖 Spacious shared room in a modern apartment...
   🎯 Match Score: 85/100
   ✅ Why it matches: Within budget, Matches preferred type, Bills included
```

## Project Structure

```
RentMelbourne/
├── main.go                     # Application entry point
├── cmd/
│   └── root.go                 # CLI command implementation
├── models/
│   ├── accommodation.go        # Accommodation data models
│   ├── university.go          # University and campus data
│   └── preferences.go         # Search preferences models
├── services/
│   ├── ai_service.go          # AI recommendation service
│   ├── search_service.go      # Search and filtering logic
│   └── data_loader.go         # Data loading utilities
├── data/
│   └── accommodations.json    # Sample accommodation data
├── go.mod                     # Go module dependencies
└── README.md                  # This file
```

## Extending the Application

### Adding New Accommodations

Edit `data/accommodations.json` to add new accommodation listings:

```json
{
  "id": "acc013",
  "title": "Your Accommodation Title",
  "type": "private",
  "price": 300,
  "location": {
    "suburb": "Suburb Name",
    "postcode": "3000",
    "address": "Street Address",
    "latitude": -37.8136,
    "longitude": 144.9631,
    "distance_to_city": 2.0
  },
  "bedrooms": 1,
  "bathrooms": 1,
  "description": "Description here",
  "amenities": ["wifi", "heating"],
  "nearby_unis": ["unimelb"],
  "available": true,
  "bills_included": true,
  "min_stay": 6,
  "contact": {
    "name": "Contact Name",
    "email": "email@example.com",
    "phone": "0400000000"
  }
}
```

### Integrating with Real APIs

Replace the `DataLoader` service to fetch from real estate APIs:

- Domain.com.au API
- Realestate.com.au API
- Flatmates.com.au API
- University accommodation portals

## Technologies Used

- **Go 1.21**: Main programming language
- **Cobra**: CLI framework for interactive commands
- **Anthropic Claude API**: AI-powered recommendations
- **Color**: Terminal color output

## Contributing

Contributions are welcome! Please feel free to submit issues or pull requests.

## License

MIT License - Feel free to use this project for educational or commercial purposes.

## Disclaimer

This is a sample application. Accommodation listings are examples only. Always verify accommodation details directly with landlords or agents before making any commitments.

## Support

For issues or questions:
- Open an issue on GitHub
- Check existing documentation
- Review the code comments

## Roadmap

- [ ] Integration with real estate APIs
- [ ] Web interface
- [ ] Save favorite listings
- [ ] Email notifications for new matches
- [ ] Map visualization
- [ ] Roommate matching feature
- [ ] Review and rating system
- [ ] Price trend analysis
