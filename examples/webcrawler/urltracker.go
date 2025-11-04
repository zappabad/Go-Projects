package main

import (
	"fmt"
	"sync"
)

type Fetcher interface {
	// Fetch returns the body of URL and
	// a slice of URLs found on that page.
	Fetch(url string) (body string, urls []string, err error)
}

type SafeURLMap struct {
	mu      sync.Mutex
	url_map map[string]URLMap
}

type URLMap struct {
	marked_for_fetching bool
	page_info           *fakeResult
}

func (s *SafeURLMap) CheckVisit(url string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.url_map[url].marked_for_fetching
}

func (s *SafeURLMap) MarkVisit(url string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	val := s.url_map[url]
	val.marked_for_fetching = true
	s.url_map[url] = val
}

func (s *SafeURLMap) RecordVisitedURLs(url string, info *fakeResult) {
	s.mu.Lock()
	defer s.mu.Unlock()

	val, ok := s.url_map[url]
	if !ok {
		val = URLMap{
			marked_for_fetching: true,
		}
	}
	val.page_info = info
	s.url_map[url] = val
}

// fakeFetcher is Fetcher that returns canned results.
type fakeFetcher map[string]*fakeResult

type fakeResult struct {
	body string
	urls []string
}

func (f fakeFetcher) Fetch(url string) (string, []string, error) {
	if res, ok := f[url]; ok {
		return res.body, res.urls, nil
	}
	return "", nil, fmt.Errorf("not found: %s", url)
}

// fetcher is a populated fakeFetcher.
var fetcher = fakeFetcher{
	"https://golang.org/": &fakeResult{
		"The Go Programming Language",
		[]string{
			"https://golang.org/pkg/",
			"https://golang.org/cmd/",
		},
	},
	"https://golang.org/pkg/": &fakeResult{
		"Packages",
		[]string{
			"https://golang.org/",
			"https://golang.org/cmd/",
			"https://golang.org/pkg/fmt/",
			"https://golang.org/pkg/os/",
		},
	},
	"https://golang.org/pkg/fmt/": &fakeResult{
		"Package fmt",
		[]string{
			"https://golang.org/",
			"https://golang.org/pkg/",
		},
	},
	"https://golang.org/pkg/os/": &fakeResult{
		"Package os",
		[]string{
			"https://golang.org/",
			"https://golang.org/pkg/",
		},
	},
}
