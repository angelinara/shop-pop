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
	"strings"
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

// whitelist writes a whitelist with the fake shop at base, which is searchable, and
// Boots, which isn't, and returns its path.
func whitelist(t *testing.T, base string) string {
	t.Helper()

	host, err := url.Parse(base)
	require.NoError(t, err)

	data, err := json.Marshal([]map[string]string{
		{"id": "shop", "name": "Shop", "domain": host.Host, "search": base + "/search?q={query}"},
		{"id": "boots", "name": "Boots", "domain": "www.boots.com"},
	})
	require.NoError(t, err)

	path := filepath.Join(t.TempDir(), "retailers.json")
	require.NoError(t, os.WriteFile(path, data, 0o600))

	return path
}

// categoryList writes a list of categories for the tests, and returns its path.
func categoryList(t *testing.T) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "categories.json")
	require.NoError(t, os.WriteFile(path, []byte(`["Skincare", "Tech"]`), 0o600))

	return path
}

// testEnv returns an env that talks to srv and writes into stdout and stderr.
func testEnv(t *testing.T, srv *httptest.Server, stdout, stderr *bytes.Buffer) env {
	t.Helper()

	return env{
		stdout:     stdout,
		stderr:     stderr,
		client:     srv.Client(),
		retailers:  whitelist(t, srv.URL),
		categories: categoryList(t),
		today:      "2026-12-10",
	}
}

// TestFetch checks that fetch prints the page's product as JSON, with an offer
// ready for add, and exits 0.
func TestFetch(t *testing.T) {
	srv := shopServer(t)

	// Catch what the command prints, instead of printing to the terminal.
	var stdout, stderr bytes.Buffer

	// Same as typing: shop-pop fetch <server>/p/1
	args := []string{"fetch", srv.URL + "/p/1"}
	e := testEnv(t, srv, &stdout, &stderr)
	context := t.Context()
	code := run(context, args, e)
	require.Equal(t, 0, code, stderr.String()) // on failure, show the error
	assert.Empty(t, stderr.String())

	// The shop's id comes from the whitelist, and the link is the one asked for.
	want := `[{
		"name": "Medik8 Hydr8 B5 Intense Hyaluronic Acid with NMF Replenish & Boost Serum, 30ml",
		"ean": "818625023836",
		"image": "https://media.johnlewiscontent.com/i/JohnLewis/109272591",
		"offer": {"retailer": "shop", "source": "fetched", "url": "` + srv.URL + `/p/1", "pricePence": 6000}
	}]`
	assert.JSONEq(t, want, stdout.String())
}

