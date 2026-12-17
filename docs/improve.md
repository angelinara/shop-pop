# Improve

Logged by /improve so it doesn't repeat itself, newest first. Entries start as proposed; a run marks them built or rejected and records the evidence.

Columns: date | commit found at | files | title - description | status | evidence | lessons

- 2026-12-15 | 16d44f5 | website/src/pages/index.astro | A category with a space shows no products - the tag's `href` is `#own shop only`, but `location.hash` comes back percent-encoded as `#own%20shop%20only`, so it never equals `#${product.dataset.category}` and the "Own shop only" filter hides everything; check: `node -e 'console.log(new URL("#own shop only","https://x/").hash)'` | built | Fixed in 0c6e014: `tagOf` puts hyphens in tags and `data-category`, so the hash needs no encoding | Lessons: none
