package site

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/angelinara/shop-pop/internal/product"
)

// fetched returns an offer from shop. pence is 0 for no price.
func fetched(shop string, pence int) product.Offer {
	o := product.Offer{
		Retailer: shop,
		Source:   product.Fetched,
		URL:      "https://" + shop + ".test",
		Checked:  "2026-12-14",
	}
	if pence > 0 {
		o.PricePence = &pence
	}

	return o
}

// alternative returns an offer from shop for a similar product.
func alternative(shop string, pence int) product.Offer {
	o := fetched(shop, pence)
	o.Differs = "2026 model"

	return o
}

// screenshot returns an offer from shop read from a screenshot, with no link.
func screenshot(shop string, pence int) product.Offer {
	o := fetched(shop, pence)
	o.Source = product.Screenshot
	o.URL = ""

	return o
}

// TestBuild checks everything the page gets for a product.
func TestBuild(t *testing.T) {
	retailers := []product.Retailer{
		{ID: "boots", Name: "Boots"},
		{ID: "asos", Name: "ASOS"},
		{ID: "cultbeauty", Name: "Cult Beauty"},
		{ID: "johnlewis", Name: "John Lewis"},
	}
	balm := product.Product{Name: "Lip Balm", Category: "Skincare", Image: "https://img.test/balm.jpg", Offers: []product.Offer{
		screenshot("boots", 1100),
		fetched("asos", 0),
		fetched("cultbeauty", 960),
		alternative("johnlewis", 500),
	}}

	got := Build([]product.Product{balm}, retailers)

	// Cult Beauty is the lowest, because John Lewis sells a different product.
	// Each group runs cheapest first, with no price last.
	want := []Product{{Name: "Lip Balm", Slug: "lip-balm", Start: "Lip Balm", Category: "Skincare", Image: "https://img.test/balm.jpg", Price: "£9.60",
		Offers: []Offer{
			{Shop: "Cult Beauty", Price: "£9.60", Lowest: true, URL: "https://cultbeauty.test", Checked: "14-12-2026"},
			{Shop: "Boots", Price: "£11.00", Note: "From your screenshot", Checked: "14-12-2026"},
			{Shop: "ASOS", Price: "Price not listed", URL: "https://asos.test", Checked: "14-12-2026"},
		},
		Alternatives: []Offer{
			{Shop: "John Lewis", Price: "£5.00", Note: "2026 model", URL: "https://johnlewis.test", Checked: "14-12-2026"},
		},
	}}
	assert.Equal(t, want, got)
}

// TestAlternativesNeverLowest checks that an alternative is never marked lowest,
// even when it's cheaper.
func TestAlternativesNeverLowest(t *testing.T) {
	balm := product.Product{Name: "Balm", Offers: []product.Offer{fetched("a", 960), alternative("b", 500)}}

	page := Build([]product.Product{balm}, nil)

	assert.True(t, page[0].Offers[0].Lowest)
	assert.False(t, page[0].Alternatives[0].Lowest)
}

// TestNoAlternatives checks that a product with no alternatives gets an empty
// list, which is [] in JSON and not null.
func TestNoAlternatives(t *testing.T) {
	balm := product.Product{Name: "Balm", Offers: []product.Offer{fetched("a", 960)}}

	page := Build([]product.Product{balm}, nil)

	assert.Equal(t, []Offer{}, page[0].Alternatives)
}

// TestBuildNoImage checks that a product with no photo gets an empty image.
func TestBuildNoImage(t *testing.T) {
	balm := product.Product{Name: "Balm", Category: "Skincare", Offers: []product.Offer{fetched("asos", 960)}}

	got := Build([]product.Product{balm}, nil)

	assert.Empty(t, got[0].Image)
}

// TestUKDate checks that a saved date is written as the UK writes it, and that one
// it can't read stays as it is.
func TestUKDate(t *testing.T) {
	assert.Equal(t, "01-12-2026", ukDate("2026-12-01"))
	assert.Equal(t, "16-12-2026", ukDate("2026-12-16"))
	assert.Equal(t, "soon", ukDate("soon"))
}

