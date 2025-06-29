package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"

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

func main() {
	apiKey := os.Getenv("SERPAPI_KEY")
	if apiKey == "" {
		log.Fatal("Please set the SERPAPI_KEY environment variable. You can get a free key from https://serpapi.com/")
	}

	fmt.Print("Enter search query: ")
	reader := bufio.NewReader(os.Stdin)
	query, err := reader.ReadString('\n')
	if err != nil {
		log.Fatalf("Error reading query: %v", err)
	}
	query = strings.TrimSpace(query)

	res, err := SerpApiGoogleSearch(query, "en", "India", apiKey)
	if err != nil {
		log.Printf("Error: %v", err)
		return
	}
	log.Printf("Scraping completed, got %d results", len(res))
	if len(res) == 0 {
		log.Println("No results found")
		return
	}
	log.Printf("Printing results:")
	for _, result := range res {
		fmt.Printf("Rank: %d\nTitle: %s\nURL: %s\nDescription: %s\n\n",
			result.ResultRank, result.ResultTitle, result.ResultUrl, result.ResultDesc)
	}
}
