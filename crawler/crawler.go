// Package crawler
package crawler

import (
	"fmt"
	"net/url"
	"sync"

	"github.com/dbrittoricky/go-web-crawler/fetcher"
	"github.com/dbrittoricky/go-web-crawler/parser"
	"github.com/dbrittoricky/go-web-crawler/store"
)

type Crawler struct {
	seedHost string
	maxDepth int
	store    *store.URLStore
	fetcher  fetcher.Fetcher

	// sem -> semaphore => limits the amount of actively running goroutines
	// "Only x amount of goroutines can access the resources at a time, the others are blocked until an active one finishes"
	sem chan struct{}

	// pauses the main fucntion until all the goroutines are complete
	// without this the program would exit after the first crawl
	wg sync.WaitGroup
}

func New(seedURL string, maxDepth, maxWorkers int) (*Crawler, error) {
	parsed, err := url.Parse(seedURL)
	if err != nil {
		return nil, fmt.Errorf("invalid seed url: %w", err)
	}

	return &Crawler{
		seedHost: parsed.Host,
		maxDepth: maxDepth,
		store:    &store.URLStore{},
		fetcher:  fetcher.New(),
		sem:      make(chan struct{}, maxWorkers),
	}, nil
}

// Crawl runs the first crawler
// add 1 to the WaitGroup to indicate a routine is still running
// tell the program to wait until WaitGroup count == 0
func (c *Crawler) Crawl(seedURL string) {
	c.wg.Add(1)
	go c.crawl(seedURL, 0)
	c.wg.Wait()
}

// crawl contains the actual crawling logic
func (c *Crawler) crawl(rawURL string, depth int) {
	defer c.wg.Done() // decrement the WaitGroup counter, indicating the goroutine completed its task

	if depth > c.maxDepth {
		return
	}

	if c.store.Visit(rawURL) {
		return
	}

	parsed, err := url.Parse(rawURL)

	// some anchors can have outlinks leading to a different host
	if err != nil || parsed.Host != c.seedHost {
		return
	}

	// add an empty struct to the channel, basically a token saying 'this spot is reserved by a goroutine'
	c.sem <- struct{}{}
	defer func() { <-c.sem }() // remove the 'token' when done essentially freeing a space for another goroutine

	// get the html body from fetcher
	body, err := c.fetcher.Fetch(rawURL)
	if err != nil {
		return
	}

	fmt.Printf("  [depth %d] %s\n", depth, rawURL)

	// pass the body to the parser to get a list of relative links
	links := parser.ExtractLinks(rawURL, body)

	// spawn more goroutines for subsequent links
	for _, link := range links {
		c.wg.Add(1)
		go c.crawl(link, depth+1)
	}
}
