// Package site turns the saved products into what the site shows, so the page
// itself only lays it out.
package site

import (
	"github.com/angelinara/shop-pop/internal/product"
)

// Product is one product on the page.
type Product struct {
	Name   string  `json:"name"`
	Note   string  `json:"note"` // "" if its prices can be compared
	Offers []Offer `json:"offers"`
}

// Offer is one shop's listing on the page.
type Offer struct {
	Shop     string `json:"shop"`
	Price    string `json:"price"` // like "£9.60"
	Cheapest bool   `json:"cheapest"`
	Note     string `json:"note"` // "" if there's nothing to say
	URL      string `json:"url"`  // "" if there's no link
	Checked  string `json:"checked"`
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
	lowest, canCompare := lowestPrice(p.Offers)

	built := Product{Name: p.Name}
	if !canCompare {
		built.Note = "No price comparison available"
	}

	for _, o := range p.Offers {
		offer := Offer{
			Shop:     names[o.Retailer],
			Price:    priceText(o),
			Cheapest: canCompare && hasOwnPrice(o) && *o.PricePence == lowest,
			Note:     note(o),
			URL:      o.URL,
			Checked:  o.Checked,
		}

		built.Offers = append(built.Offers, offer)
	}

	return built
}

// lowestPrice returns the lowest price in pence, and whether there are at least
// two prices to compare.
func lowestPrice(offers []product.Offer) (int, bool) {
	lowest := 0
	count := 0

	for _, o := range offers {
		if !hasOwnPrice(o) {
			continue
		}

		if count == 0 || *o.PricePence < lowest {
			lowest = *o.PricePence
		}

		count++
	}

	return lowest, count >= 2
}

// hasOwnPrice reports whether o has a price for the product itself, not for an
// alternative.
func hasOwnPrice(o product.Offer) bool {
	return o.PricePence != nil && o.Differs == ""
}

// priceText returns o's price, like "£9.60".
func priceText(o product.Offer) string {
	if o.PricePence == nil {
		return "Price not listed"
	}

	return "£" + product.Pounds(*o.PricePence)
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
