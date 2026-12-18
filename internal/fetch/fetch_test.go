package fetch

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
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

// offer returns a fetched offer from shop at link. pence is 0 for no price.
func offer(shop, link string, pence int) product.Offer {
	o := product.Offer{Retailer: shop, Source: product.Fetched, URL: link}
	if pence > 0 {
		o.PricePence = &pence
	}

	return o
}

// TestExtractSavedPages checks what is read from each saved shop page.
func TestExtractSavedPages(t *testing.T) {
	const (
		asos       = "https://www.asos.com/drjart/dr-jart-cicapair-gentle-foam-cleanser-150ml/prd/208601718"
		johnLewis  = "https://www.johnlewis.com/medik8-hydr8-b5-intense-hyaluronic-acid-with-nmf-replenish-boost-serum-30ml/p109272661"
		look       = "https://www.lookfantastic.com/p/la-roche-posay-cicaplast-balm-b5-multi-purpose-repairing-balm-40ml/13938507/"
		cult       = "https://www.cultbeauty.co.uk/p/la-roche-posay-cicaplast-balm-b5-multi-purpose-repairing-balm-40ml/13938507/"
		spaceNK    = "https://www.spacenk.com/uk/skincare/lipcare/lip-balm/lip-sleeping-mask-UK200051055.html"
		selfridges = "https://www.selfridges.com/GB/en/product/the-ordinary-hyaluronic-acid-2-b5_R04282312/"
		balm       = "La Roche-Posay Cicaplast Balm B5 Multi-Purpose Repairing Balm 40ml"

		thg        = "https://main.thgimages.com/?url=https://static.thcdn.com/productimg/original/"
		thgSize    = ".jpg&format=webp&width=1500&height=1500&fit=cover"
		asosPhoto  = "https://images.asos-media.com/products/dr-jart-cicapair-gentle-foam-cleanser-150ml/208601718-1-nocolour"
		jlPhoto    = "https://media.johnlewiscontent.com/i/JohnLewis/109272591"
		spaceNKPic = "https://www.spacenk.com/on/demandware.static/-/Sites-spacenkmastercatalog/default/dwad12aec0/products/LANEIGE/UK200051055_LANEIGE.jpg"
		look40     = thg + "13938507-1255335527984675" + thgSize
		look100    = thg + "13938508-3695335528324410" + thgSize
		cult40     = thg + "13938507-1305227180783374" + thgSize
		cult100    = thg + "13938508-1485227181179494" + thgSize
		selfPhoto  = "https://images.selfridges.com/is/image/selfridges/R04282312_M"
	)

	tests := []struct {
		name string
		shop string
		page string
		url  string
		want []Listing
	}{
		{
			name: "asos has no price",
			shop: "asos",
			page: "asos-product.html",
			url:  asos,
			want: []Listing{
				{Name: "Dr. Jart+ Cicapair Gentle Foam Cleanser 150ml", Image: asosPhoto, Offer: offer("asos", asos, 0)},
			},
		},
		{
			name: "john lewis has the barcode in its offer",
			shop: "johnlewis",
			page: "johnlewis-product.html",
			url:  johnLewis,
			want: []Listing{
				{
					Name:  "Medik8 Hydr8 B5 Intense Hyaluronic Acid with NMF Replenish & Boost Serum, 30ml",
					EAN:   "818625023836",
					Image: jlPhoto,
					Offer: offer("johnlewis", johnLewis, 6000),
				},
			},
		},
		{
			name: "space nk url names the shade",
			shop: "spacenk",
			page: "spacenk-product.html",
			url:  spaceNK,
			want: []Listing{
				{Name: "LANEIGE Lip Sleeping Mask Watermelon", EAN: "8809803532549", Image: spaceNKPic, Offer: offer("spacenk", spaceNK, 1050)},
			},
		},
		{
			name: "lookfantastic url names the size",
			shop: "lookfantastic",
			page: "lookfantastic-product.html",
			url:  look + "?variation=13938507",
			want: []Listing{
				{Name: balm, Image: look40, Offer: offer("lookfantastic", look+"?variation=13938507", 1100)},
			},
		},
		{
			name: "lookfantastic url without the size",
			shop: "lookfantastic",
			page: "lookfantastic-product.html",
			url:  look,
			want: []Listing{
				{Name: balm, Image: look100, Offer: offer("lookfantastic", look+"?variation=13938508", 1639)},
				{Name: balm, Image: look40, Offer: offer("lookfantastic", look+"?variation=13938507", 1100)},
			},
		},
		{
			name: "cult beauty url without the size",
			shop: "cultbeauty",
			page: "cultbeauty-product.html",
			url:  cult,
			want: []Listing{
				{Name: balm, Image: cult100, Offer: offer("cultbeauty", cult+"?variation=13938508", 1990)},
				{Name: balm, Image: cult40, Offer: offer("cultbeauty", cult+"?variation=13938507", 1100)},
			},
		},
		{
			name: "selfridges sizes have no url",
			shop: "selfridges",
			page: "selfridges-product.html",
			url:  selfridges,
			want: []Listing{
				{Name: "Hyaluronic Acid 2% + B5 - 30ml", Image: selfPhoto, Offer: offer("selfridges", selfridges, 880)},
				{Name: "Hyaluronic Acid 2% + B5 - 60ml", Image: selfPhoto, Offer: offer("selfridges", selfridges, 880)},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := readPage(t, tt.page)

			got, err := Extract(tt.shop, tt.url, body)
			require.NoError(t, err)

			// Every field is as the page has it.
			assert.Equal(t, tt.want, got)
		})
	}
}

