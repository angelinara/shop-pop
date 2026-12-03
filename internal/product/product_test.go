package product

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

var whitelist = []Retailer{
	{ID: "lookfantastic", Name: "Lookfantastic", Domain: "www.lookfantastic.com", Search: "https://www.lookfantastic.com/search?q={query}"},
}

func validProduct() Product {
	return Product{
		Name:    "La Roche-Posay Cicaplast Baume B5 40ml",
		EAN:     "3337875816809",
		FoundAt: "boots",
		Offers: []Offer{
			{Retailer: "boots", Source: Pasted, PricePence: 1100, Checked: "2026-12-01"},
			{Retailer: "lookfantastic", Source: Fetched, URL: "https://www.lookfantastic.com/p/x/13938507/", PricePence: 1100, Checked: "2026-12-01"},
		},
	}
}

func TestCheckValid(t *testing.T) {
	err := validProduct().Check(whitelist)
	if err != nil {
		t.Fatalf("Check() = %v, want nil", err)
	}
}

func TestCheckFails(t *testing.T) {
	tests := []struct {
		name   string
		change func(p *Product)
		want   string
	}{
		{"empty name", func(p *Product) { p.Name = "" }, "name is empty"},
		{"empty foundAt", func(p *Product) { p.FoundAt = "" }, "foundAt is empty"},
		{"no offers", func(p *Product) { p.Offers = nil }, "no offers"},
		{"empty retailer", func(p *Product) { p.Offers[0].Retailer = "" }, "offer 1 (): retailer is empty"},
		{"two offers for one retailer", func(p *Product) { p.Offers[1].Retailer = "boots"; p.Offers[1].Source = Pasted }, "offer 2 (boots): more than one offer for this retailer"},
		{"unknown source", func(p *Product) { p.Offers[0].Source = "typed" }, `offer 1 (boots): source "typed" is not "fetched" or "pasted"`},
		{"empty source", func(p *Product) { p.Offers[0].Source = "" }, `offer 1 (boots): source "" is not "fetched" or "pasted"`},
		{"fetched from off the whitelist", func(p *Product) { p.Offers[0].Source = Fetched }, "offer 1 (boots): fetched from a retailer not on the whitelist"},
		{"zero price", func(p *Product) { p.Offers[0].PricePence = 0 }, "offer 1 (boots): pricePence 0 is not a positive number of pence"},
		{"negative price", func(p *Product) { p.Offers[0].PricePence = -5 }, "offer 1 (boots): pricePence -5 is not a positive number of pence"},
		{"missing checked date", func(p *Product) { p.Offers[0].Checked = "" }, `offer 1 (boots): checked "" is not a date like 2026-12-01`},
		{"badly formed checked date", func(p *Product) { p.Offers[0].Checked = "01/12/2026" }, `offer 1 (boots): checked "01/12/2026" is not a date like 2026-12-01`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := validProduct()
			tt.change(&p)

			err := p.Check(whitelist)
			if err == nil {
				t.Fatalf("Check() = nil, want %q", tt.want)
			}

			if err.Error() != tt.want {
				t.Errorf("Check() = %q, want %q", err.Error(), tt.want)
			}
		})
	}
}

func TestCheckReportsEveryProblem(t *testing.T) {
	p := validProduct()
	p.Name = ""
	p.Offers[0].PricePence = 0

	err := p.Check(whitelist)

	want := "name is empty\noffer 1 (boots): pricePence 0 is not a positive number of pence"
	if err == nil || err.Error() != want {
		t.Errorf("Check() = %v, want %q", err, want)
	}
}

func TestPriceMustBeWholePence(t *testing.T) {
	var p Product

	err := json.Unmarshal([]byte(`{"offers":[{"pricePence":1100.5}]}`), &p)
	if err == nil {
		t.Fatal("Unmarshal() = nil, want an error for a fraction of a penny")
	}
}

func TestLoadRetailersWhitelist(t *testing.T) {
	retailers, err := LoadRetailers(filepath.Join("..", "..", "data", "retailers.json"))
	if err != nil {
		t.Fatalf("LoadRetailers() error = %v", err)
	}

	ids := make([]string, 0, len(retailers))
	for _, r := range retailers {
		ids = append(ids, r.ID)

		if r.Name == "" || r.Domain == "" || !strings.Contains(r.Search, "{query}") {
			t.Errorf("retailer %q is incomplete: %+v", r.ID, r)
		}
	}

	want := []string{"lookfantastic", "cultbeauty", "asos", "johnlewis", "spacenk"}
	if !reflect.DeepEqual(ids, want) {
		t.Errorf("ids = %v, want %v", ids, want)
	}
}

func TestLoadRetailersMissingFile(t *testing.T) {
	_, err := LoadRetailers(filepath.Join(t.TempDir(), "missing.json"))
	if err == nil || !strings.HasPrefix(err.Error(), "read retailers: ") {
		t.Errorf("LoadRetailers() error = %v, want a read retailers error", err)
	}
}

func TestLoadRetailersBadJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "retailers.json")

	err := os.WriteFile(path, []byte(`{"id":`), 0o600)
	if err != nil {
		t.Fatal(err)
	}

	_, err = LoadRetailers(path)
	if err == nil || !strings.HasPrefix(err.Error(), "parse retailers "+path+": ") {
		t.Errorf("LoadRetailers() error = %v, want a parse retailers error", err)
	}
}
