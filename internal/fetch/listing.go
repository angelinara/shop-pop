package fetch

import (
	"encoding/json"
	"math"
	"slices"
	"strconv"

	"github.com/angelinara/shop-pop/internal/product"
)

// Listing is one size or shade on a product page. Fields the JSON-LD doesn't have
// are left out.
type Listing struct {
	Name  string        `json:"name"`
	EAN   string        `json:"ean,omitempty"`
	Image string        `json:"image,omitempty"` // address of its photo on the shop's image server
	Offer product.Offer `json:"offer"`
}

// node is one JSON-LD object, such as {"@type": "Product", "name": "Balm"}.
type node map[string]any

// findProducts returns every Product and ProductGroup in v, which may be one
// object, a list, or an object holding a list in @graph.
func findProducts(v any) []node {
	var found []node

	switch v := v.(type) {
	case []any:
		for _, item := range v {
			found = append(found, findProducts(item)...)
		}
	case map[string]any:
		if isProductType(v["@type"]) {
			return []node{v}
		}

		return findProducts(v["@graph"])
	}

	return found
}

// isProductType reports whether a JSON-LD @type, which may be one type or a list
// of them, includes Product or ProductGroup.
func isProductType(t any) bool {
	types := asList(t)

	return slices.Contains(types, any("Product")) || slices.Contains(types, any("ProductGroup"))
}

// readListings returns the listing of each of p's sizes, or of p itself if it has
// none. A size with no name or photo gets p's.
func readListings(p node, retailer, pageURL string) []Listing {
	var listings []Listing

	for _, item := range asList(p["hasVariant"]) {
		variant, ok := item.(map[string]any)
		if !ok {
			continue
		}

		listing := readListing(variant, retailer, pageURL)
		if listing.Name == "" {
			listing.Name = text(p["name"])
		}

		if listing.Image == "" {
			listing.Image = photoOf(p)
		}

		listings = append(listings, listing)
	}

	if len(listings) == 0 {
		listing := readListing(p, retailer, pageURL)
		listings = append(listings, listing)
	}

	return listings
}

// readListing reads the standard fields of p. Its link is pageURL if it has none
// of its own.
func readListing(p node, retailer, pageURL string) Listing {
	offer := onlyOffer(p)

	link := firstText(offer["url"], p["url"], pageURL)
	ean := firstText(
		p["gtin13"], p["gtin12"], p["gtin"],
		offer["gtin13"], offer["gtin12"], offer["gtin"],
	)

	return Listing{
		Name:  text(p["name"]),
		EAN:   ean,
		Image: photoOf(p),
		Offer: product.Offer{
			Retailer:   retailer,
			Source:     product.Fetched,
			URL:        link,
			PricePence: pricePence(offer),
		},
	}
}

// photoOf returns the address of p's first photo, or "" if it has none. Its image
// may be an address, an ImageObject, or a list of either.
func photoOf(p node) string {
	images := asList(p["image"])
	if len(images) == 0 {
		return ""
	}

	first := images[0]

	object, ok := first.(map[string]any)
	if ok {
		return firstText(object["contentUrl"], object["url"])
	}

	address, _ := first.(string)

	return address
}

// onlyOffer returns p's offer. It's empty if p has none, or has several, because
// then it's unclear which price is right.
func onlyOffer(p node) node {
	offers := asList(p["offers"])
	if len(offers) != 1 {
		return node{}
	}

	offer, ok := offers[0].(map[string]any)
	if !ok {
		return node{}
	}

	return offer
}

// pricePence returns the offer's price in pence, or nil if it has no price in
// pounds. For example, "16.39" and 16.39 both give 1639.
func pricePence(offer node) *int {
	if text(offer["priceCurrency"]) != "GBP" {
		return nil
	}

	pounds, err := strconv.ParseFloat(text(offer["price"]), 64)
	if err != nil {
		return nil
	}

	pence := int(math.Round(pounds * 100))
	if pence <= 0 {
		return nil
	}

	return &pence
}

// pick returns the listings pageURL points to, or all of them if it can't tell.
func pick(listings []Listing, pageURL string) []Listing {
	// The only listing is the page's own product.
	if len(listings) == 1 {
		listings[0].Offer.URL = pageURL

		return listings
	}

	var matches []Listing

	for _, l := range listings {
		if l.Offer.URL == pageURL {
			matches = append(matches, l)
		}
	}

	if len(matches) == 0 {
		return listings
	}

	return matches
}

// asList returns v as a list, because JSON-LD writes a list of one as the item
// itself. For example, "Product" gives ["Product"], and nil gives an empty list.
func asList(v any) []any {
	if v == nil {
		return nil
	}

	list, ok := v.([]any)
	if ok {
		return list
	}

	return []any{v}
}

// firstText returns the first value that has text, or "".
func firstText(values ...any) string {
	for _, v := range values {
		s := text(v)
		if s != "" {
			return s
		}
	}

	return ""
}

// text returns a JSON string or number as text, or "" for anything else. For
// example, "11.00" gives "11.00" and 11 gives "11".
func text(v any) string {
	switch v := v.(type) {
	case string:
		return v
	case json.Number:
		return v.String()
	}

	return ""
}
