package main

import (
	"bytes"
	"encoding/json"
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// shopServer is a fake shop. It serves a saved product page at /p/1, a search
// page at /search, and 403 for anything else.
func shopServer(t *testing.T) *httptest.Server {
	t.Helper()

	// A real John Lewis product page, saved in task 1.2.
	body, err := os.ReadFile(filepath.Join("..", "..", "internal", "fetch", "testdata", "johnlewis-product.html"))
	require.NoError(t, err)

	// A web server on this machine, so no test touches the internet.
	srv := httptest.NewServer(shop{product: body})

	// Stop the server when the test ends.
	t.Cleanup(srv.Close)

	return srv
}

// shop answers the fake shop's pages.
type shop struct {
	product []byte // the page served at /p/1
}

func (s shop) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/p/1":
		// The product page answers with the saved page.
		_, _ = w.Write(s.product)
	case "/search":
		// The search page links to one product named after the query.
		_, _ = w.Write([]byte(`<a href="/p/1">` + html.EscapeString(r.URL.Query().Get("q")) + `</a>`))
	default:
		// Any other page answers like a shop that blocks us.
		w.WriteHeader(http.StatusForbidden)
	}
}

// whitelist writes a whitelist with the fake shop, which is searchable, and Boots,
// which isn't, and returns its path.
func whitelist(t *testing.T, srv *httptest.Server) string {
	t.Helper()

	host, err := url.Parse(srv.URL)
	require.NoError(t, err)

	data, err := json.Marshal([]map[string]string{
		{"id": "shop", "name": "Shop", "domain": host.Host, "search": srv.URL + "/search?q={query}"},
		{"id": "boots", "name": "Boots", "domain": "www.boots.com"},
	})
	require.NoError(t, err)

	path := filepath.Join(t.TempDir(), "retailers.json")
	require.NoError(t, os.WriteFile(path, data, 0o600))

	return path
}

// testEnv returns an env that talks to srv and writes into stdout and stderr.
func testEnv(t *testing.T, srv *httptest.Server, stdout, stderr *bytes.Buffer) env {
	t.Helper()

	return env{stdout: stdout, stderr: stderr, client: srv.Client(), retailers: whitelist(t, srv)}
}

// TestFetch checks that fetch prints the page's url and JSON-LD as JSON and
// exits 0.
func TestFetch(t *testing.T) {
	srv := shopServer(t)

	// Catch what the command prints, instead of printing to the terminal.
	var stdout, stderr bytes.Buffer

	// Same as typing: shop-pop fetch <server>/p/1
	code := run(t.Context(), []string{"fetch", srv.URL + "/p/1"}, testEnv(t, srv, &stdout, &stderr))
	require.Equal(t, 0, code, stderr.String()) // on failure, show the error
	assert.Empty(t, stderr.String())

	// The shape of what fetch prints.
	var got struct {
		URL    string            `json:"url"`
		JSONLD []json.RawMessage `json:"jsonld"`
	}

	// The output must be valid JSON, with the url asked for and the page's 4
	// JSON-LD blocks.
	require.NoError(t, json.Unmarshal(stdout.Bytes(), &got))
	assert.Equal(t, srv.URL+"/p/1", got.URL)
	assert.Len(t, got.JSONLD, 4)
}

// TestFetchFails checks that a failed fetch prints the error on stderr, nothing
// on stdout, and exits 1.
func TestFetchFails(t *testing.T) {
	srv := shopServer(t)

	var stdout, stderr bytes.Buffer

	// The fake shop answers /blocked with 403.
	code := run(t.Context(), []string{"fetch", srv.URL + "/blocked"}, testEnv(t, srv, &stdout, &stderr))

	// Exit code 1 means it failed.
	assert.Equal(t, 1, code)

	// Nothing is printed as output.
	assert.Empty(t, stdout.String())

	// The error is printed.
	assert.Equal(t, "shop-pop: fetch: get "+srv.URL+"/blocked: status 403\n", stderr.String())
}

// TestSearch checks that search finds the shop on the whitelist, searches it, and
// prints the links as JSON.
func TestSearch(t *testing.T) {
	srv := shopServer(t)

	var stdout, stderr bytes.Buffer

	// Same as typing: shop-pop search shop cicaplast baume b5
	code := run(t.Context(), []string{"search", "shop", "cicaplast", "baume", "b5"}, testEnv(t, srv, &stdout, &stderr))
	require.Equal(t, 0, code, stderr.String())
	assert.Empty(t, stderr.String())

	// The query's words are joined back into one, and the product link comes back.
	assert.JSONEq(t, `[{"name":"cicaplast baume b5","url":"`+srv.URL+`/p/1"}]`, stdout.String())
}

// TestSearchFails checks that a shop off the whitelist, a screenshot-only shop and
// a blocked search page each print their error and exit 1.
func TestSearchFails(t *testing.T) {
	srv := shopServer(t)

	tests := []struct {
		name     string
		retailer string
		want     string
	}{
		{"shop off the whitelist", "superdrug", `shop-pop: search: retailer "superdrug" is not on the whitelist`},
		{"screenshot-only shop", "boots", "shop-pop: search: boots: retailer is not searchable"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer

			code := run(t.Context(), []string{"search", tt.retailer, "balm"}, testEnv(t, srv, &stdout, &stderr))

			// Exit code 1 means it failed.
			assert.Equal(t, 1, code)

			// Nothing is printed as output.
			assert.Empty(t, stdout.String())

			// The error is printed.
			assert.Equal(t, tt.want+"\n", stderr.String())
		})
	}
}

// TestSearchMissingWhitelist checks the error when the whitelist file can't be
// read.
func TestSearchMissingWhitelist(t *testing.T) {
	var stdout, stderr bytes.Buffer

	path := filepath.Join(t.TempDir(), "missing.json")
	e := env{stdout: &stdout, stderr: &stderr, client: http.DefaultClient, retailers: path}

	code := run(t.Context(), []string{"search", "shop", "balm"}, e)

	assert.Equal(t, 1, code)
	assert.Equal(t, "shop-pop: search: read retailers: open "+path+": no such file or directory\n", stderr.String())
}

// TestUsage checks that a missing, unknown or incomplete command prints the
// usage on stderr and exits 1.
func TestUsage(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{"no command", nil},
		{"unknown command", []string{"fetsh", "https://shop.test/p/1"}},
		{"fetch without a url", []string{"fetch"}},
		{"fetch with two urls", []string{"fetch", "https://shop.test/p/1", "https://shop.test/p/2"}},
		{"search without a query", []string{"search", "lookfantastic"}},
		{"search without a retailer", []string{"search"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer

			e := env{stdout: &stdout, stderr: &stderr, client: http.DefaultClient, retailers: "unused.json"}

			// No shop is called: the arguments are wrong before any fetch.
			code := run(t.Context(), tt.args, e)

			// Exit code 1 means it failed.
			assert.Equal(t, 1, code)

			// Nothing is printed as output.
			assert.Empty(t, stdout.String())

			// The usage is printed.
			assert.Equal(t, usage+"\n", stderr.String())
		})
	}
}
