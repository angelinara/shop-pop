package product

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var whitelist = []Retailer{
	{ID: "lookfantastic", Name: "Lookfantastic", Domain: "www.lookfantastic.com", Search: "https://www.lookfantastic.com/search?q={query}", OtherDomains: []string{"www.lookfantastic.co.uk"}},
	{ID: "asos", Name: "ASOS", Domain: "www.asos.com", Search: "https://www.asos.com/search/?q={query}"},
	{ID: "boots", Name: "Boots", Domain: "www.boots.com"},
}

var categories = []string{"Lips", "Skincare"}

// validProduct has a screenshot offer, a fetched offer with a price, and a
// fetched offer with only a link.
func validProduct() Product {
	return Product{
		Name:     "La Roche-Posay Cicaplast Baume B5 40ml",
		Category: "Skincare",
		EAN:      "3337875816809",
		FoundAt:  "boots",
		Offers: []Offer{
			{Retailer: "boots", Source: Screenshot, PricePence: new(1100), Checked: "2026-12-01"},
			{Retailer: "lookfantastic", Source: Fetched, URL: "https://www.lookfantastic.com/p/x/13938507/", PricePence: new(1100), Checked: "2026-12-01"},
			{Retailer: "asos", Source: Fetched, URL: "https://www.asos.com/x/prd/1", Checked: "2026-12-01"},
		},
	}
}

// TestCheckValid checks that a product with a screenshot offer, a priced fetched
// offer and a link-only fetched offer passes.
func TestCheckValid(t *testing.T) {
	require.NoError(t, validProduct().Check(whitelist, categories))
}

// TestCheckOfferOnOtherDomain checks that an offer's url may be on one of its
// shop's other domains.
func TestCheckOfferOnOtherDomain(t *testing.T) {
	p := validProduct()
	p.Offers[1].URL = "https://www.lookfantastic.co.uk/p/x/13938507/"

	require.NoError(t, p.Check(whitelist, categories))
}

// TestCheckImage checks that a product may have an https photo on any host.
func TestCheckImage(t *testing.T) {
	p := validProduct()
	p.Image = "https://images.asos-media.com/products/a"

	require.NoError(t, p.Check(whitelist, categories))
}

// TestCheckProductFails checks each product-level rule: a name, a category on the
// list, a foundAt on the whitelist, at least one offer, and an https image.
func TestCheckProductFails(t *testing.T) {
	offers := validProduct().Offers

	tests := []struct {
		name    string
		product Product
		want    string
	}{
		{
			name:    "empty name",
			product: Product{Category: "Skincare", FoundAt: "boots", Offers: offers},
			want:    "name is empty",
		},
		{
			name:    "empty category",
			product: Product{Name: "Balm", FoundAt: "boots", Offers: offers},
			want:    "category is empty",
		},
		{
			name:    "category off the list",
			product: Product{Name: "Balm", Category: "skincare", FoundAt: "boots", Offers: offers},
			want:    `category "skincare" is not on the list`,
		},
		{
			name:    "empty foundAt",
			product: Product{Name: "Balm", Category: "Skincare", Offers: offers},
			want:    "foundAt is empty",
		},
		{
			name:    "foundAt off the whitelist",
			product: Product{Name: "Balm", Category: "Skincare", FoundAt: "superdrug", Offers: offers},
			want:    `foundAt "superdrug" is not on the whitelist`,
		},
		{
			name:    "no offers",
			product: Product{Name: "Balm", Category: "Skincare", FoundAt: "boots"},
			want:    "no offers",
		},
		{
			name:    "highlight not in the name",
			product: Product{Name: "Balm", Highlight: "balm", Category: "Skincare", FoundAt: "boots", Offers: offers},
			want:    `highlight "balm" is not in the name`,
		},
		{
			name:    "image on http",
			product: Product{Name: "Balm", Image: "http://example.com/a.jpg", Category: "Skincare", FoundAt: "boots", Offers: offers},
			want:    `image "http://example.com/a.jpg" is not an https address`,
		},
		{
			name:    "image without a host",
			product: Product{Name: "Balm", Image: "https:a.jpg", Category: "Skincare", FoundAt: "boots", Offers: offers},
			want:    `image "https:a.jpg" is not an https address`,
		},
		{
			name:    "image that isn't an address",
			product: Product{Name: "Balm", Image: "a photo", Category: "Skincare", FoundAt: "boots", Offers: offers},
			want:    `image "a photo" is not an https address`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.EqualError(t, tt.product.Check(whitelist, categories), tt.want)
		})
	}
}

