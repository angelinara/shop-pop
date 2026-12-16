// Command shop-pop holds the helpers the /shop-add skill runs. Each prints JSON on
// stdout, and errors on stderr with a non-zero exit.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/angelinara/shop-pop/internal/fetch"
	"github.com/angelinara/shop-pop/internal/product"
	"github.com/angelinara/shop-pop/internal/search"
	"github.com/angelinara/shop-pop/internal/site"
)

const usage = `usage:
  shop-pop fetch <url>
  shop-pop search [--except <retailer>] <query>
  shop-pop add < product.json
  shop-pop export`

// timeout stops a shop that never answers from hanging the skill.
const timeout = 30 * time.Second

// errUsage means the arguments are wrong, so run prints the usage.
var errUsage = errors.New("usage")

// env is what the commands read from and write to, so tests can swap it.
type env struct {
	stdin      io.Reader
	stdout     io.Writer
	stderr     io.Writer
	client     *http.Client
	retailers  string // path to the whitelist
	categories string // path to the list of categories
	products   string // folder of product files
	today      string // the date add gives an offer with no checked date
}

func main() {
	e := env{
		stdin:      os.Stdin,
		stdout:     os.Stdout,
		stderr:     os.Stderr,
		client:     http.DefaultClient,
		retailers:  "data/retailers.json",
		categories: "data/categories.json",
		products:   "data/products",
		today:      time.Now().Format(time.DateOnly),
	}

	os.Exit(run(context.Background(), os.Args[1:], e))
}

// run runs the command in args and returns the exit code.
func run(ctx context.Context, args []string, e env) int {
	// The command, like fetch, and the words after it.
	var (
		cmd  string
		rest []string
	)

	if len(args) > 0 {
		cmd, rest = args[0], args[1:]
	}

	var err error

	switch {
	case cmd == "fetch" && len(rest) == 1:
		err = runFetch(ctx, e, rest[0])
	case cmd == "search":
		err = runSearch(ctx, e, rest)
	case cmd == "add" && len(rest) == 0:
		err = runAdd(e)
	case cmd == "export" && len(rest) == 0:
		err = runExport(e)
	default:
		err = errUsage
	}

	if errors.Is(err, errUsage) {
		_, _ = fmt.Fprintln(e.stderr, usage)

		return 1
	}

	if err != nil {
		_, _ = fmt.Fprintln(e.stderr, "shop-pop:", err)

		return 1
	}

	return 0
}

// runFetch prints the listings on a whitelisted shop's product page.
func runFetch(ctx context.Context, e env, pageURL string) error {
	retailers, err := product.LoadRetailers(e.retailers)
	if err != nil {
		return fmt.Errorf("fetch: %w", err)
	}

	link, err := url.Parse(pageURL)
	if err != nil {
		return fmt.Errorf("fetch: %w", err)
	}

	r, onList := findDomain(retailers, link.Host)
	if !onList {
		return fmt.Errorf("fetch: %q is not a shop on the whitelist", link.Host)
	}

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	listings, err := fetch.Get(ctx, e.client, r.ID, pageURL)
	if err != nil {
		return fmt.Errorf("fetch: %w", err)
	}

	return printJSON(e.stdout, listings)
}

// findDomain returns the retailer with this domain, and whether it's on the list.
func findDomain(retailers []product.Retailer, domain string) (product.Retailer, bool) {
	for _, r := range retailers {
		if r.Domain == domain {
			return r, true
		}
	}

	return product.Retailer{}, false
}

// runSearch searches every searchable shop. The query may be quoted or not:
// search --except boots cicaplast baume b5
func runSearch(ctx context.Context, e env, args []string) error {
	flags := flag.NewFlagSet("search", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	except := flags.String("except", "", "the shop to skip")

	err := flags.Parse(args)
	if err != nil {
		return errUsage
	}

	query := strings.Join(flags.Args(), " ")
	if query == "" {
		return errUsage
	}

	retailers, err := product.LoadRetailers(e.retailers)
	if err != nil {
		return fmt.Errorf("search: %w", err)
	}

	_, onList := findRetailer(retailers, *except)
	if *except != "" && !onList {
		return fmt.Errorf("search: retailer %q is not on the whitelist", *except)
	}

	shops := search.All(ctx, e.client, retailers, *except, query)

	return printJSON(e.stdout, shops)
}

// findRetailer returns the retailer with this id, and whether it's on the list.
func findRetailer(retailers []product.Retailer, id string) (product.Retailer, bool) {
	for _, r := range retailers {
		if r.ID == id {
			return r, true
		}
	}

	return product.Retailer{}, false
}

// added is what add prints.
type added struct {
	File   string `json:"file"`
	Commit string `json:"commit"`
}

// runAdd reads a product as JSON on stdin, checks it, and writes it to its file.
func runAdd(e env) error {
	dec := json.NewDecoder(e.stdin)
	dec.DisallowUnknownFields() // a misspelt field fails instead of being dropped

	var p product.Product

	err := dec.Decode(&p)
	if err != nil {
		return fmt.Errorf("add: read product: %w", err)
	}

	product.FillChecked(p.Offers, e.today)

	retailers, err := product.LoadRetailers(e.retailers)
	if err != nil {
		return fmt.Errorf("add: %w", err)
	}

	categories, err := product.LoadCategories(e.categories)
	if err != nil {
		return fmt.Errorf("add: %w", err)
	}

	err = p.Check(retailers, categories)
	if err != nil {
		return fmt.Errorf("add: %w", err)
	}

	slug := product.Slug(p.Name)
	if slug == "" {
		return fmt.Errorf("add: name %q has no letters or digits for a file name", p.Name)
	}

	path := filepath.Join(e.products, slug+".json")

	saved, err := product.Load(path)

	switch {
	case errors.Is(err, fs.ErrNotExist):
		// A new product: nothing is saved yet.
	case err != nil:
		return fmt.Errorf("add: %w", err)
	default:
		// A product that's already saved keeps its other shops' offers.
		p = saved.Merge(p)
	}

	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return fmt.Errorf("add: %w", err)
	}

	err = os.MkdirAll(e.products, 0o750)
	if err != nil {
		return fmt.Errorf("add: %w", err)
	}

	err = os.WriteFile(path, append(data, '\n'), 0o600)
	if err != nil {
		return fmt.Errorf("add: %w", err)
	}

	return printJSON(e.stdout, added{File: path, Commit: product.CommitMessage(slug, saved, p)})
}

// runExport prints every saved product as the site shows it.
func runExport(e env) error {
	retailers, err := product.LoadRetailers(e.retailers)
	if err != nil {
		return fmt.Errorf("export: %w", err)
	}

	categories, err := product.LoadCategories(e.categories)
	if err != nil {
		return fmt.Errorf("export: %w", err)
	}

	products, err := product.LoadAll(e.products, retailers, categories)
	if err != nil {
		return fmt.Errorf("export: %w", err)
	}

	page := site.Build(products, retailers)

	return printJSON(e.stdout, page)
}

// printJSON writes v to w as indented JSON.
func printJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")

	err := enc.Encode(v)
	if err != nil {
		return fmt.Errorf("print: %w", err)
	}

	return nil
}
