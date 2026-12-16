package search

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/angelinara/shop-pop/internal/product"
)

func readPage(t *testing.T, name string) []byte {
	t.Helper()

	path := filepath.Join("testdata", name)
	file := filepath.Clean(path)
	body, err := os.ReadFile(file)
	require.NoError(t, err)

	return body
}

// resultURLs returns each result's URL, in the same order. For example,
// [{Name: "Cicaplast Balm", URL: "https://shop/p/1"}] gives ["https://shop/p/1"].
func resultURLs(results []Result) []string {
	all := make([]string, 0, len(results))
	for _, r := range results {
		all = append(all, r.URL)
	}

	return all
}

// TestLinksSavedPages checks that each saved search page, with the query it was
// saved for, gives the known product link among the results.
func TestLinksSavedPages(t *testing.T) {
	tests := []struct {
		page   string
		search string
		domain string
		query  string
		want   string
	}{
		{
			page:   "lookfantastic-search.html",
			search: "https://www.lookfantastic.com/search?q=cicaplast+baume+b5",
			domain: "www.lookfantastic.com",
			query:  "cicaplast baume b5",
			want:   "https://www.lookfantastic.com/p/la-roche-posay-cicaplast-balm-b5-multi-purpose-repairing-balm-40ml/13938507/",
		},
		{
			page:   "cultbeauty-search.html",
			search: "https://www.cultbeauty.co.uk/search?q=cicaplast+baume+b5",
			domain: "www.cultbeauty.co.uk",
			query:  "cicaplast baume b5",
			want:   "https://www.cultbeauty.co.uk/p/la-roche-posay-cicaplast-balm-b5-multi-purpose-repairing-balm-40ml/13938507/",
		},
		{
			page:   "spacenk-search.html",
			search: "https://www.spacenk.com/uk/search?q=laneige+lip+sleeping+mask",
			domain: "www.spacenk.com",
			query:  "laneige lip sleeping mask",
			want:   "https://www.spacenk.com/uk/skincare/lipcare/lip-balm/lip-sleeping-mask-MUK200038638.html",
		},
		{
			page:   "selfridges-search.html",
			search: "https://www.selfridges.com/GB/en/cat/?freeText=the+ordinary+hyaluronic+acid+2%25+b5",
			domain: "www.selfridges.com",
			query:  "the ordinary hyaluronic acid 2% b5",
			want:   "https://www.selfridges.com/GB/en/product/the-ordinary-hyaluronic-acid-2-b5_R04282312/",
		},
	}

	for _, tt := range tests {
		t.Run(tt.page, func(t *testing.T) {
			body := readPage(t, tt.page)
			got := Links(tt.search, tt.domain, tt.query, body)

			urls := resultURLs(got)
			assert.Contains(t, urls, tt.want)
		})
	}
}

// TestLinksSavedPagesStayOnShop checks that the saved ASOS and John Lewis pages,
// which don't sell the product searched for, still only give links on the shop.
func TestLinksSavedPagesStayOnShop(t *testing.T) {
	tests := []struct {
		page   string
		search string
		domain string
	}{
		{
			page:   "asos-search.html",
			search: "https://www.asos.com/search/?q=cicaplast+baume+b5",
			domain: "www.asos.com",
		},
		{
			page:   "johnlewis-search.html",
			search: "https://www.johnlewis.com/search?search-term=cicaplast+baume+b5",
			domain: "www.johnlewis.com",
		},
	}

	for _, tt := range tests {
		t.Run(tt.page, func(t *testing.T) {
			got := Links(tt.search, tt.domain, "cicaplast baume b5", readPage(t, tt.page))
			require.NotEmpty(t, got)

			for _, link := range resultURLs(got) {
				assert.True(t, strings.HasPrefix(link, "https://"+tt.domain+"/"), link)
			}
		})
	}
}