// TestFetchFails checks that a failed fetch prints the error on stderr, nothing
// on stdout, and exits 1.
func TestFetchFails(t *testing.T) {
	srv := shopServer(t)

	tests := []struct {
		name string
		url  string
		want string
	}{
		{
			name: "shop blocks us",
			url:  srv.URL + "/blocked",
			want: "get " + srv.URL + "/blocked: status 403",
		},
		{
			name: "shop off the whitelist",
			url:  "https://www.superdrug.com/p/1",
			want: `"www.superdrug.com" is not a shop on the whitelist`,
		},
		{
			name: "not a url",
			url:  "https://%",
			want: `parse "https://%": invalid URL escape "%"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer

			context := t.Context()
			args := []string{"fetch", tt.url}
			e := testEnv(t, srv, &stdout, &stderr)
			code := run(context, args, e)

			// Exit code 1 means it failed.
			assert.Equal(t, 1, code)

			// Nothing is printed as output.
			assert.Empty(t, stdout.String())

			// The error is printed.
			expected := "shop-pop: fetch: " + tt.want + "\n"
			actual := stderr.String()
			assert.Equal(t, expected, actual)
		})
	}
}

// TestSearch checks that search searches every searchable shop and prints each
// shop's links as JSON.
func TestSearch(t *testing.T) {
	srv := shopServer(t)

	var stdout, stderr bytes.Buffer

	// Same as typing: shop-pop search cicaplast baume b5
	code := run(t.Context(), []string{"search", "cicaplast", "baume", "b5"}, testEnv(t, srv, &stdout, &stderr))
	require.Equal(t, 0, code, stderr.String())
	assert.Empty(t, stderr.String())

	// The fake shop is searched, and Boots is skipped because it's screenshot-only.
	want := `[{"retailer":"shop","results":[{"name":"cicaplast baume b5","url":"` + srv.URL + `/p/1"}]}]`
	assert.JSONEq(t, want, stdout.String())
}

// TestSearchExcept checks that --except skips that shop.
func TestSearchExcept(t *testing.T) {
	srv := shopServer(t)

	var stdout, stderr bytes.Buffer

	code := run(t.Context(), []string{"search", "--except", "shop", "balm"}, testEnv(t, srv, &stdout, &stderr))
	require.Equal(t, 0, code, stderr.String())

	// The only searchable shop is skipped, so no shop is searched.
	assert.JSONEq(t, `[]`, stdout.String())
}

// TestSearchFails checks that skipping a shop off the whitelist prints the error
// and exits 1.
func TestSearchFails(t *testing.T) {
	srv := shopServer(t)

	var stdout, stderr bytes.Buffer

	code := run(t.Context(), []string{"search", "--except", "superdrug", "balm"}, testEnv(t, srv, &stdout, &stderr))

	// Exit code 1 means it failed.
	assert.Equal(t, 1, code)

	// Nothing is printed as output.
	assert.Empty(t, stdout.String())

	// The error is printed.
	assert.Equal(t, "shop-pop: search: retailer \"superdrug\" is not on the whitelist\n", stderr.String())
}

// TestSearchMissingWhitelist checks the error when the whitelist file can't be
// read.
func TestSearchMissingWhitelist(t *testing.T) {
	var stdout, stderr bytes.Buffer

	path := filepath.Join(t.TempDir(), "missing.json")
	e := env{stdout: &stdout, stderr: &stderr, client: http.DefaultClient, retailers: path}

	code := run(t.Context(), []string{"search", "balm"}, e)

	assert.Equal(t, 1, code)
	expected := "shop-pop: search: read retailers: open " + path + ": no such file or directory\n"
	actual := stderr.String()
	assert.Equal(t, expected, actual)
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
		{"search without a query", []string{"search"}},
		{"search with only a shop to skip", []string{"search", "--except", "boots"}},
		{"search with an unknown flag", []string{"search", "--shop", "boots", "balm"}},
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

// addEnv returns an env for add that reads input and saves into a products folder
// that doesn't exist yet. add fetches nothing, so the fake shop is at shop.test,
// the host of the offers it saves.
func addEnv(t *testing.T, input string, stdout, stderr *bytes.Buffer) env {
	t.Helper()

	e := testEnv(t, shopServer(t), stdout, stderr)
	e.retailers = whitelist(t, "https://shop.test")
	e.stdin = strings.NewReader(input)
	e.products = filepath.Join(t.TempDir(), "products")

	return e
}

// readProduct reads the saved file at path.
func readProduct(t *testing.T, path string) string {
	t.Helper()

	data, err := os.ReadFile(filepath.Clean(path))
	require.NoError(t, err)

	return string(data)
}

// The product saved first, then the changes made to it.
const (
	first = `{"name":"Cicaplast Baume B5","category":"Skincare","foundAt":"boots","offers":[
		{"retailer":"boots","source":"screenshot","pricePence":1100,"checked":"2026-12-01"},
		{"retailer":"shop","source":"fetched","url":"https://shop.test/p/1","pricePence":1200,"checked":"2026-12-01"}]}`
	cheaper = `{"name":"Cicaplast Baume B5","category":"Skincare","foundAt":"boots","offers":[
		{"retailer":"boots","source":"screenshot","pricePence":960,"checked":"2026-12-08"}]}`
	recheck = `{"name":"Cicaplast Baume B5","category":"Skincare","foundAt":"boots","offers":[
		{"retailer":"boots","source":"screenshot","pricePence":1100,"checked":"2026-12-08"}]}`
)

// TestAddNew checks that add saves a new product to its file and suggests
// "data: add".
func TestAddNew(t *testing.T) {
	var stdout, stderr bytes.Buffer

	e := addEnv(t, first, &stdout, &stderr)

	code := run(t.Context(), []string{"add"}, e)
	require.Equal(t, 0, code, stderr.String())

	// The file is named after the product.
	path := filepath.Join(e.products, "cicaplast-baume-b5.json")
	assert.JSONEq(t, `{"file":"`+path+`","commit":"data: add cicaplast-baume-b5"}`, stdout.String())

	// The file holds the product.
	assert.JSONEq(t, first, readProduct(t, path))
}

// TestAddUpdate checks that adding a saved product again replaces only the offers
// given, and suggests the right message.
func TestAddUpdate(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		boots  string
		commit string
	}{
		{
			name:   "price changed",
			input:  cheaper,
			boots:  `{"retailer":"boots","source":"screenshot","pricePence":960,"checked":"2026-12-08"}`,
			commit: `data: update cicaplast-baume-b5\n\nboots 11.00 -> 9.60`,
		},
		{
			name:   "only the date moved",
			input:  recheck,
			boots:  `{"retailer":"boots","source":"screenshot","pricePence":1100,"checked":"2026-12-08"}`,
			commit: "data: recheck cicaplast-baume-b5",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer

			e := addEnv(t, first, &stdout, &stderr)
			require.Equal(t, 0, run(t.Context(), []string{"add"}, e), stderr.String())

			// Add the same product again, into the same folder.
			stdout.Reset()
			e.stdin = strings.NewReader(tt.input)

			code := run(t.Context(), []string{"add"}, e)
			require.Equal(t, 0, code, stderr.String())

			path := filepath.Join(e.products, "cicaplast-baume-b5.json")
			assert.JSONEq(t, `{"file":"`+path+`","commit":"`+tt.commit+`"}`, stdout.String())

			// Boots is replaced and the shop's offer stays.
			want := `{"name":"Cicaplast Baume B5","category":"Skincare","foundAt":"boots","offers":[` + tt.boots + `,
				{"retailer":"shop","source":"fetched","url":"https://shop.test/p/1","pricePence":1200,"checked":"2026-12-01"}]}`
			assert.JSONEq(t, want, readProduct(t, path))
		})
	}
}

// TestAddFails checks that a product add can't read or that fails its checks
// prints the error, exits 1, and writes nothing.
func TestAddFails(t *testing.T) {
	tests := []struct {
		name  string
		want  string
		input string
	}{
		{
			name:  "not JSON",
			want:  "shop-pop: add: read product: invalid character 'c' looking for beginning of value",
			input: `cicaplast`,
		},
		{
			name:  "unknown field",
			want:  `shop-pop: add: read product: json: unknown field "title"`,
			input: `{"title":"Cicaplast"}`,
		},
		{
			name: "shop off the whitelist",
			want: "shop-pop: add: offer 1 (superdrug): retailer is not on the whitelist",
			input: `{"name":"Cicaplast","category":"Skincare","foundAt":"boots","offers":[
				{"retailer":"superdrug","source":"screenshot","checked":"2026-12-08"}]}`,
		},
		{
			name: "category off the list",
			want: `shop-pop: add: category "Lips" is not on the list`,
			input: `{"name":"Cicaplast","category":"Lips","foundAt":"boots","offers":[
				{"retailer":"boots","source":"screenshot","checked":"2026-12-08"}]}`,
		},
		{
			name: "name with no letters",
			want: `shop-pop: add: name "%%%" has no letters or digits for a file name`,
			input: `{"name":"%%%","category":"Skincare","foundAt":"boots","offers":[
				{"retailer":"boots","source":"screenshot","checked":"2026-12-08"}]}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer

			e := addEnv(t, tt.input, &stdout, &stderr)

			code := run(t.Context(), []string{"add"}, e)

			// Exit code 1 means it failed.
			assert.Equal(t, 1, code)

			// Nothing is printed as output.
			assert.Empty(t, stdout.String())

			// The error is printed.
			assert.Equal(t, tt.want+"\n", stderr.String())

			// No products folder was made, so nothing was written.
			assert.NoDirExists(t, e.products)
		})
	}
}