// TestCheckOfferFails checks each offer-level rule, one bad offer per case, with
// the exact error it gives.
func TestCheckOfferFails(t *testing.T) {
	tests := []struct {
		name  string
		offer Offer // the product's only offer
		want  string
	}{
		{
			name:  "empty retailer",
			offer: Offer{Source: Screenshot, Checked: "2026-12-01"},
			want:  "offer 1 (): retailer is empty",
		},
		{
			name:  "unknown source",
			offer: Offer{Retailer: "boots", Source: "typed", Checked: "2026-12-01"},
			want:  `offer 1 (boots): source "typed" is not "fetched" or "screenshot"`,
		},
		{
			name:  "empty source",
			offer: Offer{Retailer: "boots", Checked: "2026-12-01"},
			want:  `offer 1 (boots): source "" is not "fetched" or "screenshot"`,
		},
		{
			name:  "old pasted source",
			offer: Offer{Retailer: "boots", Source: "pasted", Checked: "2026-12-01"},
			want:  `offer 1 (boots): source "pasted" is not "fetched" or "screenshot"`,
		},
		{
			name:  "screenshot from off the whitelist",
			offer: Offer{Retailer: "superdrug", Source: Screenshot, Checked: "2026-12-01"},
			want:  "offer 1 (superdrug): retailer is not on the whitelist",
		},
		{
			name:  "fetched from off the whitelist",
			offer: Offer{Retailer: "superdrug", Source: Fetched, URL: "https://www.superdrug.com/x", Checked: "2026-12-01"},
			want:  "offer 1 (superdrug): retailer is not on the whitelist",
		},
		{
			name:  "fetched from a screenshot-only shop",
			offer: Offer{Retailer: "boots", Source: Fetched, URL: "https://www.boots.com/x", Checked: "2026-12-01"},
			want:  "offer 1 (boots): fetched from a retailer that isn't searchable",
		},
		{
			name:  "fetched without a url",
			offer: Offer{Retailer: "lookfantastic", Source: Fetched, Checked: "2026-12-01"},
			want:  "offer 1 (lookfantastic): fetched offer has no url",
		},
		{
			name:  "url on another site",
			offer: Offer{Retailer: "boots", Source: Screenshot, URL: "https://www.superdrug.com/x", Checked: "2026-12-01"},
			want:  `offer 1 (boots): url "https://www.superdrug.com/x" is not on https://www.boots.com`,
		},
		{
			name:  "url over http",
			offer: Offer{Retailer: "boots", Source: Screenshot, URL: "http://www.boots.com/x", Checked: "2026-12-01"},
			want:  `offer 1 (boots): url "http://www.boots.com/x" is not on https://www.boots.com`,
		},
		{
			name:  "javascript url",
			offer: Offer{Retailer: "boots", Source: Screenshot, URL: "javascript:alert(1)", Checked: "2026-12-01"},
			want:  `offer 1 (boots): url "javascript:alert(1)" is not on https://www.boots.com`,
		},
		{
			name:  "url that doesn't parse",
			offer: Offer{Retailer: "boots", Source: Screenshot, URL: "https://www.boots.com/%zz", Checked: "2026-12-01"},
			want:  `offer 1 (boots): url "https://www.boots.com/%zz" is not on https://www.boots.com`,
		},
		{
			name:  "zero price",
			offer: Offer{Retailer: "boots", Source: Screenshot, PricePence: new(0), Checked: "2026-12-01"},
			want:  "offer 1 (boots): pricePence 0 is not a positive number of pence",
		},
		{
			name:  "negative price",
			offer: Offer{Retailer: "boots", Source: Screenshot, PricePence: new(-5), Checked: "2026-12-01"},
			want:  "offer 1 (boots): pricePence -5 is not a positive number of pence",
		},
		{
			name:  "missing checked date",
			offer: Offer{Retailer: "boots", Source: Screenshot},
			want:  `offer 1 (boots): checked "" is not a date like 2026-12-01`,
		},
		{
			name:  "badly formed checked date",
			offer: Offer{Retailer: "boots", Source: Screenshot, Checked: "01/12/2026"},
			want:  `offer 1 (boots): checked "01/12/2026" is not a date like 2026-12-01`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := Product{Name: "Balm", Category: "Skincare", FoundAt: "boots", Offers: []Offer{tt.offer}}

			require.EqualError(t, p.Check(whitelist, categories), tt.want)
		})
	}
}

