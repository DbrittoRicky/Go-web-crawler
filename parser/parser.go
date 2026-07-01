// Package parser
package parser

import (
	"bytes"
	"net/url"

	"golang.org/x/net/html"
)

// ExtractLinks -> the name is self explanatory
func ExtractLinks(pageURL string, body []byte) []string {
	// parse the base url into a formatted struct
	// this will later be used to parse relative urls
	base, err := url.Parse(pageURL)
	if err != nil {
		return nil
	}

	// the body contains raw stream bytes -> "<html><body><h1>Hello</h1><a href='/about'>About Us</a></body></html>"
	// to the computer its all text
	// parsing the html will essentially create a DOM for it
	// making traversal easier
	doc, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return nil
	}

	var links []string

	// a recursuve function
	// it will look for anchor(<a>) tags and extract relative links form its 'href' attribute
	var walk func(*html.Node)

	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "a" {
			for _, attr := range n.Attr {
				if attr.Key == "href" {
					// relative urls only contain the path -> '/about', '/contacts'
					// and not the full url
					// which is why we parse it relative to the base url
					resolved, err := base.Parse(attr.Val) // parse the relative url against the base url
					if err != nil {
						continue
					}

					// ignore other protocols like 'mailto:' -> emails and 'javascript:' -> scripts
					if resolved.Scheme == "http" || resolved.Scheme == "https" {
						resolved.Fragment = ""
						links = append(links, resolved.String())
					}
				}
			}
		}

		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}

	walk(doc)
	return links
}
