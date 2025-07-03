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
