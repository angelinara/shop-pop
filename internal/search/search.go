// Package search finds product links on a shop's search page.
package search

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"golang.org/x/net/html"

	"github.com/angelinara/shop-pop/internal/fetch"
	"github.com/angelinara/shop-pop/internal/product"
)

// Result is one link.
type Result struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

// ErrNotSearchable means the shop has no search URL.
var ErrNotSearchable = errors.New("retailer is not searchable")

// Find searches the shop for query.
func Find(ctx context.Context, client *http.Client, r product.Retailer, query string) ([]Result, error) {
	if r.Search == "" {
		return nil, fmt.Errorf("%s: %w", r.ID, ErrNotSearchable)
	}

	pageURL := strings.ReplaceAll(r.Search, "{query}", url.QueryEscape(query))

	body, err := fetch.Download(ctx, client, pageURL)
	if err != nil {
		return nil, fmt.Errorf("search %s: %w", r.ID, err)
	}

	return Links(pageURL, r.Domain, query, body), nil
}

// Links returns the links on domain whose text has a word of query.
func Links(pageURL, domain, query string, body []byte) []Result {
	base, err := url.Parse(pageURL)
	if err != nil {
		return nil
	}

	results := []Result{}

	for _, a := range anchors(body) {
		u, err := base.Parse(a.href)
		if err != nil || u.Host != domain {
			continue
		}

		if hasWord(a.text, query) {
			results = append(results, Result{Name: a.text, URL: u.String()})
		}
	}

	return results
}

// hasWord reports whether linkText has a word of query.
func hasWord(linkText, query string) bool {
	linkText = strings.ToLower(linkText)
	query = strings.ToLower(query)

	words := strings.FieldsSeq(query)

	for w := range words {
		if strings.Contains(linkText, w) {
			return true
		}
	}

	return false
}

// anchor is a link and its text.
type anchor struct {
	href string
	text string
}

// anchors returns every link on the page.
func anchors(body []byte) []anchor {
	var (
		all  []anchor
		open *anchor
		text strings.Builder
	)

	z := html.NewTokenizer(bytes.NewReader(body))

	for {
		switch z.Next() {
		case html.ErrorToken:
			return all
		case html.StartTagToken:
			tag := z.Token()
			if tag.Data == "a" && attr(tag, "href") != "" {
				open = &anchor{href: attr(tag, "href")}
				text.Reset()
			}
		case html.TextToken:
			if open != nil {
				text.WriteString(" " + string(z.Text()))
			}
		case html.EndTagToken:
			name, _ := z.TagName()
			if open != nil && string(name) == "a" {
				open.text = strings.Join(strings.Fields(text.String()), " ")
				all = append(all, *open)
				open = nil
			}
		case html.SelfClosingTagToken, html.CommentToken, html.DoctypeToken:
		}
	}
}

// attr returns the tag's attribute, or "".
func attr(tag html.Token, key string) string {
	for _, a := range tag.Attr {
		if a.Key == key {
			return a.Val
		}
	}

	return ""
}
