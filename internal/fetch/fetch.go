// Package fetch downloads a product page and reads its offers from its schema.org
// JSON-LD, the standard data shops publish for search engines. It has no code for
// any particular site, and leaves out what the JSON-LD doesn't have.
package fetch

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"golang.org/x/net/html"

	"github.com/angelinara/shop-pop/internal/product"
)

// ErrNoProduct means the page has no schema.org Product or ProductGroup, such as
// a bot wall.
var ErrNoProduct = errors.New("no product data on the page")

// userAgent is a browser's, because some shops, such as ASOS, reject Go's default.
const userAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"

// maxPage stops a huge or endless response from filling memory.
const maxPage = 10 << 20

// Get downloads shop's product page at pageURL and returns its listings.
func Get(ctx context.Context, client *http.Client, shop product.Retailer, pageURL string) ([]Listing, error) {
	body, err := Download(ctx, client, shop, pageURL)
	if err != nil {
		return nil, err
	}

	return Extract(shop.ID, pageURL, body)
}

// Download gets shop's page at pageURL with a browser's headers, failing on any
// status but 200, or on a redirect to a host that isn't one of shop's domains.
func Download(ctx context.Context, client *http.Client, shop product.Retailer, pageURL string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, pageURL, nil)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}

	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml")
	req.Header.Set("Accept-Language", "en-GB,en;q=0.9")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("get %s: %w", pageURL, err)
	}

	defer closeBody(resp.Body)

	// resp.Request is the last request made, after any redirects.
	host := resp.Request.URL.Host
	if host != req.URL.Host && !shop.Owns(host) {
		return nil, fmt.Errorf("get %s: redirected to %s, which isn't %s", pageURL, host, shop.ID)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("get %s: status %d", pageURL, resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxPage))
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", pageURL, err)
	}

	return body, nil
}

// Extract returns the listing pageURL points to, from its page's JSON-LD, or every
// listing on the page if it can't tell. It fails with ErrNoProduct if no block
// describes a product.
func Extract(retailer, pageURL string, body []byte) ([]Listing, error) {
	var listings []Listing

	for _, block := range readBlocks(body) {
		for _, p := range findProducts(block) {
			listings = append(listings, readListings(p, retailer, pageURL)...)
		}
	}

	if len(listings) == 0 {
		return nil, ErrNoProduct
	}

	return pick(listings, pageURL), nil
}

// readBlocks returns every valid JSON-LD block on the page.
func readBlocks(body []byte) []any {
	var blocks []any

	z := html.NewTokenizer(bytes.NewReader(body))
	inLD := false

	for {
		switch z.Next() {
		case html.ErrorToken:
			return blocks
		case html.StartTagToken:
			name, hasAttr := z.TagName()
			inLD = string(name) == "script" && hasAttr && isLDScript(z)
		case html.TextToken:
			block := z.Text()
			if inLD && json.Valid(block) {
				blocks = append(blocks, parse(block))
			}
		case html.EndTagToken, html.SelfClosingTagToken, html.CommentToken, html.DoctypeToken:
			inLD = false
		}
	}
}

// parse reads a valid JSON block, keeping each number as it's written.
func parse(block []byte) any {
	var v any

	decoder := json.NewDecoder(bytes.NewReader(block))
	decoder.UseNumber()

	_ = decoder.Decode(&v) // the block was checked with json.Valid

	return v
}

// isLDScript reports whether the current tag's type is application/ld+json,
// ignoring case and surrounding spaces. The tokenizer lowercases attribute names.
func isLDScript(z *html.Tokenizer) bool {
	for {
		key, val, more := z.TagAttr()
		if string(key) == "type" && strings.EqualFold(strings.TrimSpace(string(val)), "application/ld+json") {
			return true
		}

		if !more {
			return false
		}
	}
}

// closeBody closes a response body. A close error can't change a page already
// read, so it's dropped.
func closeBody(body io.Closer) {
	_ = body.Close()
}
