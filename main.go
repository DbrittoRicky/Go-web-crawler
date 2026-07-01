package main

import (
	"flag"
	"fmt"
	"log"

	"github.com/dbrittoricky/go-web-crawler/crawler"
)

func main() {
	// the CLI flags
	seedURL := flag.String("url", "https://golang.org", "Seed URL")
	maxDepth := flag.Int("maxDepth", 2, "Max crawl depth")
	workers := flag.Int("workers", 5, "Max concurrent fetches")

	flag.Parse()

	fmt.Printf("Starting crawl: %s (depth=%d, workers=%d)\n\n", *seedURL, *maxDepth, *workers)

	c, err := crawler.New(*seedURL, *maxDepth, *workers)
	if err != nil {
		log.Fatal(err)
	}

	c.Crawl(*seedURL)
	fmt.Println("\nDone")
}
