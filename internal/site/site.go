// Package site turns the saved products into what the site shows, so the page
// itself only lays it out.
package site

import (
	"strings"
	"time"

	"github.com/angelinara/shop-pop/internal/product"
)

// Product is one product on the page.
type Product struct {
	Name     string  `json:"name"`
	Start    string  `json:"start"` // the name up to its highlight, or the whole name
	Bold     string  `json:"bold"`  // the highlight, shown in bold, or ""
	End      string  `json:"end"`   // the name after its highlight
	Category string  `json:"category"`
	Image    string  `json:"image"` // https address of its photo, or ""
	Price    string  `json:"price"` // its lowest price, like "£9.60"
	Note     string  `json:"note"`  // "Alternative products" if it has an alternative and no prices to compare, or ""
	Offers   []Offer `json:"offers"`
}

// Offer is one shop's listing on the page.
type Offer struct {
	Shop     string `json:"shop"`
	Price    string `json:"price"`    // like "£9.60"
	Lowest   bool   `json:"lowest"`   // its price is the lowest of two or more
	Cheapest bool   `json:"cheapest"` // the lowest, and another price is higher
	Note     string `json:"note"`     // "" if there's nothing to say
	URL      string `json:"url"`      // "" if there's no link
	Checked  string `json:"checked"`  // UK style, like "16-12-2026"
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
	offers := p.Offers
	lowest, count := lowestPrice(offers)
	canCompare := count >= 2
	differ := canCompare && hasHigherPrice(offers, *lowest)

	start, bold, end := splitName(p.Name, p.Highlight)

	built := Product{
		Name:     p.Name,
		Start:    start,
		Bold:     bold,
		End:      end,
		Category: p.Category,
		Image:    p.Image,
		Price:    priceText(lowest),
	}
	// With nothing to compare, an alternative is all there is to point out.
	if !canCompare && hasAlternative(offers) {
		built.Note = "Alternative products"
	}

	for _, o := range offers {
		isLowest := canCompare && hasOwnPrice(o) && *o.PricePence == *lowest

		offer := Offer{
			Shop:     names[o.Retailer],
			Price:    priceText(o.PricePence),
			Lowest:   isLowest,
			Cheapest: isLowest && differ,
			Note:     note(o),
			URL:      o.URL,
			Checked:  ukDate(o.Checked),
		}

		built.Offers = append(built.Offers, offer)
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

// lowestPrice returns the lowest price in pence, or nil if there's none, and how
// many prices there are to compare.
func lowestPrice(offers []product.Offer) (*int, int) {
	var lowest *int

	count := 0

	for _, o := range offers {
		if !hasOwnPrice(o) {
			continue
		}

		if lowest == nil || *o.PricePence < *lowest {
			lowest = o.PricePence
		}

		count++
	}

	return lowest, count
}

// hasHigherPrice reports whether any offer has its own price above lowest, so
// that the lowest is really cheaper.
func hasHigherPrice(offers []product.Offer, lowest int) bool {
	for _, o := range offers {
		if hasOwnPrice(o) && *o.PricePence > lowest {
			return true
		}
	}

	return false
}

// hasAlternative reports whether any offer is for a similar product, not the
// product itself.
func hasAlternative(offers []product.Offer) bool {
	for _, o := range offers {
		if o.Differs != "" {
			return true
		}
	}

	return false
}

// hasOwnPrice reports whether o has a price for the product itself, not for an
// alternative.
func hasOwnPrice(o product.Offer) bool {
	return o.PricePence != nil && o.Differs == ""
}

// priceText writes pence for the page, like "£9.60".
func priceText(pence *int) string {
	if pence == nil {
		return "Price not listed"
	}

	return "£" + product.Pounds(*pence)
}

// note returns what to say about o: how an alternative differs, or that it's from
// a screenshot.
func note(o product.Offer) string {
	if o.Differs != "" {
		return "Alternative: " + o.Differs
	}

	if o.Source == product.Screenshot {
		return "From your screenshot"
	}

	return ""
}