// TestCheckTwoOffersForOneRetailer checks that a shop can't have two offers on one
// product.
func TestCheckTwoOffersForOneRetailer(t *testing.T) {
	p := Product{
		Name:     "Balm",
		Category: "Skincare",
		FoundAt:  "boots",
		Offers: []Offer{
			{Retailer: "boots", Source: Screenshot, Checked: "2026-12-01"},
			{Retailer: "boots", Source: Screenshot, Checked: "2026-12-02"},
		},
	}

	require.EqualError(t, p.Check(whitelist, categories), "offer 2 (boots): more than one offer for this retailer")
}

// TestCheckReportsEveryProblem checks that Check reports all problems together,
// not just the first.
func TestCheckReportsEveryProblem(t *testing.T) {
	p := validProduct()
	p.Name = ""
	p.Offers[0].PricePence = new(0)

	require.EqualError(t, p.Check(whitelist, categories), "name is empty\noffer 1 (boots): pricePence 0 is not a positive number of pence")
}

// TestOfferWithoutPrice checks that an offer with no price reads as nil and is
// written back without a pricePence field.
func TestOfferWithoutPrice(t *testing.T) {
	var o Offer

	in := `{"retailer":"asos","source":"fetched","url":"https://www.asos.com/x","checked":"2026-12-01"}`
	require.NoError(t, json.Unmarshal([]byte(in), &o))
	assert.Nil(t, o.PricePence)

	out, err := json.Marshal(o)
	require.NoError(t, err)
	assert.JSONEq(t, in, string(out))
}

// TestPriceMustBeWholePence checks that a fraction of a penny can't be read.
func TestPriceMustBeWholePence(t *testing.T) {
	var p Product

	err := json.Unmarshal([]byte(`{"offers":[{"pricePence":1100.5}]}`), &p)
	require.Error(t, err)
}

// TestLoadRetailersWhitelist checks that a whitelist file loads every field, for a
// searchable shop and a screenshot-only shop with no search URL.
func TestLoadRetailersWhitelist(t *testing.T) {
	path := filepath.Join(t.TempDir(), "retailers.json")

	data := `[
		{"id":"lookfantastic","name":"Lookfantastic","domain":"www.lookfantastic.com","search":"https://www.lookfantastic.com/search?q={query}"},
		{"id":"boots","name":"Boots","domain":"www.boots.com"}
	]`
	require.NoError(t, os.WriteFile(path, []byte(data), 0o600))

	retailers, err := LoadRetailers(path)
	require.NoError(t, err)

	want := []Retailer{
		{ID: "lookfantastic", Name: "Lookfantastic", Domain: "www.lookfantastic.com", Search: "https://www.lookfantastic.com/search?q={query}"},
		{ID: "boots", Name: "Boots", Domain: "www.boots.com"},
	}
	assert.Equal(t, want, retailers)
}

// TestLoadRetailersMissingFile checks the error for a whitelist file that
// doesn't exist.
func TestLoadRetailersMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.json")

	_, err := LoadRetailers(path)
	require.EqualError(t, err, "read retailers: open "+path+": no such file or directory")
}

// TestLoadRetailersBadJSON checks the error for a whitelist file that isn't
// valid JSON.
func TestLoadRetailersBadJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "retailers.json")

	require.NoError(t, os.WriteFile(path, []byte(`{"id":`), 0o600))

	_, err := LoadRetailers(path)
	require.EqualError(t, err, "parse retailers "+path+": unexpected end of JSON input")
}

