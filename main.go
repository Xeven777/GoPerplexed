package main

import (
	"bufio"
	"fmt"
	"log"
	"net/http"
	"os"
	"regexp"
	"runtime"
	"strings"
	"sync"

	"github.com/PuerkitoBio/goquery"
	serpapi "github.com/serpapi/google-search-results-golang"
)

type GoogleSearchResult struct {
	ResultRank  int
	ResultUrl   string
	ResultTitle string
	ResultDesc  string
}

type ScrapedPage struct {
	URL     string
	Rank    int
	Content string
	Title   string
	Error   error
}

func sanitizeFileName(name string) string {
	name = strings.ReplaceAll(name, " ", "_")
	re := regexp.MustCompile(`[^a-zA-Z0-9_-]`)
	name = re.ReplaceAllString(name, "")
	return name
}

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

func SaveTextToFile(text, filePath string) error {
	// Use buffered writer for efficiency
	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()
	writer := bufio.NewWriter(file)
	_, err = writer.WriteString(text)
	if err != nil {
		return err
	}
	return writer.Flush()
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
	doc.Find("script").Remove()
	doc.Find("style").Remove()
	doc.Find("noscript").Remove()
	doc.Find("nav").Remove()
	doc.Find("form").Remove()
	doc.Find("iframe").Remove()
	doc.Find("menu").Remove()

	var contentBuilder strings.Builder
	var foundSpecificContent = false

	doc.Find("main, section, div, article, div[role='main'], div.main-content, div.post-content").Each(func(i int, s *goquery.Selection) {
		contentBuilder.WriteString(s.Text())
		contentBuilder.WriteString("\n\n")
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
			content, err := scrapeCleanText(r.ResultUrl)
			if err != nil {
				log.Printf("Error scraping the url : %s | %v\n ", r.ResultUrl, err)
				continue
			}
			if content == "" {
				log.Printf("Skipping empty content for %d.%s \n", r.ResultRank, r.ResultTitle)
				continue
			}
			newTitle := sanitizeFileName(r.ResultTitle)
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
