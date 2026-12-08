// Command shop-pop holds the helpers the /shop-add skill runs. Each prints JSON on
// stdout, and errors on stderr with a non-zero exit.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/angelinara/shop-pop/internal/fetch"
	"github.com/angelinara/shop-pop/internal/product"
	"github.com/angelinara/shop-pop/internal/search"
)

const usage = `usage:
  shop-pop fetch <url>
  shop-pop search <retailer> <query>
  shop-pop add < product.json`

// timeout stops a shop that never answers from hanging the skill.
const timeout = 30 * time.Second

// env is what the commands read from and write to, so tests can swap it.
type env struct {
	stdin     io.Reader
	stdout    io.Writer
	stderr    io.Writer
	client    *http.Client
	retailers string // path to the whitelist
	products  string // folder of product files
}

func main() {
	e := env{
		stdin:     os.Stdin,
		stdout:    os.Stdout,
		stderr:    os.Stderr,
		client:    http.DefaultClient,
		retailers: "data/retailers.json",
		products:  "data/products",
	}

	os.Exit(run(context.Background(), os.Args[1:], e))
}

// run runs the command in args and returns the exit code.
func run(ctx context.Context, args []string, e env) int {
	var err error

	switch {
	case len(args) == 2 && args[0] == "fetch":
		err = runFetch(ctx, e, args[1])
	case len(args) >= 3 && args[0] == "search":
		// The query may be quoted or not: search lookfantastic cicaplast baume b5
		err = runSearch(ctx, e, args[1], strings.Join(args[2:], " "))
	case len(args) == 1 && args[0] == "add":
		err = runAdd(e)
	default:
		_, _ = fmt.Fprintln(e.stderr, usage)

		return 1
	}

	if err != nil {
		_, _ = fmt.Fprintln(e.stderr, "shop-pop:", err)

		return 1
	}

	return 0
}

func runFetch(ctx context.Context, e env, url string) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	page, err := fetch.Get(ctx, e.client, url)
	if err != nil {
		return fmt.Errorf("fetch: %w", err)
	}

	return printJSON(e.stdout, page)
}

func runSearch(ctx context.Context, e env, retailer, query string) error {
	retailers, err := product.LoadRetailers(e.retailers)
	if err != nil {
		return fmt.Errorf("search: %w", err)
	}

	i := slices.IndexFunc(retailers, func(r product.Retailer) bool { return r.ID == retailer })
	if i < 0 {
		return fmt.Errorf("search: retailer %q is not on the whitelist", retailer)
	}

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	results, err := search.Find(ctx, e.client, retailers[i], query)
	if err != nil {
		return fmt.Errorf("search: %w", err)
	}

	return printJSON(e.stdout, results)
}

// added is what add prints.
type added struct {
	File string `json:"file"`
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

	retailers, err := product.LoadRetailers(e.retailers)
	if err != nil {
		return fmt.Errorf("add: %w", err)
	}

	err = p.Check(retailers)
	if err != nil {
		return fmt.Errorf("add: %w", err)
	}

	slug := product.Slug(p.Name)
	if slug == "" {
		return fmt.Errorf("add: name %q has no letters or digits for a file name", p.Name)
	}

	path := filepath.Join(e.products, slug+".json")

	// Updating a product that's already saved comes in task 5.2.
	_, err = os.Stat(path)
	if err == nil {
		return fmt.Errorf("add: %s already exists", path)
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

	return printJSON(e.stdout, added{File: path})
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
