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
	"slices"
	"strings"
	"time"

	"github.com/angelinara/shop-pop/internal/fetch"
	"github.com/angelinara/shop-pop/internal/product"
	"github.com/angelinara/shop-pop/internal/search"
)

const usage = `usage:
  shop-pop fetch <url>
  shop-pop search <retailer> <query>`

// timeout stops a shop that never answers from hanging the skill.
const timeout = 30 * time.Second

// env is what the commands read from and write to, so tests can swap it.
type env struct {
	stdout    io.Writer
	stderr    io.Writer
	client    *http.Client
	retailers string // path to the whitelist
}

func main() {
	e := env{
		stdout:    os.Stdout,
		stderr:    os.Stderr,
		client:    http.DefaultClient,
		retailers: "data/retailers.json",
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
