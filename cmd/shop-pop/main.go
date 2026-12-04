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
	"time"

	"github.com/angelinara/shop-pop/internal/fetch"
)

const usage = "usage: shop-pop fetch <url>"

// timeout stops a shop that never answers from hanging the skill.
const timeout = 30 * time.Second

func main() {
	os.Exit(run(context.Background(), os.Args[1:], os.Stdout, os.Stderr, http.DefaultClient))
}

// run runs the command in args and returns the exit code.
func run(ctx context.Context, args []string, stdout, stderr io.Writer, client *http.Client) int {
	if len(args) == 2 && args[0] == "fetch" {
		err := runFetch(ctx, args[1], stdout, client)
		if err != nil {
			_, _ = fmt.Fprintln(stderr, "shop-pop:", err)

			return 1
		}

		return 0
	}

	_, _ = fmt.Fprintln(stderr, usage)

	return 1
}

func runFetch(ctx context.Context, url string, stdout io.Writer, client *http.Client) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	page, err := fetch.Get(ctx, client, url)
	if err != nil {
		return fmt.Errorf("fetch: %w", err)
	}

	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")

	err = enc.Encode(page)
	if err != nil {
		return fmt.Errorf("print page: %w", err)
	}

	return nil
}