// TestExtractFindsProduct checks the standard ways a product can appear, and that
// anything that isn't one is skipped.
func TestExtractFindsProduct(t *testing.T) {
	tests := []struct {
		name string
		page string
	}{
		{
			name: "inside @graph",
			page: `<script type="application/ld+json">{"@graph":[{"@type":"WebPage"},{"@type":"Product","name":"Balm"}]}</script>`,
		},
		{
			name: "in a top-level list",
			page: `<script type="application/ld+json">[{"@type":"WebPage"},{"@type":"ProductGroup","name":"Balm"}]</script>`,
		},
		{
			name: "@type is a list",
			page: `<script type="application/ld+json">{"@type":["Thing","Product"],"name":"Balm"}</script>`,
		},
		{
			name: "type in capitals with spaces",
			page: `<SCRIPT TYPE=" Application/LD+JSON ">{"@type":"Product","name":"Balm"}</SCRIPT>`,
		},
		{
			name: "size without a name",
			page: `<script type="application/ld+json">{"@type":"ProductGroup","name":"Balm","hasVariant":{"@type":"Product"}}</script>`,
		},
		{
			name: "size that isn't an object",
			page: `<script type="application/ld+json">{"@type":"Product","name":"Balm","hasVariant":["40ml"]}</script>`,
		},
		{
			name: "after invalid json",
			page: `<script type="application/ld+json">{not json</script>
			<script type="application/ld+json">{"@type":"Product","name":"Balm"}</script>`,
		},
		{
			name: "next to a plain script",
			page: `<script>{"@type":"Product","name":"Other"}</script>
			<script type="application/ld+json">{"@type":"Product","name":"Balm"}</script>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Extract("shop", "https://shop.test/p/1", []byte(tt.page))
			require.NoError(t, err)

			// Only the balm is found, with the page's link.
			want := []Listing{{Name: "Balm", Offer: offer("shop", "https://shop.test/p/1", 0)}}
			assert.Equal(t, want, got)
		})
	}
}

// TestExtractPrice checks which offers give a price, and that it's in pence.
func TestExtractPrice(t *testing.T) {
	tests := []struct {
		name   string
		offers string
		want   int // 0 for no price
	}{
		{"text", `{"price":"16.39","priceCurrency":"GBP"}`, 1639},
		{"number", `{"price":19.9,"priceCurrency":"GBP"}`, 1990},
		{"list of one", `[{"price":11,"priceCurrency":"GBP"}]`, 1100},
		{"list of several", `[{"price":11,"priceCurrency":"GBP"},{"price":16,"priceCurrency":"GBP"}]`, 0},
		{"euros", `{"price":"16.39","priceCurrency":"EUR"}`, 0},
		{"no currency", `{"price":"16.39"}`, 0},
		{"not a number", `{"price":"from 16","priceCurrency":"GBP"}`, 0},
		{"zero", `{"price":0,"priceCurrency":"GBP"}`, 0},
		{"not an object", `"16.39"`, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			page := `<script type="application/ld+json">{"@type":"Product","name":"Balm","offers":` + tt.offers + `}</script>`

			got, err := Extract("shop", "https://shop.test/p/1", []byte(page))
			require.NoError(t, err)

			// The offer is kept either way.
			want := []Listing{{Name: "Balm", Offer: offer("shop", "https://shop.test/p/1", tt.want)}}
			assert.Equal(t, want, got)
		})
	}
}

// TestExtractPhoto checks the ways a product's photo can be written, and that the
// first is taken.
func TestExtractPhoto(t *testing.T) {
	tests := []struct {
		name  string
		image string // the image field, or "" for none
		want  string
	}{
		{"address", `,"image":"https://img.test/a.jpg"`, "https://img.test/a.jpg"},
		{"list", `,"image":["https://img.test/a.jpg","https://img.test/b.jpg"]`, "https://img.test/a.jpg"},
		{"image object", `,"image":{"@type":"ImageObject","url":"https://img.test/a.jpg"}`, "https://img.test/a.jpg"},
		{"content url", `,"image":{"@type":"ImageObject","contentUrl":"https://img.test/a.jpg"}`, "https://img.test/a.jpg"},
		{"empty list", `,"image":[]`, ""},
		{"not text", `,"image":7`, ""},
		{"none", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			page := `<script type="application/ld+json">{"@type":"Product","name":"Balm"` + tt.image + `}</script>`

			got, err := Extract("shop", "https://shop.test/p/1", []byte(page))
			require.NoError(t, err)

			want := []Listing{{Name: "Balm", Image: tt.want, Offer: offer("shop", "https://shop.test/p/1", 0)}}
			assert.Equal(t, want, got)
		})
	}
}

// TestExtractSizePhoto checks that a size keeps its own photo, and that a size
// with none gets its product's.
func TestExtractSizePhoto(t *testing.T) {
	page := `<script type="application/ld+json">{
		"@type": "ProductGroup", "name": "Balm", "image": "https://img.test/group.jpg",
		"hasVariant": [
			{"@type": "Product", "name": "Balm 40ml", "image": "https://img.test/40.jpg"},
			{"@type": "Product", "name": "Balm 100ml"}
		]
	}</script>`

	got, err := Extract("shop", "https://shop.test/p/1", []byte(page))
	require.NoError(t, err)

	link := "https://shop.test/p/1"
	want := []Listing{
		{Name: "Balm 40ml", Image: "https://img.test/40.jpg", Offer: offer("shop", link, 0)},
		{Name: "Balm 100ml", Image: "https://img.test/group.jpg", Offer: offer("shop", link, 0)},
	}
	assert.Equal(t, want, got)
}

// TestExtractNoProduct checks that pages without a JSON-LD product, such as
// Boots' bot wall, fail with ErrNoProduct.
func TestExtractNoProduct(t *testing.T) {
	tests := []struct {
		name string
		page []byte
	}{
		{
			name: "boots bot wall",
			page: readPage(t, "boots-blocked.html"),
		},
		{
			name: "no json-ld",
			page: []byte("<html><body>Balm £11</body></html>"),
		},
		{
			name: "json-ld without a product",
			page: []byte(`<script type="application/ld+json">{"@type":"BreadcrumbList"}</script>`),
		},
		{
			name: "product only in a plain script",
			page: []byte(`<script>{"@type":"Product"}</script>`),
		},
		{
			name: "@type list without a product",
			page: []byte(`<script type="application/ld+json">{"@type":["Thing","WebPage"]}</script>`),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Extract("shop", "https://shop.test/p/1", tt.page)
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

	got, err := Get(t.Context(), srv.Client(), product.Retailer{ID: "johnlewis"}, srv.URL+"/p109272661")
	require.NoError(t, err)

	// The page has one product.
	assert.Len(t, got, 1)

	// The shop was sent a browser's User-Agent.
	assert.Equal(t, userAgent, page.agent)
}

// TestGetBadStatus checks that a non-200 response fails with its status code.
func TestGetBadStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(forbidden))
	defer srv.Close()

	_, err := Get(t.Context(), srv.Client(), product.Retailer{ID: "shop"}, srv.URL)
	require.EqualError(t, err, "get "+srv.URL+": status 403")
}

// TestGetRedirect checks that a redirect is followed only to one of the shop's
// domains.
func TestGetRedirect(t *testing.T) {
	body := readPage(t, "johnlewis-product.html")

	other := httptest.NewServer(&recorder{body: body})
	defer other.Close()

	srv := httptest.NewServer(http.RedirectHandler(other.URL+"/p109272661", http.StatusMovedPermanently))
	defer srv.Close()

	srvURL, err := url.Parse(srv.URL)
	require.NoError(t, err)

	otherURL, err := url.Parse(other.URL)
	require.NoError(t, err)

	tests := []struct {
		name    string
		shop    product.Retailer
		wantErr string
	}{
		{
			name:    "another shop's site fails",
			shop:    product.Retailer{ID: "johnlewis", Domain: srvURL.Host},
			wantErr: "get " + srv.URL + ": redirected to " + otherURL.Host + ", which isn't johnlewis",
		},
		{
			name: "the shop's other domain is read",
			shop: product.Retailer{ID: "johnlewis", Domain: srvURL.Host, OtherDomains: []string{otherURL.Host}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Get(t.Context(), http.DefaultClient, tt.shop, srv.URL)
			if tt.wantErr != "" {
				require.EqualError(t, err, tt.wantErr)

				return
			}

			require.NoError(t, err)
			assert.Len(t, got, 1)
		})
	}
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
