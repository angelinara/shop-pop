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
	balm := product.Product{Name: "Balm", Category: "Skincare", Image: "https://img.test/balm.jpg", Offers: []product.Offer{
		screenshot("boots", 1100),
		fetched("asos", 0),
		fetched("cultbeauty", 960),
		alternative("johnlewis", 500),
	}}

	got := Build([]product.Product{balm}, retailers)

	// Cult Beauty is the cheapest, because John Lewis sells a different product.
	want := []Product{{Name: "Balm", Start: "Balm", Category: "Skincare", Image: "https://img.test/balm.jpg", Price: "£9.60", Offers: []Offer{
		{Shop: "Boots", Price: "£11.00", Note: "From your screenshot", Checked: "14-12-2026"},
		{Shop: "ASOS", Price: "Price not listed", URL: "https://asos.test", Checked: "14-12-2026"},
		{Shop: "Cult Beauty", Price: "£9.60", Lowest: true, Cheapest: true, URL: "https://cultbeauty.test", Checked: "14-12-2026"},
		{Shop: "John Lewis", Price: "£5.00", Note: "Alternative: 2026 model", URL: "https://johnlewis.test", Checked: "14-12-2026"},
	}}}
	assert.Equal(t, want, got)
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

// TestCheapest checks which offers have the lowest price, which are marked
// cheapest because another price is higher, and that a product with fewer than
// two prices to compare points out its alternatives, if it has any.
func TestCheapest(t *testing.T) {
	const alternatives = "Alternative products"

	tests := []struct {
		name     string
		offers   []product.Offer
		lowest   []bool // whether each offer has the lowest price
		cheapest []bool // whether each offer is marked cheapest
		note     string
	}{
		{
			name:     "second is cheaper",
			offers:   []product.Offer{fetched("a", 1100), fetched("b", 960)},
			lowest:   []bool{false, true},
			cheapest: []bool{false, true},
		},
		{
			name:     "tie below a higher price",
			offers:   []product.Offer{fetched("a", 960), fetched("b", 960), fetched("c", 1100)},
			lowest:   []bool{true, true, false},
			cheapest: []bool{true, true, false},
		},
		{
			name:     "all the same",
			offers:   []product.Offer{fetched("a", 960), fetched("b", 960)},
			lowest:   []bool{true, true},
			cheapest: []bool{false, false},
		},
		{
			name:     "same with a pricier alternative",
			offers:   []product.Offer{fetched("a", 960), fetched("b", 960), alternative("c", 1100)},
			lowest:   []bool{true, true, false},
			cheapest: []bool{false, false, false},
		},
		{
			name:     "one offer",
			offers:   []product.Offer{fetched("a", 960)},
			lowest:   []bool{false},
			cheapest: []bool{false},
		},
		{
			name:     "one price",
			offers:   []product.Offer{fetched("a", 960), fetched("b", 0)},
			lowest:   []bool{false, false},
			cheapest: []bool{false, false},
		},
		{
			name:     "one price and an alternative",
			offers:   []product.Offer{fetched("a", 960), alternative("b", 500)},
			lowest:   []bool{false, false},
			cheapest: []bool{false, false},
			note:     alternatives,
		},
		{
			name:     "no prices",
			offers:   []product.Offer{fetched("a", 0), fetched("b", 0)},
			lowest:   []bool{false, false},
			cheapest: []bool{false, false},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			balm := product.Product{Name: "Balm", Offers: tt.offers}
			products := []product.Product{balm}
			page := Build(products, nil)

			lowest := []bool{}
			cheapest := []bool{}

			for _, o := range page[0].Offers {
				lowest = append(lowest, o.Lowest)
				cheapest = append(cheapest, o.Cheapest)
			}

			// Only offers with their own price can have the lowest.
			assert.Equal(t, tt.lowest, lowest)

			// Cheapest needs another price that's higher.
			assert.Equal(t, tt.cheapest, cheapest)

			// The note points out alternatives when there's nothing to compare.
			assert.Equal(t, tt.note, page[0].Note)
		})
	}
}
