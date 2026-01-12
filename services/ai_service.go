package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"rent-melbourne/models"
)

// AIService handles AI-powered recommendations using Anthropic Claude
type AIService struct {
	apiKey     string
	apiURL     string
	httpClient *http.Client
}

// NewAIService creates a new AI service
func NewAIService() *AIService {
	apiKey := os.Getenv("ANTHROPIC_API_KEY")
	if apiKey == "" {
		apiKey = os.Getenv("CLAUDE_API_KEY")
	}

	return &AIService{
		apiKey:     apiKey,
		apiURL:     "https://api.anthropic.com/v1/messages",
		httpClient: &http.Client{},
	}
}

// AnthropicRequest represents the request structure for Claude API
type AnthropicRequest struct {
	Model     string    `json:"model"`
	MaxTokens int       `json:"max_tokens"`
	Messages  []Message `json:"messages"`
}

// Message represents a message in the conversation
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// AnthropicResponse represents the response from Claude API
type AnthropicResponse struct {
	Content []ContentBlock `json:"content"`
	ID      string         `json:"id"`
	Model   string         `json:"model"`
}

// ContentBlock represents a content block in the response
type ContentBlock struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// AnalyzePreferences uses AI to analyze student preferences and provide recommendations
func (ai *AIService) AnalyzePreferences(prefs models.StudentPreferences, accommodations []models.Accommodation) (string, error) {
	if ai.apiKey == "" {
		return ai.fallbackAnalysis(prefs, accommodations), nil
	}

	prompt := ai.buildPrompt(prefs, accommodations)

	reqBody := AnthropicRequest{
		Model:     "claude-3-5-sonnet-20241022",
		MaxTokens: 2048,
		Messages: []Message{
			{
				Role:    "user",
				Content: prompt,
			},
		},
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequest("POST", ai.apiURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", ai.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := ai.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
	}

	var apiResp AnthropicResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return "", fmt.Errorf("failed to unmarshal response: %w", err)
	}

	if len(apiResp.Content) == 0 {
		return "", fmt.Errorf("no content in API response")
	}

	return apiResp.Content[0].Text, nil
}

// buildPrompt creates a detailed prompt for the AI
func (ai *AIService) buildPrompt(prefs models.StudentPreferences, accommodations []models.Accommodation) string {
	prompt := fmt.Sprintf(`You are an expert accommodation advisor for international students in Melbourne, Australia.

Student Preferences:
- University: %s
- Campus: %s
- Budget: $%d - $%d per week
- Accommodation Type: %v
- Additional Requirements: %s

Available Accommodations:
`, prefs.University, prefs.Campus, prefs.MinPrice, prefs.MaxPrice, prefs.AccommodationType, prefs.AdditionalRequirements)

	for i, acc := range accommodations {
		if i >= 10 {
			break
		}
		prompt += fmt.Sprintf(`
%d. %s (%s)
   - Price: $%d/week
   - Location: %s, %s
   - Type: %s
   - Bills Included: %v
   - Amenities: %v
   - Description: %s
`,
			i+1, acc.Title, acc.ID, acc.Price,
			acc.Location.Suburb, acc.Location.Postcode,
			acc.Type, acc.BillsIncluded, acc.Amenities,
			acc.Description)
	}

	prompt += `
Please provide:
1. Top 3-5 recommendations ranked by suitability
2. Explain WHY each accommodation matches the student's needs
3. Highlight any potential concerns or tradeoffs
4. Give practical advice about living in each area
5. Comment on commute times and transport options

Format your response in a clear, structured way that helps the student make an informed decision.`

	return prompt
}

