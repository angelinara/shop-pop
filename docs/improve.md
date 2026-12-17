# Improve

Logged by /improve so it doesn't repeat itself, newest first. Entries start as proposed; a run marks them built or rejected and records the evidence.

Columns: date | commit found at | files | title - description | status | evidence | lessons

- 2026-12-17 | 5da6d6a | internal/fetch/fetch.go | `fetch` follows redirects off the whitelist - `Download` uses a client that follows any redirect, so a whitelisted product page that redirects to another host is read and saved as a `fetched` offer from the whitelisted shop, with the original URL; check: `Download` never compares `resp.Request.URL.Host` with the host it asked for | built | `just test lint build` pass; new `TestGetRedirect` failed before the fix (redirect to another host read with no error) | Lessons: none
- 2026-12-15 | 16d44f5 | website/src/pages/index.astro | A category with a space shows no products - the tag's `href` is `#own shop only`, but `location.hash` comes back percent-encoded as `#own%20shop%20only`, so it never equals `#${product.dataset.category}` and the "Own shop only" filter hides everything; check: `node -e 'console.log(new URL("#own shop only","https://x/").hash)'` | built | 0c6e014 tags each category with `tagOf`, which turns spaces into hyphens, so the hash and `data-category` match | Lessons: none