// TestLinks checks that only links on the shop whose text has a query word are
// kept, in page order, with relative links made full.
func TestLinks(t *testing.T) {
	page := []byte(`<html><body>
		<a href="/p/cleanser">Cicaplast Cleanser</a>
		<a href="https://other.test/p/balm">Cicaplast Baume B5</a>
		<a href="/offers">Offers</a>
		<a href="/p/balm">Cicaplast <b>Baume</b> B5 40ml</a>
	</body></html>`)

	got := Links("https://shop.test/search?q=x", "shop.test", "Cicaplast Baume B5", page)

	// The other site's link and "Offers" are dropped.
	want := []Result{
		{Name: "Cicaplast Cleanser", URL: "https://shop.test/p/cleanser"},
		{Name: "Cicaplast Baume B5 40ml", URL: "https://shop.test/p/balm"},
	}
	assert.Equal(t, want, got)
}

// TestFind checks that Find puts the query into the shop's search URL and returns
// the links on the page it gets back.
func TestFind(t *testing.T) {
	page := &searchPage{}

	srv := httptest.NewServer(page)
	defer srv.Close()

	host, err := url.Parse(srv.URL)
	require.NoError(t, err)

	shop := product.Retailer{ID: "shop", Domain: host.Host, Search: srv.URL + "/search?q={query}"}

	got, err := Find(t.Context(), srv.Client(), shop, "cicaplast baume b5")
	require.NoError(t, err)

	assert.Equal(t, "cicaplast baume b5", page.query)
	assert.Equal(t, []Result{{Name: "Cicaplast Baume B5", URL: srv.URL + "/p/balm"}}, got)
}

// TestFindNotSearchable checks that a screenshot-only shop, with no search URL,
// fails without any request.
func TestFindNotSearchable(t *testing.T) {
	boots := product.Retailer{ID: "boots", Name: "Boots", Domain: "www.boots.com"}

	_, err := Find(t.Context(), http.DefaultClient, boots, "balm")
	require.ErrorIs(t, err, ErrNotSearchable)
	require.EqualError(t, err, "boots: retailer is not searchable")
}

// TestFindBadStatus checks that a blocked search page fails with its status code.
func TestFindBadStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(forbidden))
	defer srv.Close()

	shop := product.Retailer{ID: "shop", Search: srv.URL + "/search?q={query}"}

	_, err := Find(t.Context(), srv.Client(), shop, "balm")
	require.EqualError(t, err, "search shop: get "+srv.URL+"/search?q=balm: status 403")
}

// searchPage answers with one product link and remembers the query it was sent.
type searchPage struct {
	query string
}

func (p *searchPage) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p.query = r.URL.Query().Get("q")
	_, _ = w.Write([]byte(`<a href="/p/balm">Cicaplast Baume B5</a>`))
}

// forbidden answers every request like a shop that blocks us.
func forbidden(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusForbidden)
}

// TestAll checks that All searches each searchable shop except the one skipped,
// and gives a blocked shop its error instead of links.
func TestAll(t *testing.T) {
	open := httptest.NewServer(&searchPage{})
	defer open.Close()

	blocked := httptest.NewServer(http.HandlerFunc(forbidden))
	defer blocked.Close()

	openHost, err := url.Parse(open.URL)
	require.NoError(t, err)

	retailers := []product.Retailer{
		{ID: "open", Domain: openHost.Host, Search: open.URL + "/search?q={query}"},
		{ID: "blocked", Search: blocked.URL + "/search?q={query}"},
		{ID: "skipped", Search: open.URL + "/search?q={query}"},
		{ID: "boots"},
	}

	got := All(t.Context(), http.DefaultClient, retailers, "skipped", "cicaplast")

	// Boots has no search URL, and "skipped" is the shop to skip.
	want := []Shop{
		{Retailer: "open", Results: []Result{{Name: "Cicaplast Baume B5", URL: open.URL + "/p/balm"}}},
		{Retailer: "blocked", Error: "search blocked: get " + blocked.URL + "/search?q=cicaplast: status 403"},
	}
	assert.Equal(t, want, got)
}
