package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/PuerkitoBio/goquery"
	serpapi "github.com/serpapi/google-search-results-golang"
)

type GoogleSearchResult struct {
	ResultRank  int
	ResultUrl   string
	ResultTitle string
	ResultDesc  string
}

func SerpApiGoogleSearch(query, lang, location, apiKey string) ([]GoogleSearchResult, error) {
	parameter := map[string]string{
		"q":        query,
		"hl":       lang,
		"location": location,
		"engine":   "google",
		"num":      "30",
	}

	search := serpapi.NewGoogleSearch(parameter, apiKey)
	data, err := search.GetJSON()
	if err != nil {
		return nil, err
	}

	var results []GoogleSearchResult
	if organicResults, ok := data["organic_results"].([]interface{}); ok {
		for i, result := range organicResults {
			if resultData, ok := result.(map[string]interface{}); ok {
				var link, title, snippet string
				if l, ok := resultData["link"].(string); ok {
					link = l
				}
				if t, ok := resultData["title"].(string); ok {
					title = t
				}
				if s, ok := resultData["snippet"].(string); ok {
					snippet = s
				}
				results = append(results, GoogleSearchResult{
					ResultRank:  i + 1,
					ResultUrl:   link,
					ResultTitle: title,
					ResultDesc:  snippet,
				})
			}
		}
	}

	return results, nil
}

func SaveTextToFile(text, filePath string) error {
	return os.WriteFile(filePath, []byte(text), 0644)
}

func scrapeCleanText(url string) (string, error) {
	res, err := http.Get(url)
	if err != nil {
		return "", fmt.Errorf("failed to fetch URL: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode != 200 {
		return "", fmt.Errorf("bad status code: %d %s", res.StatusCode, res.Status)
	}

	doc, err := goquery.NewDocumentFromReader(res.Body)
	if err != nil {
		return "", fmt.Errorf("failed to parse HTML: %w", err)
	}
	doc.Find("script").Remove()   // Remove all <script> tags
	doc.Find("style").Remove()    // Remove all <style> tags
	doc.Find("noscript").Remove() // Often contains fallback content, but usually not primary text
	doc.Find("nav").Remove()      // Remove navigation elements
	doc.Find("form").Remove()     // Remove forms
	doc.Find("iframe").Remove()   // Remove iframes
	doc.Find("menu").Remove()     // Remove menu elements (like the "MenuMenuCloseClose")

	var contentBuilder strings.Builder
	var foundSpecificContent = false

	doc.Find("main, section, div, article, div[role='main'], div.main-content, div.post-content").Each(func(i int, s *goquery.Selection) {
		contentBuilder.WriteString(s.Text())
		contentBuilder.WriteString("\n\n") // Add double newline for separation
		foundSpecificContent = true
	})

	if !foundSpecificContent {
		contentBuilder.WriteString(doc.Find("body").Text())
	}

	rawText := contentBuilder.String()

	cleanedText := strings.ReplaceAll(rawText, "\n", " ")
	cleanedText = strings.Join(strings.Fields(cleanedText), " ")

	cleanedText = strings.TrimSpace(cleanedText)

	return cleanedText, nil
}

func main() {
	portfolioURL := "https://anish7.me/" // Replace with the actual URL you scraped

	cleanedContent, err := scrapeCleanText(portfolioURL)
	if err != nil {
		log.Fatalf("Error scraping: %v", err)
	}
	// fmt.Println(cleanedContent)
	SaveTextToFile(cleanedContent, "anish7.txt")
}

// func main() {
// 	apiKey := os.Getenv("SERPAPI_KEY")
// 	if apiKey == "" {
// 		log.Fatal("Please set the SERPAPI_KEY environment variable. You can get a free key from https://serpapi.com/")
// 	}

// 	fmt.Print("Enter search query: ")
// 	reader := bufio.NewReader(os.Stdin)
// 	query, err := reader.ReadString('\n')
// 	if err != nil {
// 		log.Fatalf("Error reading query: %v", err)
// 	}
// 	query = strings.TrimSpace(query)

// 	res, err := SerpApiGoogleSearch(query, "en", "India", apiKey)
// 	if err != nil {
// 		log.Printf("Error: %v", err)
// 		return
// 	}
// 	log.Printf("Scraping completed, got %d results", len(res))
// 	if len(res) == 0 {
// 		log.Println("No results found")
// 		return
// 	}
// 	log.Printf("Printing results:")
// 	for _, result := range res {
// 		fmt.Printf("Rank: %d\nTitle: %s\nURL: %s\nDescription: %s\n\n",
// 			result.ResultRank, result.ResultTitle, result.ResultUrl, result.ResultDesc)
// 	}
// }