// TestAddFillsDate checks that an offer with no checked date gets today's.
func TestAddFillsDate(t *testing.T) {
	var stdout, stderr bytes.Buffer

	input := `{"name":"Cicaplast","category":"Skincare","foundAt":"boots","offers":[{"retailer":"boots","source":"screenshot"}]}`
	e := addEnv(t, input, &stdout, &stderr)

	code := run(t.Context(), []string{"add"}, e)
	require.Equal(t, 0, code, stderr.String())

	// The offer is saved with the env's date.
	want := `{"name":"Cicaplast","category":"Skincare","foundAt":"boots","offers":[{"retailer":"boots","source":"screenshot","checked":"2026-12-10"}]}`
	assert.JSONEq(t, want, readProduct(t, filepath.Join(e.products, "cicaplast.json")))
}

// TestAddAlternative checks that an offer for a similar product is saved with how
// it differs.
func TestAddAlternative(t *testing.T) {
	var stdout, stderr bytes.Buffer

	input := `{"name":"Kindle 2024","category":"Skincare","foundAt":"boots","offers":[
		{"retailer":"boots","source":"screenshot","pricePence":8499,"checked":"2026-12-10"},
		{"retailer":"shop","source":"fetched","url":"https://shop.test/p/1","pricePence":13499,"differs":"2026 model, Graphite","checked":"2026-12-10"}
	]}`
	e := addEnv(t, input, &stdout, &stderr)

	code := run(t.Context(), []string{"add"}, e)
	require.Equal(t, 0, code, stderr.String())

	// The file holds both offers as given.
	assert.JSONEq(t, input, readProduct(t, filepath.Join(e.products, "kindle-2024.json")))
}

