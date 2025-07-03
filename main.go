package main

import (
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/briandowns/spinner"
	"github.com/fatih/color"
	"github.com/joho/godotenv"
	"github.com/manifoldco/promptui"
	"github.com/schollz/progressbar/v3"
)

func BraveSearch(query string) ([]GoogleSearchResult, error) {
	_ = godotenv.Load()
	apiKey := os.Getenv("BRAVE_API_KEY")

	if apiKey == "" {
		color.Red("❌ Please set the BRAVE_API_KEY environment variable")
		color.Yellow("🔑 You can get a free key from https://search.brave.com/api")
		os.Exit(1)
	}

	// Create spinner for search
	s := spinner.New(spinner.CharSets[14], 100*time.Millisecond)
	s.Suffix = " Searching with Brave Search API..."
	s.Start()
	defer s.Stop()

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
	color.Cyan("\n🔍 GoPerplexed - Advanced Web Search & Scraper")
	color.Cyan("==============================================\n")

	if err := os.MkdirAll("results", 0755); err != nil {
		color.Red("❌ Failed to create results directory: %v", err)
		os.Exit(1)
	}

	prompt := promptui.Prompt{
		Label: "Enter your search query",
		Validate: func(input string) error {
			if len(strings.TrimSpace(input)) == 0 {
				return fmt.Errorf("search query cannot be empty")
			}
			return nil
		},
	}

	query, err := prompt.Run()
	if err != nil {
		if err == promptui.ErrInterrupt {
			color.Yellow("\n👋 Goodbye!")
			os.Exit(0)
		}
		color.Red("❌ Error reading query: %v", err)
		os.Exit(1)
	}
	query = strings.TrimSpace(query)

	color.Green("\n🚀 Starting search for: %s", color.YellowString(query))

	searchResults, err := BraveSearch(query)
	if err != nil {
		color.Red("❌ Search Error: %v", err)
		return
	}
	if len(searchResults) == 0 {
		color.Yellow("⚠️  No results found for your query")
		return
	}

	color.Green("✅ Found %d results! Starting scraping process...", len(searchResults))
	numCPU := runtime.NumCPU()
	runtime.GOMAXPROCS(numCPU)
	maxWorkers := numCPU
	var wg sync.WaitGroup
	jobs := make(chan GoogleSearchResult, len(searchResults))

	bar := progressbar.NewOptions(len(searchResults),
		progressbar.OptionEnableColorCodes(true),
		progressbar.OptionSetWidth(50),
		progressbar.OptionSetDescription("📄 Scraping pages..."),
		progressbar.OptionSetTheme(progressbar.Theme{
			Saucer:        "[green]=[reset]",
			SaucerHead:    "[green]>[reset]",
			SaucerPadding: " ",
			BarStart:      "[",
			BarEnd:        "]",
		}),
	)

	var successCount, errorCount int
	var mu sync.Mutex

	// Worker function: scrape and write file immediately
	worker := func() {
		defer wg.Done()
		for r := range jobs {
			if !strings.HasPrefix(r.ResultUrl, "http") {
				mu.Lock()
				errorCount++
				mu.Unlock()
				bar.Add(1)
				continue
			}

			content, err := ScrapeCleanText(r.ResultUrl)
			if err != nil {
				mu.Lock()
				errorCount++
				mu.Unlock()
				bar.Add(1)
				continue
			}
			if content == "" {
				mu.Lock()
				errorCount++
				mu.Unlock()
				bar.Add(1)
				continue
			}

			newTitle := SanitizeFileName(r.ResultTitle)
			filename := fmt.Sprintf("results/page_%d_%s.txt", r.ResultRank, newTitle)
			err = SaveTextToFile(content, filename)
			if err != nil {
				// Try to save with a more aggressive cleaning
				cleanedContent := strings.ToValidUTF8(content, "")
				err = SaveTextToFile(cleanedContent, filename)
				if err != nil {
					mu.Lock()
					errorCount++
					mu.Unlock()
				} else {
					mu.Lock()
					successCount++
					mu.Unlock()
				}
			} else {
				mu.Lock()
				successCount++
				mu.Unlock()
			}
			bar.Add(1)
		}
	}

	color.Blue("\n⚡ Starting concurrent scraping with %d workers...", maxWorkers)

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

	// Final statistics
	color.Green("\n🎉 Scraping completed!")
	color.Green("✅ Successfully scraped: %d pages", successCount)
	if errorCount > 0 {
		color.Yellow("⚠️  Failed to scrape: %d pages", errorCount)
	}
	color.Cyan("📁 Files saved in './results/' directory")
	color.Magenta("🚀 Happy searching!\n")

	color.Green("Made by Anish✨")
	link := "\033]8;;https://www.anish7.me\033\\Visit my website\033]8;;\033\\"
	fmt.Println(link)
}
