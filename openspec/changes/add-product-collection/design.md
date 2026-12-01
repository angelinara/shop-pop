## Context

shop-pop is a scaffold: a placeholder Go binary (`cmd/shop-pop`), a placeholder
package (`internal/greet`) and a one-page Astro site (`website/`). This change makes
it a curated collection of products I like, each priced at the retailers I trust.

The flow starts in a shop. I see a product in Boots, find it on boots.com, and give
its link to the `/shop-add` skill. The skill finds the same product at the other
whitelisted retailers, I confirm the matches, and the product is saved. The site is
static, so the collection is built into it.

```
/shop-add <url>
   ├─▶ shop-pop fetch <url>                  name, size, price, EAN
   ├─▶ shop-pop search <retailer> "<name>"   per whitelisted retailer → links
   ├─  Claude: same product and size?        judgment
   ├─▶ shop-pop fetch <candidate>            price per match
   ├─  I confirm the matches
   └─▶ shop-pop add                          writes data/products/<slug>.json
                                                    │
                          Astro build ◀─────────────┘  static page, cheapest marked
```

## Goals / Non-Goals

**Goals:**
- Add a product from one link, with offers from the other whitelisted retailers.
- Show every product with its offers and the cheapest one marked.
- Keep the skill to reasoning, and put fetching, searching and file writing in Go.
- Keep the site static, with no server and no database.

**Non-Goals:**
- Tags, discount codes, automatic price refresh, price history and services.
- Retailers outside the whitelist.
- Delivery costs, member prices and price per ml. "Cheapest" means the lowest
  listed price.
- A way for anyone other than me to add products.

## Decisions

**1. One JSON file per product, committed to the repo.**
Products live in `data/products/<slug>.json` and the whitelist in
`data/retailers.json`. Astro reads them at build time, and git keeps the history.
- *Alternative: SQLite.* It would still need an export to JSON for the static site,
  and its changes can't be read in a diff.
- *Alternative: one `products.json`.* Every addition would touch the same file. One
  file per product keeps diffs small.

`data/` sits at the repo root, not in `website/`, because both the Go helpers and
the site use it.

**2. The file shapes.**

```json
// data/retailers.json
[
  {
    "id": "lookfantastic",
    "name": "Lookfantastic",
    "domain": "www.lookfantastic.com",
    "search": "https://www.lookfantastic.com/search?q={query}"
  }
]
```

```json
// data/products/la-roche-posay-cicaplast-baume-b5-40ml.json
{
  "name": "La Roche-Posay Cicaplast Baume B5 40ml",
  "ean": "3337875518567",
  "foundAt": "boots",
  "offers": [
    {
      "retailer": "boots",
      "url": "https://www.boots.com/...",
      "pricePence": 1100,
      "checked": "2026-12-01"
    }
  ]
}
```

- Prices are whole pence, so comparing them never hits floating-point rounding.
  The site formats them as pounds.
- `ean` is optional, because not every page gives one.
- Every `retailer` and `foundAt` must be an `id` in the whitelist, and `add` checks
  this.
- The slug comes from the product name, and `add` refuses to overwrite an existing
  file.

**3. The helpers print JSON and the skill reasons over it.**
Each command writes one JSON result to stdout and errors to stderr with a non-zero
exit code. Then the skill can chain commands without parsing prose.
- `fetch <url>` prints `{name, size, pricePence, ean, url}`.
- `search <retailer> <query>` prints up to five `{name, url}` candidates.
- `add` reads a product as JSON on stdin, checks it, and writes the file.

Matching is the skill's job. A shared EAN is strong evidence of a match. Without
one, Claude compares the name and size and says how sure it is, and I confirm every
match before `add` runs.

**4. `fetch` reads the page's structured product data.**
Most retailer pages include schema.org `Product` and `Offer` data in a
`<script type="application/ld+json">` block. `fetch` reads that block instead of
the visible HTML, which changes far more often.
- *Alternative: parse the visible HTML per retailer.* It's brittle and needs code
  for each retailer.
- *Alternative: a headless browser.* It's heavy, and it's only worth it if the
  plain requests fail (see Risks).

**5. `search` uses each retailer's own search page.**
`search` fills the whitelist's `search` URL with the query, fetches the page, and
returns links on the retailer's domain that look like product pages. If a
retailer's search page only renders with JavaScript, the skill falls back to a web
search limited to that retailer's domain, then runs `fetch` on the results.

**6. "Cheapest" is worked out at build time in a tested TypeScript function.**
A function in `website/src/lib/` picks the offer with the lowest `pricePence`, and
Vitest tests it. The page shows each offer's `checked` date, so it's clear how old
a price is.

**7. The Go code uses the standard library plus `golang.org/x/net/html`.**
`net/http` handles requests and `x/net/html` finds the JSON-LD blocks and the
search links. Tests run against saved pages in `testdata/`, so they never touch the
network.

## Risks / Trade-offs

- **Retailers block plain HTTP requests or render pages with JavaScript.** → The
  first task fetches a product page and a search page from each of the four
  retailers before anything else is built. The results decide whether the
  structured data approach and the web-search fallback are enough.
- **A product page has no structured data, or lists several sizes.** → `fetch`
  fails clearly, naming what is missing. The skill tells me and leaves that offer
  out, rather than guessing.
- **Prices go stale.** → Each offer shows its `checked` date. Re-running the skill
  or a later refresh command fixes it, and refreshing is out of scope here.
- **Sale prices and RRPs.** → `fetch` records the price the page offers now, not
  the RRP.
- **A wrong match.** → I confirm every match before it is saved.

## Open Questions

- Do all four retailers return their structured product data to a plain request?
  The first task answers this.
- Should an out-of-stock offer be saved with a flag, or left out? This change
  leaves it out.
