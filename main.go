package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"runtime"
	"strings"
	"sync"

	serpapi "github.com/serpapi/google-search-results-golang"
)

func SerpApiGoogleSearch(query, lang, location, apiKey string) ([]GoogleSearchResult, error) {
	parameter := map[string]string{
		"q":        query,
		"hl":       lang,
		"location": location,
		"engine":   "google",
		"num":      "15",
	}
	fmt.Println("Searching your query in Google...")
	fmt.Println("Hold up for a moment...")

	search := serpapi.NewGoogleSearch(parameter, apiKey)
	data, err := search.GetJSON()
	if err != nil {
		return nil, err
	}

	var results []GoogleSearchResult
	if organicResults, ok := data["organic_results"].([]any); ok {
		for i, result := range organicResults {
			if resultData, ok := result.(map[string]any); ok {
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

	if err := os.MkdirAll("results", 0755); err != nil {
		log.Fatalf("Failed to create results directory: %v", err)
	}

	fmt.Print("Enter search query: ")
	reader := bufio.NewReader(os.Stdin)
	query, err := reader.ReadString('\n')
	if err != nil {
		log.Fatalf("Error reading query: %v", err)
	}
	query = strings.TrimSpace(query)

	searchResults, err := SerpApiGoogleSearch(query, "en", "India", apiKey)
	if err != nil {
		log.Printf("Error: %v", err)
		return
	}
	if len(searchResults) == 0 {
		log.Println("No results found")
		return
	}
	log.Printf("Scraping completed, got %d results", len(searchResults))
	numCPU := runtime.NumCPU()
	runtime.GOMAXPROCS(numCPU)
	maxWorkers := numCPU
	var wg sync.WaitGroup
	jobs := make(chan GoogleSearchResult, len(searchResults))

	// Worker function: scrape and write file immediately
	worker := func() {
		defer wg.Done()
		for r := range jobs {
			if !strings.HasPrefix(r.ResultUrl, "http") {
				log.Printf("Skipping invalid URL : %s \n", r.ResultUrl)
				continue
			}
			log.Printf("Scraping URL: %s\n", r.ResultUrl)
			content, err := ScrapeCleanText(r.ResultUrl)
			if err != nil {
				log.Printf("Error scraping the url : %s | %v\n ", r.ResultUrl, err)
				continue
			}
			if content == "" {
				log.Printf("Skipping empty content for %d.%s \n", r.ResultRank, r.ResultTitle)
				continue
			}
			newTitle := SanitizeFileName(r.ResultTitle)
			filename := fmt.Sprintf("results/page_%d_%s.txt", r.ResultRank, newTitle)
			err = SaveTextToFile(content, filename)
			if err != nil {
				log.Printf("Error saving content for %d.%s \n", r.ResultRank, r.ResultTitle)
			} else {
				log.Printf("File successfully saved to %s\n", filename)
			}
		}
	}

	log.Println("starting concurrent scraping and writing...")
	// Start worker goroutines
	for range maxWorkers {
		wg.Add(1)
		go worker()
	}

	// Feed jobs
	for _, result := range searchResults {
		jobs <- result
	}
	close(jobs)
	wg.Wait()

	fmt.Print("\n\n---Completed Lets gooo!---\n\n")
}