// TestLoadCategories checks that the list of categories loads in its order.
func TestLoadCategories(t *testing.T) {
	path := filepath.Join(t.TempDir(), "categories.json")

	require.NoError(t, os.WriteFile(path, []byte(`["Lips", "Own shop only"]`), 0o600))

	got, err := LoadCategories(path)
	require.NoError(t, err)

	// Every category is read, as written.
	assert.Equal(t, []string{"Lips", "Own shop only"}, got)
}

// TestLoadCategoriesMissingFile checks the error for a list that doesn't exist.
func TestLoadCategoriesMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.json")

	_, err := LoadCategories(path)

	// The error names the file.
	require.EqualError(t, err, "read categories: open "+path+": no such file or directory")
}

// TestLoadCategoriesBadJSON checks the error for a list that isn't valid JSON.
func TestLoadCategoriesBadJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "categories.json")

	require.NoError(t, os.WriteFile(path, []byte(`["Lips"`), 0o600))

	_, err := LoadCategories(path)

	// The error names the file.
	require.EqualError(t, err, "parse categories "+path+": unexpected end of JSON input")
}

// TestSlug checks that a product name becomes a file name of lowercase letters,
// digits and single hyphens.
func TestSlug(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		{"La Roche-Posay Cicaplast Baume B5 40ml", "la-roche-posay-cicaplast-baume-b5-40ml"},
		{"The Ordinary Hyaluronic Acid 2% + B5", "the-ordinary-hyaluronic-acid-2-b5"},
		{"  Balm -- 7.5ml!  ", "balm-7-5ml"},
		{"Crème de la Mer", "cr-me-de-la-mer"},
		{"%%%", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, Slug(tt.name))
		})
	}
}

// TestMerge checks that each new offer replaces the saved one for its shop, a new
// shop's offer is added, the other shops' offers stay, and the category is the
// newer one.
func TestMerge(t *testing.T) {
	old, now, asos := 1100, 960, 1000

	saved := Product{
		Name:     "Cicaplast Baume B5",
		Category: "Skincare",
		FoundAt:  "lookfantastic",
		Offers: []Offer{
			{Retailer: "lookfantastic", Source: Fetched, URL: "https://lf.test/p", PricePence: &old, Checked: "2026-12-01"},
			{Retailer: "boots", Source: Screenshot, Checked: "2026-12-01"},
		},
	}

	newer := Product{
		Name:     "Cicaplast Baume B5",
		Category: "Body",
		EAN:      "3337875683878",
		FoundAt:  "asos",
		Offers: []Offer{
			{Retailer: "lookfantastic", Source: Fetched, URL: "https://lf.test/p", PricePence: &now, Checked: "2026-12-08"},
			{Retailer: "asos", Source: Fetched, URL: "https://asos.test/p", PricePence: &asos, Checked: "2026-12-08"},
		},
	}

	got := saved.Merge(newer)

	// Lookfantastic is replaced, Boots stays, and ASOS is added at the end.
	want := []Offer{newer.Offers[0], saved.Offers[1], newer.Offers[1]}
	assert.Equal(t, want, got.Offers)

	// foundAt stays where the product was first found.
	assert.Equal(t, "lookfantastic", got.FoundAt)

	// The missing EAN is filled in.
	assert.Equal(t, "3337875683878", got.EAN)

	// The newer category replaces the saved one, so it can be changed.
	assert.Equal(t, "Body", got.Category)

	// The saved product is not changed.
	assert.Equal(t, &old, saved.Offers[0].PricePence)
}

// TestMergeKeepsSavedEAN checks that a saved EAN isn't replaced.
func TestMergeKeepsSavedEAN(t *testing.T) {
	saved := Product{EAN: "111"}

	got := saved.Merge(Product{EAN: "222"})

	// The saved EAN wins.
	assert.Equal(t, "111", got.EAN)
}

// TestMergeHighlight checks that a new highlight replaces the saved one, and an
// empty one keeps it.
func TestMergeHighlight(t *testing.T) {
	saved := Product{Highlight: "Balm"}

	replaced := saved.Merge(Product{Highlight: "Baume"})
	kept := saved.Merge(Product{})

	assert.Equal(t, "Baume", replaced.Highlight)
	assert.Equal(t, "Balm", kept.Highlight)
}

