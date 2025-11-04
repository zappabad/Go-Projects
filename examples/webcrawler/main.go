package main

import (
	"fmt"
	"sync"

	"runtime" // Used to simply "prove" that I'm using multiple goroutines at the same time
)

// Crawl uses fetcher to recursively crawl
// pages starting with url, to a maximum of depth.
func Crawl(url string, depth int, fetcher Fetcher, visited_urls *SafeURLMap, wg *sync.WaitGroup) {
	defer wg.Done()

	if depth <= 0 {
		return
	}
	// Check if URL has already been visited. I so, simply return
	if visited_urls.CheckVisit(url) {
		return
	}

	// Otherwise, mark it for visit
	visited_urls.MarkVisit(url)

	// Print the number of goroutines currently running to show concurrency
	fmt.Printf("[goroutines: %d] crawling %s\n", runtime.NumGoroutine(), url)

	// Fetch the URL
	body, urls, err := fetcher.Fetch(url)
	if err != nil {
		fmt.Println(err)
		return
	}

	// Record the visited URL and its page info
	page_info := fakeResult{body: body, urls: urls}
	visited_urls.RecordVisitedURLs(url, &page_info)

	fmt.Printf("found: %s %q\n", url, body)

	// Recursively crawl the found URLs inside the current URL
	for _, u := range urls {
		wg.Add(1)
		go Crawl(u, depth-1, fetcher, visited_urls, wg)
	}
}

func main() {
	// Start a variable to track visited URLs
	visited_urls := SafeURLMap{url_map: make(map[string]URLMap)}
	var wg sync.WaitGroup

	wg.Add(1)
	go Crawl("https://golang.org/", 4, fetcher, &visited_urls, &wg)

	wg.Wait()
}
