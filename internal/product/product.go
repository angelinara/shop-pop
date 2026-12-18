// Package product holds the retailer whitelist and the product files, and checks
// that a product is valid before it is saved.
package product

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"slices"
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
	// OtherDomains are the shop's other hosts, like "lookfantastic.com", that lead
	// to the same shop.
	OtherDomains []string `json:"otherDomains,omitempty"`
}

// Owns reports whether host is one of r's domains.
func (r Retailer) Owns(host string) bool {
	return host == r.Domain || slices.Contains(r.OtherDomains, host)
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
	Differs    string `json:"differs,omitempty"`    // how an alternative differs from the product, like "2026 model, Graphite"
	Checked    string `json:"checked,omitempty"`    // date the offer was read, as 2006-01-02
}

// Product is one file in data/products/.
type Product struct {
	Name      string  `json:"name"`
	Highlight string  `json:"highlight,omitempty"` // words of the name the page shows in bold, like "Concealer"
	Category  string  `json:"category"`            // one of data/categories.json
	EAN       string  `json:"ean,omitempty"`
	Image     string  `json:"image,omitempty"` // https address of a shop's photo of it, never a copy
	FoundAt   string  `json:"foundAt"`
	Offers    []Offer `json:"offers"`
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

// FillChecked sets the checked date of every offer that has none to date.
func FillChecked(offers []Offer, date string) {
	for i := range offers {
		if offers[i].Checked == "" {
			offers[i].Checked = date
		}
	}
}

// Merge returns the saved product p updated with newer. Each of newer's offers
// replaces p's offer for that shop, or is added if p has none, and p's other
// offers stay. The name and foundAt stay as saved, the category is newer's so it
// can be changed, the highlight and image are newer's if it has them, and the EAN
// is filled in if p has none.
func (p Product) Merge(newer Product) Product {
	merged := p
	merged.Offers = slices.Clone(p.Offers)
	merged.Category = newer.Category

	if newer.Highlight != "" {
		merged.Highlight = newer.Highlight
	}

	if newer.Image != "" {
		merged.Image = newer.Image
	}

	if merged.EAN == "" {
		merged.EAN = newer.EAN
	}

	for _, o := range newer.Offers {
		i := offerFor(merged.Offers, o.Retailer)
		if i < 0 {
			merged.Offers = append(merged.Offers, o)
		} else {
			merged.Offers[i] = o
		}
	}

	return merged
}

// offerFor returns the index of retailer's offer in offers, or -1.
func offerFor(offers []Offer, retailer string) int {
	for i, o := range offers {
		if o.Retailer == retailer {
			return i
		}
	}

	return -1
}

// CommitMessage returns the commit message for saving product p as slug. saved is
// the product before, or nil if it's new. A changed price gets a line like
// "lookfantastic 11.00 -> 9.60", and a save where only the checked dates moved is
// a recheck.
func CommitMessage(slug string, saved *Product, p Product) string {
	if saved == nil {
		return "data: add " + slug
	}

	var lines []string

	for _, o := range p.Offers {
		var old *int

		i := offerFor(saved.Offers, o.Retailer)
		if i >= 0 {
			old = saved.Offers[i].PricePence
		}

		if price(old) != price(o.PricePence) {
			lines = append(lines, o.Retailer+" "+price(old)+" -> "+price(o.PricePence))
		}
	}

	if len(lines) > 0 {
		return "data: update " + slug + "\n\n" + strings.Join(lines, "\n")
	}

	if reflect.DeepEqual(withoutDates(*saved), withoutDates(p)) {
		return "data: recheck " + slug
	}

	return "data: update " + slug
}

// price writes pence as pounds, like 9.60, or "none".
func price(pence *int) string {
	if pence == nil {
		return "none"
	}

	return Pounds(*pence)
}

// Pounds writes pence as pounds. For example, 960 gives "9.60".
func Pounds(pence int) string {
	return fmt.Sprintf("%d.%02d", pence/100, pence%100)
}

// withoutDates returns p with every offer's checked date cleared.
func withoutDates(p Product) Product {
	p.Offers = slices.Clone(p.Offers)
	for i := range p.Offers {
		p.Offers[i].Checked = ""
	}

	return p
}

// LoadRetailers reads the whitelist from path.
func LoadRetailers(path string) ([]Retailer, error) {
	data, err := os.ReadFile(filepath.Clean(path))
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

// LoadCategories reads the list of categories a product can have from path.
func LoadCategories(path string) ([]string, error) {
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return nil, fmt.Errorf("read categories: %w", err)
	}

	var categories []string

	err = json.Unmarshal(data, &categories)
	if err != nil {
		return nil, fmt.Errorf("parse categories %s: %w", path, err)
	}

	return categories, nil
}

// Load reads the product saved at path. The error is fs.ErrNotExist if there's none.
func Load(path string) (*Product, error) {
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return nil, fmt.Errorf("read saved product: %w", err)
	}

	var saved Product

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()

	err = decoder.Decode(&saved)
	if err != nil {
		return nil, fmt.Errorf("parse saved product %s: %w", path, err)
	}

	return &saved, nil
}

// LoadAll reads and checks every product saved in folder, in file name order.
func LoadAll(folder string, retailers []Retailer, categories []string) ([]Product, error) {
	files, err := os.ReadDir(folder)
	if err != nil {
		return nil, fmt.Errorf("read products: %w", err)
	}

	products := make([]Product, 0, len(files))

	for _, f := range files {
		if filepath.Ext(f.Name()) != ".json" {
			continue
		}

		path := filepath.Join(folder, f.Name())

		p, err := Load(path)
		if err != nil {
			return nil, err
		}

		err = p.Check(retailers, categories)
		if err != nil {
			return nil, fmt.Errorf("check %s: %w", path, err)
		}

		products = append(products, *p)
	}

	return products, nil
}

// Check returns every problem with p, joined into one error, or nil if p is valid.
// retailers is the whitelist that a fetched offer's retailer must be on, and
// categories is the list p's category must be on.
func (p Product) Check(retailers []Retailer, categories []string) error {
	known := make(map[string]Retailer, len(retailers))
	for _, r := range retailers {
		known[r.ID] = r
	}

	var errs []error

	if p.Name == "" {
		errs = append(errs, errors.New("name is empty"))
	}

	if !strings.Contains(p.Name, p.Highlight) {
		errs = append(errs, fmt.Errorf("highlight %q is not in the name", p.Highlight))
	}

	if p.Image != "" && !isHTTPS(p.Image) {
		errs = append(errs, fmt.Errorf("image %q is not an https address", p.Image))
	}

	if p.Category == "" {
		errs = append(errs, errors.New("category is empty"))
	} else if !slices.Contains(categories, p.Category) {
		errs = append(errs, fmt.Errorf("category %q is not on the list", p.Category))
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

	if onList && o.URL != "" && !onShop(o.URL, r) {
		errs = append(errs, fmt.Errorf("%s: url %q is not on https://%s", where, o.URL, r.Domain))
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

// onShop says whether link is an https address on one of r's domains.
func onShop(link string, r Retailer) bool {
	u, err := url.Parse(link)
	if err != nil {
		return false
	}

	return u.Scheme == "https" && r.Owns(u.Host)
}

// isHTTPS reports whether link is an https address with a host, like
// "https://images.asos-media.com/products/a".
func isHTTPS(link string) bool {
	u, err := url.Parse(link)
	if err != nil {
		return false
	}

	return u.Scheme == "https" && u.Host != ""
}
