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

	body, err := os.ReadFile(filepath.Clean(filepath.Join("testdata", name)))
	require.NoError(t, err)

	return body
}

// urls returns the URL of each result.
func urls(results []Result) []string {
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
			got := Links(tt.search, tt.domain, tt.query, readPage(t, tt.page))

			assert.Contains(t, urls(got), tt.want)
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
		{"asos-search.html", "https://www.asos.com/search/?q=cicaplast+baume+b5", "www.asos.com"},
		{"johnlewis-search.html", "https://www.johnlewis.com/search?search-term=cicaplast+baume+b5", "www.johnlewis.com"},
	}

	for _, tt := range tests {
		t.Run(tt.page, func(t *testing.T) {
			got := Links(tt.search, tt.domain, "cicaplast baume b5", readPage(t, tt.page))
			require.NotEmpty(t, got)

			for _, u := range urls(got) {
				assert.True(t, strings.HasPrefix(u, "https://"+tt.domain+"/"), u)
			}
		})
	}
}

// TestLinks checks the rules on a small page: other sites and links with no
// query words are skipped, relative links are made full, and the best match
// comes first.
func TestLinks(t *testing.T) {
	page := []byte(`<html><body>
		<a href="/p/cleanser">Cicaplast Cleanser</a>
		<a href="https://other.test/p/balm">Cicaplast Baume B5</a>
		<a href="/offers">Offers</a>
		<a href="/p/balm#reviews">Cicaplast <b>Baume</b> B5 40ml</a>
	</body></html>`)

	got := Links("https://shop.test/search?q=x", "shop.test", "Cicaplast Baume B5", page)

	want := []Result{
		{Name: "Cicaplast Baume B5 40ml", URL: "https://shop.test/p/balm"},
		{Name: "Cicaplast Cleanser", URL: "https://shop.test/p/cleanser"},
	}
	assert.Equal(t, want, got)
}

// TestLinksSameProductOnce checks that a product linked several times, by its
// image and its name, comes back once, with its best-matching text.
func TestLinksSameProductOnce(t *testing.T) {
	page := []byte(`<a href="/p/balm"><img alt="Balm"></a>
		<a href="/p/balm">Cicaplast Baume B5</a>
		<a href="/p/balm">Buy</a>`)

	got := Links("https://shop.test/search", "shop.test", "cicaplast baume b5", page)

	assert.Equal(t, []Result{{Name: "Cicaplast Baume B5", URL: "https://shop.test/p/balm"}}, got)
}

// TestLinksUsesImageAndLabel checks that a link with no words of its own is named
// from its image alt text, title or aria-label.
func TestLinksUsesImageAndLabel(t *testing.T) {
	page := []byte(`<a href="/p/1"><img alt="Cicaplast Baume"></a>
		<a href="/p/2" title="Cicaplast Gel"></a>
		<a href="/p/3" aria-label="Cicaplast Spray"></a>`)

	got := Links("https://shop.test/search", "shop.test", "cicaplast", page)

	want := []Result{
		{Name: "Cicaplast Baume", URL: "https://shop.test/p/1"},
		{Name: "Cicaplast Gel", URL: "https://shop.test/p/2"},
		{Name: "Cicaplast Spray", URL: "https://shop.test/p/3"},
	}
	assert.Equal(t, want, got)
}

// TestLinksAtMostTen checks that no more than ten links come back.
func TestLinksAtMostTen(t *testing.T) {
	var page strings.Builder
	for i := range 15 {
		page.WriteString(`<a href="/p/` + string(rune('a'+i)) + `">Balm</a>`)
	}

	got := Links("https://shop.test/search", "shop.test", "balm", []byte(page.String()))

	assert.Len(t, got, 10)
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
