// Package product holds the retailer whitelist and the product files, and checks
// that a product is valid before it is saved.
package product

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

// Retailer is a shop on the whitelist, data/retailers.json. A shop with no Search
// URL is screenshot-only.
type Retailer struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Domain string `json:"domain"`
	Search string `json:"search"` // search URL with {query} in place of the search words
}

// Source says where an offer came from.
type Source string

const (
	// Fetched means the offer came from `shop-pop search` and `shop-pop fetch`, on a
	// whitelisted shop.
	Fetched Source = "fetched"
	// Screenshot means the offer came from my screenshot, from any shop on the
	// whitelist.
	Screenshot Source = "screenshot"
)

// Offer is one shop's listing of a product.
type Offer struct {
	Retailer   string `json:"retailer"`
	Source     Source `json:"source"`
	URL        string `json:"url,omitempty"`
	PricePence *int   `json:"pricePence,omitempty"` // nil when the shop gave no price
	Checked    string `json:"checked"`              // date the offer was read, as 2006-01-02
}

// Product is one file in data/products/.
type Product struct {
	Name    string  `json:"name"`
	EAN     string  `json:"ean,omitempty"`
	FoundAt string  `json:"foundAt"`
	Offers  []Offer `json:"offers"`
}

// Slug turns a product name into its file name, without .json: lowercase letters
// and digits, with a hyphen for each run of anything else.
func Slug(name string) string {
	var b strings.Builder

	hyphen := false

	for _, r := range strings.ToLower(name) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			if hyphen && b.Len() > 0 {
				b.WriteByte('-')
			}

			b.WriteRune(r)

			hyphen = false
		} else {
			hyphen = true
		}
	}

	return b.String()
}

// LoadRetailers reads the whitelist from path.
func LoadRetailers(path string) ([]Retailer, error) {
	data, err := os.ReadFile(path) //nolint:gosec // path is the repo's own whitelist
	if err != nil {
		return nil, fmt.Errorf("read retailers: %w", err)
	}

	var retailers []Retailer

	err = json.Unmarshal(data, &retailers)
	if err != nil {
		return nil, fmt.Errorf("parse retailers %s: %w", path, err)
	}

	return retailers, nil
}

// Check returns every problem with p, joined into one error, or nil if p is valid.
// retailers is the whitelist that a fetched offer's retailer must be on.
func (p Product) Check(retailers []Retailer) error {
	known := make(map[string]Retailer, len(retailers))
	for _, r := range retailers {
		known[r.ID] = r
	}

	var errs []error

	if p.Name == "" {
		errs = append(errs, errors.New("name is empty"))
	}

	if p.FoundAt == "" {
		errs = append(errs, errors.New("foundAt is empty"))
	} else if _, ok := known[p.FoundAt]; !ok {
		errs = append(errs, fmt.Errorf("foundAt %q is not on the whitelist", p.FoundAt))
	}

	if len(p.Offers) == 0 {
		errs = append(errs, errors.New("no offers"))
	}

	seen := make(map[string]bool, len(p.Offers))

	for i, o := range p.Offers {
		errs = append(errs, checkOffer(i, o, known, seen)...)
	}

	return errors.Join(errs...)
}

func checkOffer(i int, o Offer, known map[string]Retailer, seen map[string]bool) []error {
	var errs []error

	where := fmt.Sprintf("offer %d (%s)", i+1, o.Retailer)

	r, onList := known[o.Retailer]

	switch {
	case o.Retailer == "":
		errs = append(errs, fmt.Errorf("%s: retailer is empty", where))
	case !onList:
		errs = append(errs, fmt.Errorf("%s: retailer is not on the whitelist", where))
	case seen[o.Retailer]:
		errs = append(errs, fmt.Errorf("%s: more than one offer for this retailer", where))
	}

	seen[o.Retailer] = true

	switch o.Source {
	case Fetched:
		if onList && r.Search == "" {
			errs = append(errs, fmt.Errorf("%s: fetched from a retailer that isn't searchable", where))
		}

		if o.URL == "" {
			errs = append(errs, fmt.Errorf("%s: fetched offer has no url", where))
		}
	case Screenshot:
	default:
		errs = append(errs, fmt.Errorf("%s: source %q is not %q or %q", where, o.Source, Fetched, Screenshot))
	}

	if o.PricePence != nil && *o.PricePence <= 0 {
		errs = append(errs, fmt.Errorf("%s: pricePence %d is not a positive number of pence", where, *o.PricePence))
	}

	_, err := time.Parse(time.DateOnly, o.Checked)
	if err != nil {
		errs = append(errs, fmt.Errorf("%s: checked %q is not a date like 2026-12-01", where, o.Checked))
	}

	return errs
}