// TestMergeImage checks that a new image replaces the saved one, and an empty one
// keeps it.
func TestMergeImage(t *testing.T) {
	saved := Product{Image: "https://img.test/old.jpg"}

	replaced := saved.Merge(Product{Image: "https://img.test/new.jpg"})
	kept := saved.Merge(Product{})

	assert.Equal(t, "https://img.test/new.jpg", replaced.Image)
	assert.Equal(t, "https://img.test/old.jpg", kept.Image)
}

// TestCommitMessage checks the message for a new product, a price change, a
// recheck, and a change that isn't a price.
func TestCommitMessage(t *testing.T) {
	old, now := 1100, 960

	saved := Product{
		Name: "Cicaplast",
		Offers: []Offer{
			{Retailer: "lookfantastic", PricePence: &old, Checked: "2026-12-01"},
		},
	}

	cheaper := Product{
		Name: "Cicaplast",
		Offers: []Offer{
			{Retailer: "lookfantastic", PricePence: &now, Checked: "2026-12-08"},
			{Retailer: "asos", PricePence: &old, Checked: "2026-12-08"},
		},
	}

	rechecked := Product{
		Name: "Cicaplast",
		Offers: []Offer{
			{Retailer: "lookfantastic", PricePence: &old, Checked: "2026-12-08"},
		},
	}

	withEAN := rechecked
	withEAN.EAN = "3337875683878"

	tests := []struct {
		name  string
		saved *Product
		p     Product
		want  string
	}{
		{
			name: "new product",
			p:    saved,
			want: "data: add cicaplast",
		},
		{
			name:  "price changes",
			saved: &saved,
			p:     cheaper,
			want:  "data: update cicaplast\n\nlookfantastic 11.00 -> 9.60\nasos none -> 11.00",
		},
		{
			name:  "only dates moved",
			saved: &saved,
			p:     rechecked,
			want:  "data: recheck cicaplast",
		},
		{
			name:  "barcode added",
			saved: &saved,
			p:     withEAN,
			want:  "data: update cicaplast",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// The message matches the change.
			assert.Equal(t, tt.want, CommitMessage("cicaplast", tt.saved, tt.p))
		})
	}
}

// TestFillChecked checks that only offers with no checked date get the date.
func TestFillChecked(t *testing.T) {
	offers := []Offer{{Retailer: "boots"}, {Retailer: "asos", Checked: "2026-12-01"}}

	FillChecked(offers, "2026-12-10")

	// The empty date is filled and the other stays.
	assert.Equal(t, "2026-12-10", offers[0].Checked)
	assert.Equal(t, "2026-12-01", offers[1].Checked)
}

// TestLoadAll checks that every product file is read in name order, and other
// files are skipped.
func TestLoadAll(t *testing.T) {
	folder := t.TempDir()
	files := map[string]string{
		"b.json":    `{"name":"B","category":"Lips","foundAt":"boots","offers":[{"retailer":"boots","source":"screenshot","checked":"2026-12-14"}]}`,
		"a.json":    `{"name":"A","category":"Lips","foundAt":"boots","offers":[{"retailer":"boots","source":"screenshot","checked":"2026-12-14"}]}`,
		".DS_Store": "not a product",
	}

	for name, text := range files {
		path := filepath.Join(folder, name)
		require.NoError(t, os.WriteFile(path, []byte(text), 0o600))
	}

	retailers := []Retailer{{ID: "boots"}}
	got, err := LoadAll(folder, retailers, categories)
	require.NoError(t, err)

	// Only the two products are read, A first.
	require.Len(t, got, 2)
	assert.Equal(t, "A", got[0].Name)
	assert.Equal(t, "B", got[1].Name)
}

// TestLoadAllMissingFolder checks the error when there's no products folder.
func TestLoadAllMissingFolder(t *testing.T) {
	folder := filepath.Join(t.TempDir(), "missing")

	_, err := LoadAll(folder, nil, nil)
	require.EqualError(t, err, "read products: open "+folder+": no such file or directory")
}
