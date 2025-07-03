package main

import (
	"bufio"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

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

func ScrapeCleanText(url string) (string, error) {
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

func SanitizeFileName(name string) string {
	name = strings.ReplaceAll(name, " ", "_")
	re := regexp.MustCompile(`[^a-zA-Z0-9_-]`)
	name = re.ReplaceAllString(name, "")
	return name
}
