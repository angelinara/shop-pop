// Package site turns the saved products into what the site shows, so the page
// itself only lays it out.
package site

import (
	"cmp"
	"slices"
	"strings"
	"time"

	"github.com/angelinara/shop-pop/internal/product"
)

// Product is one product on the page.
type Product struct {
	Name     string `json:"name"`
	Slug     string `json:"slug"`  // its place in the page's address, after the #
	Start    string `json:"start"` // the name up to its highlight, or the whole name
	Bold     string `json:"bold"`  // the highlight, shown in bold, or ""
	End      string `json:"end"`   // the name after its highlight
	Category string `json:"category"`
	Image    string `json:"image"` // https address of its photo, or ""
	Price    string `json:"price"` // its lowest price, like "£9.60"
	// Offers are the shops selling the product itself, cheapest first.
	Offers []Offer `json:"offers"`
	// Alternatives are the shops selling something similar, cheapest first.
	Alternatives []Offer `json:"alternatives"`
}

// Offer is one shop's listing on the page.
type Offer struct {
	Shop    string `json:"shop"`
	Price   string `json:"price"`   // like "£9.60"
	Lowest  bool   `json:"lowest"`  // its price is the lowest, the one the card shows
	Note    string `json:"note"`    // "" if there's nothing to say
	URL     string `json:"url"`     // "" if there's no link
	Checked string `json:"checked"` // UK style, like "16-12-2026"
}

// Build returns the page's products, in the order given. Each must have passed
// product.Check with the same retailers.
func Build(products []product.Product, retailers []product.Retailer) []Product {
	names := make(map[string]string, len(retailers))
	for _, r := range retailers {
		names[r.ID] = r.Name
	}

	page := make([]Product, 0, len(products))

	for _, p := range products {
		built := buildProduct(p, names)
		page = append(page, built)
	}

	return page
}

// buildProduct returns p as the page shows it. names holds each shop's name by id.
func buildProduct(p product.Product, names map[string]string) Product {
	own, similar := splitOffers(p.Offers)
	slices.SortStableFunc(own, byPrice)
	slices.SortStableFunc(similar, byPrice)

	lowest := lowestPrice(own)
	start, bold, end := splitName(p.Name, p.Highlight)

	return Product{
		Name:         p.Name,
		Slug:         product.Slug(p.Name),
		Start:        start,
		Bold:         bold,
		End:          end,
		Category:     p.Category,
		Image:        p.Image,
		Price:        priceText(lowest),
		Offers:       buildOffers(own, lowest, names),
		Alternatives: buildOffers(similar, nil, names),
	}
}

// splitOffers returns the offers for the product itself, then those for
// something similar.
func splitOffers(offers []product.Offer) ([]product.Offer, []product.Offer) {
	own := []product.Offer{}
	similar := []product.Offer{}

	for _, o := range offers {
		if o.Differs == "" {
			own = append(own, o)
		} else {
			similar = append(similar, o)
		}
	}

	return own, similar
}

// byPrice orders offers cheapest first, with those that have no price last.
func byPrice(a, b product.Offer) int {
	switch {
	case a.PricePence == nil && b.PricePence == nil:
		return 0
	case a.PricePence == nil:
		return 1
	case b.PricePence == nil:
		return -1
	}

	return cmp.Compare(*a.PricePence, *b.PricePence)
}

// buildOffers returns offers as the page shows them, marking those priced at
// lowest. lowest is nil when none should be marked.
func buildOffers(offers []product.Offer, lowest *int, names map[string]string) []Offer {
	built := make([]Offer, 0, len(offers))

	for _, o := range offers {
		isLowest := lowest != nil && o.PricePence != nil && *o.PricePence == *lowest

		offer := Offer{
			Shop:    names[o.Retailer],
			Price:   priceText(o.PricePence),
			Lowest:  isLowest,
			Note:    note(o),
			URL:     o.URL,
			Checked: ukDate(o.Checked),
		}
		built = append(built, offer)
	}

	return built
}

// ukDate writes a saved date, like "2026-12-16", day first as the UK writes it:
// "16-12-2026". A date it can't read stays as it is.
func ukDate(saved string) string {
	day, err := time.Parse(time.DateOnly, saved)
	if err != nil {
		return saved
	}

	return day.Format("02-01-2006")
}

// splitName returns name in three parts: the text before highlight, highlight
// itself, and the text after it. With no highlight, all of name is the first part.
func splitName(name, highlight string) (string, string, string) {
	if highlight == "" {
		return name, "", ""
	}

	start, end, _ := strings.Cut(name, highlight)

	return start, highlight, end
}

// lowestPrice returns the lowest price in pence, or nil if there's none.
func lowestPrice(offers []product.Offer) *int {
	var lowest *int

	for _, o := range offers {
		if o.PricePence == nil {
			continue
		}

		if lowest == nil || *o.PricePence < *lowest {
			lowest = o.PricePence
		}
	}

	return lowest
}

// priceText writes pence for the page, like "£9.60".
func priceText(pence *int) string {
	if pence == nil {
		return "Price not listed"
	}

	return "£" + product.Pounds(*pence)
}

// note returns what to say about o: how an alternative differs, like "1.1ml", or
// that it's from a screenshot.
func note(o product.Offer) string {
	if o.Differs != "" {
		return o.Differs
	}

	if o.Source == product.Screenshot {
		return "From your screenshot"
	}

	return ""
}
