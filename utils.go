package main

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/PuerkitoBio/goquery"
	"golang.org/x/net/html/charset"
)

func SaveTextToFile(text, filePath string) error {
	// Clean the text to ensure valid UTF-8
	cleanedText := ValidateAndCleanContent(text)

	// Use buffered writer for efficiency
	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()
	writer := bufio.NewWriter(file)
	_, err = writer.WriteString(cleanedText)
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

	// Convert to UTF-8 if needed
	contentType := res.Header.Get("Content-Type")
	reader, err := charset.NewReader(res.Body, contentType)
	if err != nil {
		// If charset detection fails, try to read as-is
		reader = res.Body
	}

	// Read the response body
	body, err := io.ReadAll(reader)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w", err)
	}

	// Clean the body to ensure valid UTF-8
	cleanBody := CleanUTF8(string(body))

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(cleanBody))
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

	// Final UTF-8 cleaning and validation
	cleanedText = ValidateAndCleanContent(cleanedText)

	return cleanedText, nil
}

func SanitizeFileName(name string) string {
	name = strings.ReplaceAll(name, " ", "_")
	re := regexp.MustCompile(`[^a-zA-Z0-9_-]`)
	name = re.ReplaceAllString(name, "")
	return name
}

// CleanUTF8 removes invalid UTF-8 sequences and replaces them with replacement characters
func CleanUTF8(text string) string {
	if utf8.ValidString(text) {
		return text
	}

	// First pass: use Go's built-in function to replace invalid sequences
	cleaned := strings.ToValidUTF8(text, "")

	// Second pass: remove or replace problematic characters
	var result strings.Builder
	result.Grow(len(cleaned))

	for _, r := range cleaned {
		// Skip null bytes and other control characters that might cause issues
		if r == 0 || (r >= 1 && r <= 31 && r != 9 && r != 10 && r != 13) {
			continue
		}

		// Skip replacement characters if they're not in the original
		if r == utf8.RuneError {
			continue
		}

		// Skip surrogate pairs (invalid in UTF-8)
		if r >= 0xD800 && r <= 0xDFFF {
			continue
		}

		result.WriteRune(r)
	}

	return result.String()
}

// ValidateAndCleanContent performs additional validation and cleaning
func ValidateAndCleanContent(content string) string {
	// Remove null bytes
	content = strings.ReplaceAll(content, "\x00", "")

	// Clean UTF-8
	content = CleanUTF8(content)

	// Normalize line endings
	content = strings.ReplaceAll(content, "\r\n", "\n")
	content = strings.ReplaceAll(content, "\r", "\n")

	return content
}
