package main

import (
	"bufio"
	"fmt"
	"log"
	"net/http"
	"os"
	"regexp"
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

	var wg sync.WaitGroup
	resultsChannel := make(chan ScrapedPage, len(searchResults))
	log.Println("starting concurrent scraping...")
	for _, result := range searchResults {
		if !strings.HasPrefix(result.ResultUrl, "http") {
			log.Printf("Skipping invalid URL : %s \n", result.ResultUrl)
			continue
		}
		wg.Add(1)

		go func(r GoogleSearchResult) {
			defer wg.Done()
			log.Printf("Scraping URL: %s\n", r.ResultUrl)
			content, err := scrapeCleanText(r.ResultUrl)
			if err != nil {
				resultsChannel <- ScrapedPage{URL: r.ResultUrl, Rank: r.ResultRank, Title: r.ResultTitle, Error: err}
				return
			}
			resultsChannel <- ScrapedPage{URL: r.ResultUrl, Rank: r.ResultRank, Title: r.ResultTitle, Content: content}
		}(result)
	}
	go func() {
		wg.Wait()
		close(resultsChannel)
	}()

	var allScrapedPages []ScrapedPage
	for ScrapedPage := range resultsChannel {
		allScrapedPages = append(allScrapedPages, ScrapedPage)
	}

	log.Println("All scraping go routines has finished.. lesgoo ...")

	for _, page := range allScrapedPages {
		if page.Error != nil {
			log.Printf("Error scraping the url : %s | %v\n ", page.URL, page.Error)
			continue
		}
		newTitle := sanitizeFileName(page.Title)
		filename := fmt.Sprintf("results/page_%d_%s.txt", page.Rank, newTitle)
		log.Printf("Successfully scraped %d . %s , URL : %s ", page.Rank, page.Title, page.URL)
		err := SaveTextToFile(page.Content, filename)

		if err != nil {
			log.Printf("Error saving content for %d.%s \n", page.Rank, page.Title)
		} else {
			log.Printf("File successfully saved to %s\n", filename)
		}
	}
	fmt.Print("\n\n---Completed Lets gooo!---\n\n")
}