// TestSplitName checks the name's parts around its highlight.
func TestSplitName(t *testing.T) {
	tests := []struct {
		name, highlight              string
		wantStart, wantBold, wantEnd string
	}{
		{"Vanish Concealer 5 Sepia", "Concealer", "Vanish ", "Concealer", " 5 Sepia"},
		{"Daily Diary", "Daily Diary", "", "Daily Diary", ""},
		{"Balm", "", "Balm", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start, bold, end := splitName(tt.name, tt.highlight)

			assert.Equal(t, []string{tt.wantStart, tt.wantBold, tt.wantEnd}, []string{start, bold, end})
		})
	}
}

// TestLowest checks the price a product is summed up with.
func TestLowest(t *testing.T) {
	tests := []struct {
		name   string
		offers []product.Offer
		price  string
	}{
		{"one price", []product.Offer{fetched("asos", 960)}, "£9.60"},
		{"two prices", []product.Offer{fetched("asos", 1100), fetched("boots", 960)}, "£9.60"},
		{"tie", []product.Offer{fetched("asos", 960), fetched("boots", 960)}, "£9.60"},
		{"cheaper alternative", []product.Offer{fetched("asos", 960), alternative("boots", 500)}, "£9.60"},
		{"no prices", []product.Offer{fetched("asos", 0)}, "Price not listed"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			balm := product.Product{Name: "Balm", Offers: tt.offers}
			products := []product.Product{balm}
			page := Build(products, nil)

			// An alternative is never the lowest.
			assert.Equal(t, tt.price, page[0].Price)
		})
	}
}

// TestBuildNoProducts checks that an empty collection gives an empty list, which
// is [] in JSON and not null.
func TestBuildNoProducts(t *testing.T) {
	got := Build(nil, nil)

	assert.Equal(t, []Product{}, got)
}

// TestLowestOffers checks which offers are marked with the card's price: every
// one priced at the lowest, even when it's the only price.
func TestLowestOffers(t *testing.T) {
	tests := []struct {
		name   string
		offers []product.Offer
		lowest []bool // whether each offer, cheapest first, is marked lowest
	}{
		{"one offer", []product.Offer{fetched("a", 960)}, []bool{true}},
		{"second is cheaper", []product.Offer{fetched("a", 1100), fetched("b", 960)}, []bool{true, false}},
		{"tie below a higher price", []product.Offer{fetched("a", 1100), fetched("b", 960), fetched("c", 960)}, []bool{true, true, false}},
		{"one price", []product.Offer{fetched("a", 0), fetched("b", 960)}, []bool{true, false}},
		{"no prices", []product.Offer{fetched("a", 0), fetched("b", 0)}, []bool{false, false}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			balm := product.Product{Name: "Balm", Offers: tt.offers}
			page := Build([]product.Product{balm}, nil)

			lowest := make([]bool, 0, len(page[0].Offers))
			for _, o := range page[0].Offers {
				lowest = append(lowest, o.Lowest)
			}

			assert.Equal(t, tt.lowest, lowest)
		})
	}
}

// TestOrder checks that offers run cheapest first, those with no price last, and
// that a tie keeps the saved order.
func TestOrder(t *testing.T) {
	balm := product.Product{Name: "Balm", Offers: []product.Offer{
		fetched("a", 0),
		fetched("b", 1100),
		fetched("c", 960),
		fetched("d", 960),
	}}

	page := Build([]product.Product{balm}, nil)

	shops := make([]string, 0, len(page[0].Offers))
	for _, o := range page[0].Offers {
		shops = append(shops, o.Shop+o.Price)
	}

	// Build gets no retailers here, so each shop's name is empty.
	assert.Equal(t, []string{"£9.60", "£9.60", "£11.00", "Price not listed"}, shops)
}
