// Package fetch downloads a product page and returns its schema.org JSON-LD, the
// standard data shops publish for search engines. It has no code for any
// particular site. The /shop-add skill reads whatever fields the JSON-LD has and
// leaves the rest empty.
package fetch

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"

	"golang.org/x/net/html"
)

// Page is what `shop-pop fetch` prints for a product page.
type Page struct {
	URL    string            `json:"url"`
	JSONLD []json.RawMessage `json:"jsonld"` // every valid JSON-LD block, as written on the page
}

// ErrNoProduct means the page has no schema.org Product or ProductGroup, such as
// a bot wall.
var ErrNoProduct = errors.New("no product data on the page")

// userAgent is a browser's, because some shops, such as ASOS, reject Go's default.
const userAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"

// maxPage stops a huge or endless response from filling memory.
const maxPage = 10 << 20

// Get downloads the product page at pageURL and extracts it.
func Get(ctx context.Context, client *http.Client, pageURL string) (Page, error) {
	body, err := Download(ctx, client, pageURL)
	if err != nil {
		return Page{}, err
	}

	return Extract(pageURL, body)
}

// Download gets the page at pageURL with a browser's headers, failing on any status
// but 200.
func Download(ctx context.Context, client *http.Client, pageURL string) ([]byte, error) {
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

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("get %s: status %d", pageURL, resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxPage))
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", pageURL, err)
	}

	return body, nil
}

// Extract returns the JSON-LD blocks of a page downloaded from pageURL. It fails
// with ErrNoProduct if no block describes a product.
func Extract(pageURL string, body []byte) (Page, error) {
	page := Page{URL: pageURL, JSONLD: []json.RawMessage{}}

	z := html.NewTokenizer(bytes.NewReader(body))
	inLD := false

	for {
		switch z.Next() {
		case html.ErrorToken:
			if !hasProduct(page.JSONLD) {
				return Page{}, ErrNoProduct
			}

			return page, nil
		case html.StartTagToken:
			name, hasAttr := z.TagName()
			inLD = string(name) == "script" && hasAttr && isLDScript(z)
		case html.TextToken:
			block := bytes.TrimSpace(z.Text())
			if inLD && json.Valid(block) {
				page.JSONLD = append(page.JSONLD, bytes.Clone(block))
			}
		case html.EndTagToken, html.SelfClosingTagToken, html.CommentToken, html.DoctypeToken:
			inLD = false
		}
	}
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

// hasProduct reports whether any block is, or holds, a schema.org Product or
// ProductGroup.
func hasProduct(blocks []json.RawMessage) bool {
	for _, block := range blocks {
		var v any

		_ = json.Unmarshal(block, &v) // blocks were checked with json.Valid

		if isProduct(v) {
			return true
		}
	}

	return false
}

func isProduct(v any) bool {
	switch v := v.(type) {
	case []any:
		return slices.ContainsFunc(v, isProduct)
	case map[string]any:
		if isProductType(v["@type"]) {
			return true
		}

		return isProduct(v["@graph"])
	}

	return false
}

// isProductType reports whether a JSON-LD @type, which may be one type or a list
// of them, includes Product or ProductGroup.
func isProductType(t any) bool {
	switch t := t.(type) {
	case string:
		return t == "Product" || t == "ProductGroup"
	case []any:
		return slices.ContainsFunc(t, isProductType)
	}

	return false
}

// closeBody closes a response body. A close error can't change a page already
// read, so it's dropped.
func closeBody(body io.Closer) {
	_ = body.Close()
}
