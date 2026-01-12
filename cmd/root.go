package cmd

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"rent-melbourne/models"
	"rent-melbourne/services"
	"strconv"
	"strings"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "rent-melbourne",
	Short: "AI-powered accommodation finder for Melbourne students",
	Long: `RentMelbourne helps international and local students find suitable
accommodation in Melbourne, Australia. It uses AI to provide personalized
recommendations based on your university, budget, and preferences.`,
	Run: runInteractiveSearch,
}

// Execute runs the root command
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.Flags().BoolP("version", "v", false, "Print version information")
}

func runInteractiveSearch(cmd *cobra.Command, args []string) {
	// Print welcome banner
	printBanner()

	// Collect user preferences
	prefs := collectPreferences()

	// Initialize services
	execPath, _ := os.Executable()
	execDir := filepath.Dir(execPath)
	dataPath := filepath.Join(execDir, "data", "accommodations.json")

	// Try current directory if executable path doesn't work
	if _, err := os.Stat(dataPath); os.IsNotExist(err) {
		dataPath = "data/accommodations.json"
	}

	dataLoader := services.NewDataLoader(dataPath)
	searchService := services.NewSearchService(dataLoader)
	aiService := services.NewAIService()

	// Search and rank accommodations
	fmt.Println("\n🔍 Searching for accommodations...")
	results, err := searchService.SearchAndRank(prefs, aiService)
	if err != nil {
		color.Red("Error searching accommodations: %v", err)
		return
	}

	if len(results) == 0 {
		color.Yellow("\n❌ No accommodations found matching your criteria.")
		color.Yellow("\nTips:")
		color.Yellow("  - Try increasing your budget")
		color.Yellow("  - Expand your accommodation type preferences")
		color.Yellow("  - Consider a wider search area")
		return
	}

	// Display results
	displayResults(results)

	// Get AI analysis
	fmt.Println("\n🤖 Getting AI-powered recommendations...")
	accommodations := make([]models.Accommodation, len(results))
	for i, r := range results {
		accommodations[i] = r.Accommodation
	}

	analysis, err := aiService.AnalyzePreferences(prefs, accommodations)
	if err != nil {
		color.Yellow("Warning: Could not get AI analysis: %v", err)
	} else {
		fmt.Println("\n" + strings.Repeat("=", 80))
		color.Cyan("\n📊 AI RECOMMENDATION ANALYSIS\n")
		fmt.Println(strings.Repeat("=", 80))
		fmt.Println(analysis)
		fmt.Println(strings.Repeat("=", 80))
	}

	fmt.Println("\n✅ Search complete! Good luck with your accommodation hunt!")
}

func printBanner() {
	cyan := color.New(color.FgCyan, color.Bold)
	cyan.Println("\n╔════════════════════════════════════════════════════════════╗")
	cyan.Println("║        🏠 RentMelbourne - Student Accommodation Finder      ║")
	cyan.Println("║              AI-Powered Recommendations                     ║")
	cyan.Println("╚════════════════════════════════════════════════════════════╝")
	fmt.Println()
}

func collectPreferences() models.StudentPreferences {
	reader := bufio.NewReader(os.Stdin)
	prefs := models.StudentPreferences{}

	// Select university
	prefs.University = selectUniversity(reader)

	// Select campus
	prefs.Campus = selectCampus(reader, prefs.University)

	// Select accommodation type
	prefs.AccommodationType = selectAccommodationType(reader)

	// Enter budget
	prefs.MinPrice, prefs.MaxPrice = enterBudget(reader)

	// Bills preference
	prefs.BillsIncluded = askBillsPreference(reader)

	// Additional requirements
	prefs.AdditionalRequirements = askAdditionalRequirements(reader)

	return prefs
}

