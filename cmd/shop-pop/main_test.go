package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// shopServer serves a saved product page, or 403 for any path but /p/1.
func shopServer(t *testing.T) *httptest.Server {
	t.Helper()

	// A real John Lewis product page, saved in task 1.2.
	body, err := os.ReadFile(filepath.Join("..", "..", "internal", "fetch", "testdata", "johnlewis-product.html"))
	require.NoError(t, err)

	// A web server on this machine, so no test touches the internet.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Any other page answers like a shop that blocks us.
		if r.URL.Path != "/p/1" {
			w.WriteHeader(http.StatusForbidden)

			return
		}

		// The product page answers with the saved page.
		_, _ = w.Write(body)
	}))

	// Stop the server when the test ends.
	t.Cleanup(srv.Close)

	return srv
}

// TestFetch checks that fetch prints the page's url and JSON-LD as JSON and
// exits 0.
func TestFetch(t *testing.T) {
	srv := shopServer(t)

	// Catch what the command prints, instead of printing to the terminal.
	var stdout, stderr bytes.Buffer

	// Same as typing: shop-pop fetch <server>/p/1
	code := run(t.Context(), []string{"fetch", srv.URL + "/p/1"}, &stdout, &stderr, srv.Client())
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
	code := run(t.Context(), []string{"fetch", srv.URL + "/blocked"}, &stdout, &stderr, srv.Client())

	// Exit code 1 means it failed.
	assert.Equal(t, 1, code)

	// Nothing is printed as output.
	assert.Empty(t, stdout.String())

	// The error is printed.
	assert.Equal(t, "shop-pop: fetch: get "+srv.URL+"/blocked: status 403\n", stderr.String())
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
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer

			// No shop is called: the arguments are wrong before any fetch.
			code := run(t.Context(), tt.args, &stdout, &stderr, http.DefaultClient)

			// Exit code 1 means it failed.
			assert.Equal(t, 1, code)

			// Nothing is printed as output.
			assert.Empty(t, stdout.String())

			// The usage line is printed.
			assert.Equal(t, usage+"\n", stderr.String())
		})
	}
}