// TestExport checks that export prints the saved products as the site shows them.
func TestExport(t *testing.T) {
	var stdout, stderr bytes.Buffer

	e := addEnv(t, first, &stdout, &stderr)

	// Save a product, then clear what add printed.
	code := run(t.Context(), []string{"add"}, e)
	require.Equal(t, 0, code, stderr.String())
	stdout.Reset()

	code = run(t.Context(), []string{"export"}, e)
	require.Equal(t, 0, code, stderr.String())

	// The shop has its name, and the price is in pounds.
	assert.Contains(t, stdout.String(), `"name": "Cicaplast Baume B5"`)

	// The product's category is printed for the page's tags.
	assert.Contains(t, stdout.String(), `"category": "Skincare"`)
	assert.Contains(t, stdout.String(), `"shop": "Boots"`)
	assert.Contains(t, stdout.String(), `"price": "£11.00"`)
}

// TestExportFails checks that a broken product file fails with its name, and
// prints no output.
func TestExportFails(t *testing.T) {
	tests := []struct {
		name string
		want string
		file string
	}{
		{
			name: "unknown field",
			want: `unknown field "title"`,
			file: `{"title":"Balm"}`,
		},
		{
			name: "shop off the whitelist",
			want: `foundAt "superdrug" is not on the whitelist`,
			file: `{"name":"Balm","category":"Skincare","foundAt":"superdrug","offers":[]}`,
		},
		{
			name: "no category",
			want: "category is empty",
			file: `{"name":"Balm","foundAt":"boots","offers":[
				{"retailer":"boots","source":"screenshot","checked":"2026-12-08"}]}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer

			e := addEnv(t, "", &stdout, &stderr)
			path := filepath.Join(e.products, "balm.json")

			require.NoError(t, os.MkdirAll(e.products, 0o750))
			require.NoError(t, os.WriteFile(path, []byte(tt.file), 0o600))

			code := run(t.Context(), []string{"export"}, e)

			// Exit code 1 means it failed.
			assert.Equal(t, 1, code)

			// Nothing is printed as output.
			assert.Empty(t, stdout.String())

			// The error names the file and the problem.
			assert.Contains(t, stderr.String(), path)
			assert.Contains(t, stderr.String(), tt.want)
		})
	}
}
