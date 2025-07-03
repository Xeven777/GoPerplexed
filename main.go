package main

import (
	"bufio"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"runtime"
	"strings"
	"sync"

	"github.com/joho/godotenv"
)

func BraveSearch(query string) ([]GoogleSearchResult, error) {
	_ = godotenv.Load()
	apiKey := os.Getenv("BRAVE_API_KEY")

	if apiKey == "" {
		log.Fatal("Please set the BRAVE_API_KEY environment variable. You can get a free key from https://search.brave.com/api")
	}

	fmt.Println("Searching your query with Brave Search...")
	fmt.Println("Hold up for a moment...")

	req, err := http.NewRequest("GET", "https://api.search.brave.com/res/v1/web/search", nil)
	if err != nil {
		return nil, err
	}

	q := req.URL.Query()
	q.Add("q", query)
	q.Add("count", "15")
	req.URL.RawQuery = q.Encode()
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Accept-Encoding", "gzip")
	req.Header.Set("X-Subscription-Token", apiKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("Brave API error: %s\n%s", resp.Status, string(body))
	}

	var parsed struct {
		Web BraveWebResults `json:"web"`
	}

	var reader io.Reader = resp.Body
	if resp.Header.Get("Content-Encoding") == "gzip" {
		gz, err := gzip.NewReader(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("failed to create gzip reader: %w", err)
		}
		defer gz.Close()
		reader = gz
	}

	dec := json.NewDecoder(reader)
	if err := dec.Decode(&parsed); err != nil {
		return nil, err
	}

	var results []GoogleSearchResult
	for i, r := range parsed.Web.Results {
		results = append(results, GoogleSearchResult{
			ResultRank:  i + 1,
			ResultUrl:   r.URL,
			ResultTitle: r.Title,
			ResultDesc:  r.Description,
		})
	}
	return results, nil
}

func main() {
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

	searchResults, err := BraveSearch(query)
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

			// Additional validation for content
			if len(content) > 10*1024*1024 { // 10MB limit
				log.Printf("Content too large for %d.%s, truncating\n", r.ResultRank, r.ResultTitle)
				content = content[:10*1024*1024]
			}

			newTitle := SanitizeFileName(r.ResultTitle)
			filename := fmt.Sprintf("results/page_%d_%s.txt", r.ResultRank, newTitle)
			err = SaveTextToFile(content, filename)
			if err != nil {
				log.Printf("Error saving content for %d.%s: %v\n", r.ResultRank, r.ResultTitle, err)
				// Try to save with a more aggressive cleaning
				cleanedContent := strings.ToValidUTF8(content, "")
				err = SaveTextToFile(cleanedContent, filename)
				if err != nil {
					log.Printf("Failed to save even after UTF-8 cleaning for %d.%s: %v\n", r.ResultRank, r.ResultTitle, err)
				} else {
					log.Printf("File saved after UTF-8 cleaning to %s\n", filename)
				}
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
