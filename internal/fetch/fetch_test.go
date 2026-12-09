package fetch

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func readPage(t *testing.T, name string) []byte {
	t.Helper()

	body, err := os.ReadFile(filepath.Clean(filepath.Join("testdata", name)))
	require.NoError(t, err)

	return body
}

// ldTypes returns the @type of each top-level JSON-LD block.
func ldTypes(t *testing.T, blocks []json.RawMessage) []string {
	t.Helper()

	types := make([]string, 0, len(blocks))

	for _, b := range blocks {
		var v struct {
			Type string `json:"@type"`
		}

		require.NoError(t, json.Unmarshal(b, &v))

		types = append(types, v.Type)
	}

	return types
}

// TestExtractSavedPages checks each saved shop page: the JSON-LD blocks it
// returns, and that they hold the prices and EANs we expect.
func TestExtractSavedPages(t *testing.T) {
	tests := []struct {
		page  string
		types []string
		has   []string // must appear in the JSON-LD
	}{
		{"lookfantastic-product.html", []string{"ProductGroup", "BreadcrumbList"}, []string{`"price":11`, `"price":16.39`}},
		{"cultbeauty-product.html", []string{"ProductGroup", "BreadcrumbList"}, []string{`"price":11`, `"price":19.9`}},
		{"spacenk-product.html", []string{"WebPage", "ProductGroup"}, []string{`"price":"21.00"`, `"gtin13":"8809803532549"`}},
		{"johnlewis-product.html", []string{"Product", "Organization", "WebSite", "WebPage"}, []string{`"price":"60.00"`}},
		{"asos-product.html", []string{"Product", "BreadcrumbList"}, []string{`Cicapair Gentle Foam Cleanser 150ml`}},
		{"selfridges-product.html", []string{"BreadcrumbList", "ProductGroup"}, []string{`"price":"8.80"`, `"size":"30ml"`}},
	}

	for _, tt := range tests {
		t.Run(tt.page, func(t *testing.T) {
			got, err := Extract("https://shop.test/p/1", readPage(t, tt.page))
			require.NoError(t, err)

			assert.Equal(t, "https://shop.test/p/1", got.URL)
			assert.Equal(t, tt.types, ldTypes(t, got.JSONLD))

			var all strings.Builder
			for _, b := range got.JSONLD {
				all.Write(b)
			}

			for _, want := range tt.has {
				assert.Contains(t, all.String(), want)
			}
		})
	}
}

// TestExtract checks that only valid JSON-LD blocks are returned, skipping
// invalid JSON and plain scripts.
func TestExtract(t *testing.T) {
	page := []byte(`<html><head><title>Shop</title>
		<script type="application/ld+json">{"@type":"Product","name":"Balm 40ml"}</script>
		<script type="application/ld+json">{not json</script>
		<script>var price = {"@type":"Product","price":99};</script></head>
		<body><h1>Balm 40ml</h1><p>£11.00</p></body></html>`)

	got, err := Extract("https://shop.test/p/1", page)
	require.NoError(t, err)

	want := Page{
		URL:    "https://shop.test/p/1",
		JSONLD: []json.RawMessage{json.RawMessage(`{"@type":"Product","name":"Balm 40ml"}`)},
	}
	assert.Equal(t, want, got)
}

// TestExtractFindsProduct checks the standard ways a product can appear: in
// @graph, in a list, with a list @type, and with an oddly written script type.
func TestExtractFindsProduct(t *testing.T) {
	tests := []struct {
		name string
		page string
	}{
		{"inside @graph", `<script type="application/ld+json">{"@graph":[{"@type":"WebPage"},{"@type":"Product","name":"A"}]}</script>`},
		{"in a top-level list", `<script type="application/ld+json">[{"@type":"WebPage"},{"@type":"ProductGroup"}]</script>`},
		{"@type is a list", `<script type="application/ld+json">{"@type":["Thing","Product"],"name":"A"}</script>`},
		{"type in capitals with spaces", `<SCRIPT TYPE=" Application/LD+JSON ">{"@type":"Product","name":"A"}</SCRIPT>`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Extract("https://shop.test/p/1", []byte(tt.page))
			require.NoError(t, err)
			assert.Len(t, got.JSONLD, 1)
		})
	}
}

// TestExtractNoProduct checks that pages without a JSON-LD product, such as
// Boots' bot wall, fail with ErrNoProduct.
func TestExtractNoProduct(t *testing.T) {
	tests := []struct {
		name string
		page []byte
	}{
		{"boots bot wall", readPage(t, "boots-blocked.html")},
		{"no json-ld", []byte("<html><body>Balm £11</body></html>")},
		{"json-ld without a product", []byte(`<script type="application/ld+json">{"@type":"BreadcrumbList"}</script>`)},
		{"product only in a plain script", []byte(`<script>{"@type":"Product"}</script>`)},
		{"@type list without a product", []byte(`<script type="application/ld+json">{"@type":["Thing","WebPage"]}</script>`)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Extract("https://shop.test/p/1", tt.page)
			require.ErrorIs(t, err, ErrNoProduct)
		})
	}
}

// TestGet checks that Get downloads a page from a local test server and sends a
// browser User-Agent.
func TestGet(t *testing.T) {
	body := readPage(t, "johnlewis-product.html")

	page := &recorder{body: body}

	srv := httptest.NewServer(page)
	defer srv.Close()

	got, err := Get(t.Context(), srv.Client(), srv.URL+"/p109272661")
	require.NoError(t, err)

	assert.Len(t, got.JSONLD, 4)
	assert.Equal(t, userAgent, page.agent)
}

// TestGetBadStatus checks that a non-200 response fails with its status code.
func TestGetBadStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(forbidden))
	defer srv.Close()

	_, err := Get(t.Context(), srv.Client(), srv.URL)
	require.EqualError(t, err, "get "+srv.URL+": status 403")
}

// recorder serves body and remembers the User-Agent it was sent.
type recorder struct {
	body  []byte
	agent string
}

func (p *recorder) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p.agent = r.Header.Get("User-Agent")
	_, _ = w.Write(p.body)
}

// forbidden answers every request like a shop that blocks us.
func forbidden(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusForbidden)
}
