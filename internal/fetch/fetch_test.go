package fetch

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func readPage(t *testing.T, name string) []byte {
	t.Helper()

	body, err := os.ReadFile(filepath.Join("testdata", name)) //nolint:gosec // test pages in testdata
	if err != nil {
		t.Fatal(err)
	}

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

		err := json.Unmarshal(b, &v)
		if err != nil {
			t.Fatalf("block is not a JSON object: %v", err)
		}

		types = append(types, v.Type)
	}

	return types
}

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
	}

	for _, tt := range tests {
		t.Run(tt.page, func(t *testing.T) {
			got, err := Extract("https://shop.test/p/1", readPage(t, tt.page))
			if err != nil {
				t.Fatalf("Extract() error = %v", err)
			}

			if types := ldTypes(t, got.JSONLD); strings.Join(types, ",") != strings.Join(tt.types, ",") {
				t.Errorf("JSON-LD types = %v, want %v", types, tt.types)
			}

			var sb strings.Builder
			for _, b := range got.JSONLD {
				sb.Write(b)
			}

			all := sb.String()

			for _, want := range tt.has {
				if !strings.Contains(all, want) {
					t.Errorf("JSON-LD has no %s", want)
				}
			}

			if got.URL != "https://shop.test/p/1" {
				t.Errorf("URL = %q", got.URL)
			}
		})
	}
}

func TestExtract(t *testing.T) {
	page := []byte(`<html><head><title>Shop</title>
		<script type="application/ld+json">{"@type":"Product","name":"Balm 40ml"}</script>
		<script type="application/ld+json">{not json</script>
		<script>var price = {"@type":"Product","price":99};</script></head>
		<body><h1>Balm 40ml</h1><p>£11.00</p></body></html>`)

	got, err := Extract("https://shop.test/p/1", page)
	if err != nil {
		t.Fatalf("Extract() error = %v", err)
	}

	want := Page{
		URL:    "https://shop.test/p/1",
		JSONLD: []json.RawMessage{json.RawMessage(`{"@type":"Product","name":"Balm 40ml"}`)},
	}

	gotJSON, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}

	wantJSON, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}

	if string(gotJSON) != string(wantJSON) {
		t.Errorf("Extract() =\n %s\nwant\n %s", gotJSON, wantJSON)
	}
}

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
			if err != nil {
				t.Fatalf("Extract() error = %v, want nil", err)
			}

			if len(got.JSONLD) != 1 {
				t.Errorf("got %d JSON-LD blocks, want 1", len(got.JSONLD))
			}
		})
	}
}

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
			if !errors.Is(err, ErrNoProduct) {
				t.Errorf("Extract() error = %v, want %v", err, ErrNoProduct)
			}
		})
	}
}

func TestGet(t *testing.T) {
	body := readPage(t, "johnlewis-product.html")

	var gotAgent string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAgent = r.Header.Get("User-Agent")
		_, _ = w.Write(body)
	}))
	defer srv.Close()

	got, err := Get(context.Background(), srv.Client(), srv.URL+"/p109272661")
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if len(got.JSONLD) != 4 {
		t.Errorf("got %d JSON-LD blocks, want 4", len(got.JSONLD))
	}

	if gotAgent != userAgent {
		t.Errorf("User-Agent = %q, want the browser one", gotAgent)
	}
}

func TestGetBadStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	defer srv.Close()

	_, err := Get(context.Background(), srv.Client(), srv.URL)

	want := "get " + srv.URL + ": status 403"
	if err == nil || err.Error() != want {
		t.Errorf("Get() error = %v, want %q", err, want)
	}
}
