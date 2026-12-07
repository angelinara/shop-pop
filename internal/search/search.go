// Package search finds candidate product links on a shop's own search page. It has
// no code for any particular site: it keeps the page's links to the same shop
// whose text shares words with the query. The /shop-add skill decides which, if
// any, are the product.
package search

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/net/html"

	"github.com/angelinara/shop-pop/internal/fetch"
	"github.com/angelinara/shop-pop/internal/product"
)

// Result is one candidate link.
type Result struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

// ErrNotSearchable means the shop has no search URL on the whitelist.
var ErrNotSearchable = errors.New("retailer is not searchable")

// maxResults is how many candidates the skill gets to judge.
const maxResults = 10

// Find searches the shop for query and returns its best candidate links.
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

// link is a link on the page, with its text and how many query words it has.
type link struct {
	Result

	score int
}

// Links returns up to ten links on domain whose text shares words with query,
// best overlap first, then in page order. Relative links are resolved against
// pageURL.
func Links(pageURL, domain, query string, body []byte) []Result {
	base, err := url.Parse(pageURL)
	if err != nil {
		return nil
	}

	want := words(query)

	var found []link

	for _, a := range anchors(body) {
		u, err := base.Parse(a.href)
		if err != nil || u.Host != domain {
			continue
		}

		u.Fragment = ""

		name := strings.Join(strings.Fields(a.text), " ")

		score := overlap(want, words(name))
		if score == 0 {
			continue
		}

		found = keepBest(found, link{Result{Name: name, URL: u.String()}, score})
	}

	// Stable, so links with the same score stay in page order.
	slices.SortStableFunc(found, func(a, b link) int { return b.score - a.score })

	results := make([]Result, 0, min(len(found), maxResults))
	for _, l := range found[:min(len(found), maxResults)] {
		results = append(results, l.Result)
	}

	return results
}

// keepBest adds l, or for a URL already found keeps whichever text matches best.
// Shops often link one product several times: an image, a name, a button.
func keepBest(found []link, l link) []link {
	i := slices.IndexFunc(found, func(f link) bool { return f.URL == l.URL })
	if i < 0 {
		return append(found, l)
	}

	if l.score > found[i].score {
		found[i] = l
	}

	return found
}

// anchor is an <a> tag's href and its text.
type anchor struct {
	href string
	text string
}

// anchors returns every <a href> on the page with its text. The text is the
// words inside the link, plus any image alt text, title or aria-label, since a
// product image link often has no words of its own.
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
		case html.StartTagToken, html.SelfClosingTagToken:
			tag := z.Token()

			switch {
			case tag.Data == "a" && attr(tag, "href") != "":
				open = &anchor{href: attr(tag, "href")}
				text.Reset()
				text.WriteString(attr(tag, "title") + " " + attr(tag, "aria-label"))
			case open != nil && tag.Data == "img":
				text.WriteString(" " + attr(tag, "alt"))
			}
		case html.TextToken:
			if open != nil {
				text.WriteString(" " + string(z.Text()))
			}
		case html.EndTagToken:
			name, _ := z.TagName()
			if open != nil && string(name) == "a" {
				open.text = text.String()
				all = append(all, *open)
				open = nil
			}
		case html.CommentToken, html.DoctypeToken:
		}
	}
}

// attr returns the tag's attribute key, or "".
func attr(tag html.Token, key string) string {
	for _, a := range tag.Attr {
		if a.Key == key {
			return a.Val
		}
	}

	return ""
}

// words splits s into lowercase words of letters and digits.
func words(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}

// overlap counts the distinct words in want that also appear in have.
func overlap(want, have []string) int {
	n := 0

	for i, w := range want {
		if !slices.Contains(want[:i], w) && slices.Contains(have, w) {
			n++
		}
	}

	return n
}