func selectUniversity(reader *bufio.Reader) string {
	universities := models.GetMelbourneUniversities()

	color.Cyan("\n📚 Select your university:")
	for i, uni := range universities {
		fmt.Printf("  %d. %s\n", i+1, uni.Name)
	}

	for {
		fmt.Print("\nEnter number (1-" + strconv.Itoa(len(universities)) + "): ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		choice, err := strconv.Atoi(input)
		if err == nil && choice >= 1 && choice <= len(universities) {
			return universities[choice-1].ID
		}
		color.Red("Invalid choice. Please try again.")
	}
}

func selectCampus(reader *bufio.Reader, universityID string) string {
	universities := models.GetMelbourneUniversities()
	var selectedUni models.University

	for _, uni := range universities {
		if uni.ID == universityID {
			selectedUni = uni
			break
		}
	}

	if len(selectedUni.Campuses) == 1 {
		return selectedUni.Campuses[0].Name
	}

	color.Cyan("\n🏛️  Select campus:")
	for i, campus := range selectedUni.Campuses {
		fmt.Printf("  %d. %s (%s)\n", i+1, campus.Name, campus.Suburb)
	}

	for {
		fmt.Print("\nEnter number (1-" + strconv.Itoa(len(selectedUni.Campuses)) + "): ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		choice, err := strconv.Atoi(input)
		if err == nil && choice >= 1 && choice <= len(selectedUni.Campuses) {
			return selectedUni.Campuses[choice-1].Name
		}
		color.Red("Invalid choice. Please try again.")
	}
}

func selectAccommodationType(reader *bufio.Reader) []models.AccommodationType {
	types := []models.AccommodationType{
		models.SharedRoom,
		models.PrivateRoom,
		models.Studio,
		models.Apartment,
	}

	color.Cyan("\n🏡 Select accommodation type (comma-separated numbers or 'all'):")
	for i, t := range types {
		fmt.Printf("  %d. %s\n", i+1, strings.Title(string(t)))
	}

	for {
		fmt.Print("\nEnter choices (e.g., '1,2' or 'all'): ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		if strings.ToLower(input) == "all" {
			return types
		}

		choices := strings.Split(input, ",")
		selected := make([]models.AccommodationType, 0)

		valid := true
		for _, choice := range choices {
			choice = strings.TrimSpace(choice)
			num, err := strconv.Atoi(choice)
			if err != nil || num < 1 || num > len(types) {
				valid = false
				break
			}
			selected = append(selected, types[num-1])
		}

		if valid && len(selected) > 0 {
			return selected
		}
		color.Red("Invalid choice. Please try again.")
	}
}

func enterBudget(reader *bufio.Reader) (int, int) {
	color.Cyan("\n💰 Enter your weekly budget:")

	var minPrice, maxPrice int

	for {
		fmt.Print("Minimum price (AUD/week): $")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		price, err := strconv.Atoi(input)
		if err == nil && price >= 0 {
			minPrice = price
			break
		}
		color.Red("Invalid price. Please enter a number.")
	}

	for {
		fmt.Print("Maximum price (AUD/week): $")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		price, err := strconv.Atoi(input)
		if err == nil && price >= minPrice {
			maxPrice = price
			break
		}
		color.Red("Invalid price. Must be >= minimum price.")
	}

	return minPrice, maxPrice
}

func askBillsPreference(reader *bufio.Reader) *bool {
	color.Cyan("\n💡 Do you prefer bills included? (y/n/skip): ")
	input, _ := reader.ReadString('\n')
	input = strings.ToLower(strings.TrimSpace(input))

	if input == "y" || input == "yes" {
		billsIncluded := true
		return &billsIncluded
	} else if input == "n" || input == "no" {
		billsIncluded := false
		return &billsIncluded
	}
	return nil
}

func askAdditionalRequirements(reader *bufio.Reader) string {
	color.Cyan("\n📝 Any additional requirements? (e.g., 'quiet area', 'close to gym', 'pet-friendly')")
	fmt.Print("Enter requirements (or press Enter to skip): ")
	input, _ := reader.ReadString('\n')
	return strings.TrimSpace(input)
}

func displayResults(results []models.SearchResult) {
	fmt.Println("\n" + strings.Repeat("=", 80))
	color.Green("\n✨ FOUND %d MATCHING ACCOMMODATIONS\n", len(results))
	fmt.Println(strings.Repeat("=", 80))

	for i, result := range results {
		if i >= 10 {
			break
		}

		acc := result.Accommodation

		fmt.Printf("\n%s %d. %s %s\n",
			color.YellowString("━━━"),
			i+1,
			color.New(color.FgCyan, color.Bold).Sprint(acc.Title),
			color.YellowString("━━━"))

		fmt.Printf("   📍 Location: %s, %s\n", acc.Location.Suburb, acc.Location.Postcode)
		fmt.Printf("   💵 Price: %s/week", color.GreenString("$%d", acc.Price))
		if acc.BillsIncluded {
			fmt.Print(color.YellowString(" (bills included)"))
		}
		fmt.Println()
		fmt.Printf("   🏠 Type: %s\n", strings.Title(string(acc.Type)))
		fmt.Printf("   🛏️  Bedrooms: %d | 🚿 Bathrooms: %d\n", acc.Bedrooms, acc.Bathrooms)

		if len(acc.Amenities) > 0 {
			fmt.Printf("   ✨ Amenities: %s\n", strings.Join(acc.Amenities[:min(5, len(acc.Amenities))], ", "))
		}

		fmt.Printf("   📖 %s\n", acc.Description)
		fmt.Printf("   📞 Contact: %s (%s)\n", acc.ContactInfo.Name, acc.ContactInfo.Email)

		fmt.Printf("   🎯 Match Score: %s/100\n", color.GreenString("%.0f", result.Score))

		if len(result.MatchReasons) > 0 {
			fmt.Printf("   ✅ Why it matches: %s\n", strings.Join(result.MatchReasons, ", "))
		}
	}

	if len(results) > 10 {
		fmt.Printf("\n... and %d more results\n", len(results)-10)
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