// fallbackAnalysis provides basic analysis when AI is not available
func (ai *AIService) fallbackAnalysis(prefs models.StudentPreferences, accommodations []models.Accommodation) string {
	analysis := fmt.Sprintf("Based on your preferences for %s (Campus: %s) with a budget of $%d-$%d/week:\n\n",
		prefs.University, prefs.Campus, prefs.MinPrice, prefs.MaxPrice)

	if len(accommodations) == 0 {
		analysis += "Unfortunately, no accommodations match your criteria. Consider:\n"
		analysis += "- Increasing your budget\n"
		analysis += "- Expanding your search radius\n"
		analysis += "- Being flexible with accommodation type\n"
		return analysis
	}

	analysis += fmt.Sprintf("Found %d matching accommodations:\n\n", len(accommodations))

	for i, acc := range accommodations {
		if i >= 5 {
			break
		}
		analysis += fmt.Sprintf("%d. %s - $%d/week (%s, %s)\n",
			i+1, acc.Title, acc.Price, acc.Location.Suburb, string(acc.Type))
	}

	analysis += "\nNote: Set ANTHROPIC_API_KEY environment variable for AI-powered recommendations with detailed analysis."

	return analysis
}

// RankAccommodations uses AI to rank and score accommodations
func (ai *AIService) RankAccommodations(prefs models.StudentPreferences, accommodations []models.Accommodation) ([]models.SearchResult, error) {
	results := make([]models.SearchResult, 0, len(accommodations))

	for _, acc := range accommodations {
		score := ai.calculateBasicScore(prefs, acc)
		matchReasons := ai.getMatchReasons(prefs, acc)

		results = append(results, models.SearchResult{
			Accommodation: acc,
			Score:         score,
			MatchReasons:  matchReasons,
		})
	}

	return results, nil
}

// calculateBasicScore provides a basic scoring algorithm
func (ai *AIService) calculateBasicScore(prefs models.StudentPreferences, acc models.Accommodation) float64 {
	score := 0.0

	// Price match (0-30 points)
	if acc.Price >= prefs.MinPrice && acc.Price <= prefs.MaxPrice {
		priceRange := float64(prefs.MaxPrice - prefs.MinPrice)
		if priceRange > 0 {
			relativeCost := float64(acc.Price-prefs.MinPrice) / priceRange
			score += 30 * (1 - relativeCost*0.5)
		} else {
			score += 30
		}
	}

	// Type match (0-20 points)
	for _, prefType := range prefs.AccommodationType {
		if acc.Type == prefType {
			score += 20
			break
		}
	}

	// Bills included preference (0-10 points)
	if prefs.BillsIncluded != nil && *prefs.BillsIncluded == acc.BillsIncluded {
		score += 10
	}

	// Amenities match (0-20 points)
	if len(prefs.RequiredAmenities) > 0 {
		matchedAmenities := 0
		for _, reqAmenity := range prefs.RequiredAmenities {
			for _, accAmenity := range acc.Amenities {
				if reqAmenity == accAmenity {
					matchedAmenities++
					break
				}
			}
		}
		score += float64(matchedAmenities) / float64(len(prefs.RequiredAmenities)) * 20
	}

	// University proximity (0-20 points)
	for _, uni := range acc.NearbyUnis {
		if uni == prefs.University {
			score += 20
			break
		}
	}

	return score
}

// getMatchReasons provides reasons why accommodation matches
func (ai *AIService) getMatchReasons(prefs models.StudentPreferences, acc models.Accommodation) []string {
	reasons := []string{}

	if acc.Price >= prefs.MinPrice && acc.Price <= prefs.MaxPrice {
		reasons = append(reasons, "Within budget")
	}

	for _, prefType := range prefs.AccommodationType {
		if acc.Type == prefType {
			reasons = append(reasons, fmt.Sprintf("Matches preferred type: %s", prefType))
			break
		}
	}

	if acc.BillsIncluded {
		reasons = append(reasons, "Bills included - easier budgeting")
	}

	for _, uni := range acc.NearbyUnis {
		if uni == prefs.University {
			reasons = append(reasons, fmt.Sprintf("Close to %s", prefs.University))
			break
		}
	}

	if len(reasons) == 0 {
		reasons = append(reasons, "Available accommodation option")
	}

	return reasons
}
