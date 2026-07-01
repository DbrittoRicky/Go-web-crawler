// Package fetcher
package fetcher

import (
	"fmt"
	"io"
	"net/http"
	"time"
)

type Fetcher interface {
	Fetch(url string) ([]byte, error)
}

type HTTPFetcher struct {
	client *http.Client
}

func New() *HTTPFetcher {
	return &HTTPFetcher{
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (f *HTTPFetcher) Fetch(url string) ([]byte, error) {
	//'GET' the page data
	//The client.Get method will return a pointer to an http response and an error
	resp, err := f.client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("fetching %s: %w", url, err)
	}

	// Close the connection when the function finishes
	// if not closed, you will leak file descriptors and the program will eventually crash
	// 'defer' -> Do this at the very end of the function before returning
	defer resp.Body.Close()

	//'ReadAll' reads the entire HTML response into a byte slice
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	// construct a new Page pointer and fill it with the url and the Body
	return body, nil
}
