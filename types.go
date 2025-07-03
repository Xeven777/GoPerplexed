package main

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

type BraveWebResult struct {
	Title       string `json:"title"`
	URL         string `json:"url"`
	Description string `json:"description"`
}

type BraveWebResults struct {
	Results []BraveWebResult `json:"results"`
}
