## Context

shop-pop is a Go binary (`cmd/shop-pop`) and a one-page Astro site (`website/`).
This change makes it a curated collection of products I like, each with its price at
the shops I trust.

The flow starts in a shop. I see a product, for example in Boots, take one or more
screenshots of its page, and give them to the `/shop-add` skill. The skill finds the
same product at each searchable shop on the whitelist, I confirm the matches, and the product is
saved. The site is static, so the collection is built into it.

```
/shop-add <screenshots of one product>
   ├─  Claude reads the screenshots          name, size, price, shop
   ├─▶ shop-pop search "<name>"              every searchable shop → candidate links
   ├─  Claude: same product and size?        judgment
   ├─▶ shop-pop fetch <candidate>            offer from JSON-LD: price, EAN, name
   ├─  I confirm the matches                 each verdict logged for distill
   └─▶ shop-pop add                          writes or updates data/products/<slug>.json
                                                    │
                          shop-pop export ◀─────────┘  what the page shows, cheapest marked
                                  └─▶ Astro build          static page
```

## Goals / Non-Goals

**Goals:**
- Add one product per run, from one or more screenshots of its page in any shop on
  the whitelist, with an offer from each searchable shop that sells it.
- Keep the input curated: only shops on the whitelist are accepted.
- Keep every offer's link, even when the shop gives nothing else.
- Show every product with its offers and the cheapest one marked, and say clearly
  when a price is missing.
- Keep the skill to reasoning, and put downloading, searching, reading JSON-LD and
  file writing in Go, with no code for any particular shop.
- Keep the site static, with no server and no database.

**Non-Goals:**
- Tags, discount codes, automatic price refresh, price history on the site, and
  services.
- Searching or fetching screenshot-only shops, or any shop off the whitelist.
- Delivery costs, member prices and price per ml. "Cheapest" means the lowest
  listed price, marked only when another price is higher; when the lowest is
  shared by every shop, those prices are just coloured.
- A way for anyone other than me to add products.

## Decisions

**1. Screenshots of one product are the only input.**
I give `/shop-add` one or more screenshots of one product's page, for example one
showing the price and one showing the sizes. Claude reads the name, size, price and
shop from them, asking me for anything it can't read. A screenshot works for any
shop, including ones that block automated requests, and needs no code to read.
That shop's offer is saved with `source: "screenshot"`.
- One product per run keeps the matches, the log and the commit about one product.
  Several products per run can come later if one at a time feels slow.
- *Alternative: a link.* The skill would have to download the page, which fails on
  shops that block requests, such as Boots.
- *Alternative: pasted page text.* It works for any shop, but it's long and messy,
  and a screenshot is quicker to take.

**2. One whitelist of every shop I accept, each searchable or screenshot-only.**
`data/retailers.json` lists every shop I accept. A shop with a `search` URL is
**searchable**: the helpers can reach it, so the skill searches and fetches it. A
shop without one is **screenshot-only**, such as Boots and Amazon, which block
automated requests, or Kylie Cosmetics, whose search page needs JavaScript to show
any products: its offers come only from my screenshots.
- A screenshot from a shop that isn't on the whitelist is rejected, and the skill
  asks me to add the shop first. This keeps the collection curated.
- Every offer's shop and the product's `foundAt` are IDs from the whitelist, so the
  same shop is always spelt the same way, and the site can show each shop's name.
- A shop becomes searchable only once `search` and `fetch` are shown to work on it.
- *Alternative: a whitelist of searchable shops only, with screenshots from any
  shop.* Simpler, but nothing limits the input, and shop names can drift.

**3. The Go helpers have no code for any particular shop.**
No helper matches a pattern that belongs to one shop, such as one shop's own JSON,
query parameters or link format. Helpers read only web standards: schema.org
JSON-LD, HTML links and plain HTTP. What a shop doesn't publish in those, the skill
leaves empty.

**4. `fetch` reads the JSON-LD and returns the offer.**
Most shops describe their products in schema.org JSON-LD, the standard they publish
for search engines, in `<script type="application/ld+json">` blocks. Because it's a
standard, Go can read it the same way for every shop. What the helpers avoid is
parsing each shop's own HTML. `fetch` downloads the page with a browser User-Agent,
finds the `Product` or `ProductGroup`, and returns a list with the size or shade the
URL points to:

```json
[
  {
    "name": "La Roche-Posay Cicaplast Balm B5 40ml",
    "ean": "3337875816809",
    "offer": { "retailer": "lookfantastic", "source": "fetched", "url": "...", "pricePence": 960 }
  }
]
```

- It reads only standard fields: `name`, `offers.price` in pence, and `gtin13`,
  `gtin12` or `gtin` as the EAN, on the product or in its offer. A field the JSON-LD
  doesn't have is left out, such as ASOS's price.
- A price is left out when it isn't in pounds, or when one size has several offers.
- The size is the one whose `offers.url` or `url` is the page's URL. When it can't
  tell, the list has every size, and the skill picks one.
- The retailer is the whitelist shop whose `domain`, or one of its `otherDomains`,
  is the URL's host. Any other host fails, and so does a redirect to it.
- It fails with "no product data on the page" when no block is a schema.org
  `Product` or `ProductGroup`, which is how a bot wall shows up.

The skill stays light: it judges whether it's the same product and size, and passes
the kept offers to `add` as they are.
- *Alternative: return the JSON-LD as written, for the skill to read.* It worked,
  but it put the same mapping in the skill on every run, where it can drift.
- *Alternative: JSON-LD plus the page's visible text.* Tried. It's 10 to 40KB per
  page for the skill to read, and still had no ASOS price, which only appears once
  the page's JavaScript runs.
- *Alternative: screenshots of other shops in a headless browser.* Tested. It read
  Lookfantastic and Space NK well, but ASOS answered "Access Denied", and it's heavy.

**5. `search` returns links from each shop's own search page.**
`search` fills a searchable shop's `search` URL from the whitelist with the query, downloads
the page with a browser User-Agent, and returns `{name, url}` candidates: the
links on the shop's domain whose text includes a word of the query. The skill decides which, if any, are the product.

**6. The link is what matters most.**
A `fetched` offer always has its link, from `search`. Its price is filled in when
the shop's JSON-LD gives one and left out when it doesn't, as on ASOS. An offer
with only a link still shows that the shop sells the product. I can fill in what's
missing later by giving `/shop-add` a screenshot of that shop's page, which updates
the offer.

**7. Git is the data store, with one JSON file per product.**
Products live in `data/products/<slug>.json` and the whitelist in
`data/retailers.json`, committed to the repo. The files hold only the current
state, and git holds the history: `git log -p` on a product file shows how its
prices changed. `data/` sits at the repo root because only the Go
helpers read it; the site gets `export`'s output.
- *Alternative: SQLite.* It would still need exporting to JSON for the static site,
  and its changes can't be read in a diff.
- *Alternative: one `products.json`.* Every addition would touch the same file.

```json
// data/retailers.json
[
  {
    "id": "lookfantastic",
    "name": "Lookfantastic",
    "domain": "www.lookfantastic.com",
    "search": "https://www.lookfantastic.com/search?q={query}"
  },
  {
    "id": "boots",
    "name": "Boots",
    "domain": "www.boots.com"
  }
]
```

```json
// data/products/la-roche-posay-cicaplast-balm-b5-40ml.json
{
  "name": "La Roche-Posay Cicaplast Balm B5 40ml",
  "ean": "3337875816809",
  "foundAt": "boots",
  "offers": [
    { "retailer": "boots", "source": "screenshot", "pricePence": 1100, "checked": "2026-12-01" },
    { "retailer": "lookfantastic", "source": "fetched", "url": "https://www.lookfantastic.com/p/...", "pricePence": 1100, "checked": "2026-12-01" },
    { "retailer": "asos", "source": "fetched", "url": "https://www.asos.com/.../prd/...", "checked": "2026-12-01" }
  ]
}
```

- Every offer's retailer, and `foundAt`, must be on the whitelist.
- A `fetched` offer's retailer must be searchable, and the offer must have a `url`.
  A `screenshot` offer can be from any shop on the whitelist, and its `url` is
  optional.
- `pricePence` is optional. When it's there, it's a positive whole number of pence,
  so comparisons never hit floating-point rounding.
- `ean` is optional.
- `differs` is optional. It marks an offer as an alternative: a similar product, not
  the same one. It says what's different, like `"2026 model, Graphite"`.
- There's at most one offer per shop.

**8. The helpers print JSON, and `add` writes or updates.**
Each command prints one JSON result to stdout, and errors to stderr with a non-zero
exit code, so the skill can chain them. `add` reads a product as JSON on stdin,
checks it, makes the slug from the name, and writes the file. If the file exists,
each offer it's given replaces the saved offer for that shop, and the other offers
stay. This is how missing fields get filled in and prices refreshed.

**9. One commit per product, with a message `add` suggests.**
`add` prints the commit message, because it knows the old and new prices. The skill
shows it to me, and I commit. Messages are plain ASCII:

```
data: add la-roche-posay-cicaplast-balm-b5-40ml

data: update la-roche-posay-cicaplast-balm-b5-40ml

lookfantastic 11.00 -> 9.60
asos none -> 10.00
```

When only the `checked` dates moved, the message is `data: recheck <slug>`, so
price changes stand out.

**10. The skill logs every match verdict, so it can learn.**
The skill logs each match I confirm, reject or keep as an alternative in `docs/shop-add.md`, declared as
`metadata.verdict-log` in its `SKILL.md`. When I reject a match, it asks for a short
reason, because `distill` ignores rejections without one. `distill` turns the
rejections into lessons in `.claude/skills/shop-add/memory.md`, which the skill
reads at the start of each run. The skill never edits `memory.md` itself.

```
Columns: date | product | retailer | candidate | confidence | status | reason

- 2026-12-03 | la-roche-posay-cicaplast-balm-b5-40ml | johnlewis | https://... | likely | rejected | 100ml, not 40ml
```

**11. Go decides what the site shows, and Astro only lays it out.**
`export` reads and checks every saved product, and prints the list the page shows, as
JSON. `just` runs it before each build into `website/products.json`, which isn't
committed, so it can't go out of date. The page loops over it, with no logic of its
own.

```json
[
  {
    "name": "La Roche-Posay Cicaplast Balm B5 40ml",
    "price": "£9.60",
    "note": "",
    "offers": [
      { "shop": "Boots", "price": "£11.00", "lowest": false, "cheapest": false, "note": "From your screenshot", "url": "", "checked": "2026-12-14" },
      { "shop": "Lookfantastic", "price": "£9.60", "lowest": true, "cheapest": true, "note": "", "url": "https://...", "checked": "2026-12-14" }
    ]
  }
]
```

- The cheapest is the lowest price, and a tie marks every offer at that price. Offers
  with no price are skipped, and so are alternatives, which aren't the same product.
- The page has to work for hundreds of products. Each is one small tile with its name
  and lowest price, and clicking it opens every offer. A search box and a tag for each
  category, run in the browser, narrow the tiles, and it shows 30 at a time.
- It has one look, with no dark mode, over plain cream. A button swaps the drawing at the
  top between a café table from above and a kitchen windowsill, and it remembers which;
  nothing in it moves. The colours are dusty pink and warm brown, like a café menu.
- With fewer than two prices to compare, nothing is marked cheapest, and the product's
  note is "Alternative products" if it has an alternative.
- Each offer shows the date it was checked day first, as the UK writes it, like
  "Checked 16-12-2026". The files keep `checked` as `2026-12-16`.
- An offer with no price says "Price not listed", a `screenshot` offer is noted "From
  your screenshot", and an alternative is noted "Alternative:" with its `differs`.
- It fails, naming the file, when a product file is broken.
- *Alternative: Astro reads `data/products/` itself.* Tried. It listed every field a
  second time and needed the cheapest-offer code in TypeScript.
- *Alternative: Go writes the HTML, with no Astro.* Simpler tools, but the layout and
  styling are easier in Astro.

**12. Each product has one category, from a fixed list.**
With hundreds of products, I'll often want to browse a type, such as Makeup, rather than
search by name. `data/categories.json` lists the categories, like the whitelist does
for shops, so one category never ends up spelt two ways. The skill suggests one and I
confirm it. To use a new category, I add it to the list first.
- *Alternative: several tags per product.* More flexible, but more to keep tidy, and
  one category is enough to browse by.

**13. Go uses the standard library plus `golang.org/x/net/html`.**
`x/net/html` reads HTML reliably to find the JSON-LD blocks and the search links.
Tests run against saved pages in `testdata/`, so they never touch the network.

## Risks / Trade-offs

- **A shop's JSON-LD has no price or EAN.** → The field stays empty and the offer
  keeps its link. I can add it later from a screenshot. Without EANs, matching
  relies on name and size, so I confirm every match.
- **A page lists several sizes or shades.** → Lookfantastic, Cult Beauty and Space
  NK put every variant in one page. `fetch` picks the one the URL points to. When
  it can't, it returns them all, and the skill picks one or asks me.
- **A shop blocks the helpers.** → `fetch` fails clearly, and the offer keeps its
  link from `search`. A shop whose search page is blocked becomes screenshot-only.
- **A shop changes its pages.** → No helper depends on one shop's layout, only on
  standards, so changes are much less likely to break anything.
- **A wrong match.** → I confirm every match before it's saved, and rejections teach
  the skill through `distill`.
- **Prices go stale.** → Each offer shows its `checked` date. Running `/shop-add`
  again updates the offers.

## Open Questions

- Should an out-of-stock offer be saved with a flag, or left out? This change leaves
  it out.

## Research: what each shop gives (2026-12-01 to 2026-12-07)

A plain Go request with a browser User-Agent, on a product page and a search page:

| Shop | Product page | JSON-LD fields | Search page |
|---|---|---|---|
| Lookfantastic | ✅ | `ProductGroup`: name, price per size. Every size carries the group's name. No EAN. | ✅ product links |
| Cult Beauty | ✅ | same as Lookfantastic, same product numbers | ✅ product links |
| ASOS | ✅ browser User-Agent only | `Product`: name with size. No price, no EAN. | ✅ browser User-Agent only |
| John Lewis | ✅ browser User-Agent only | `Product`: name with size, price, and a barcode as `gtin12` | ✅ browser User-Agent only |
| Space NK | ✅ | `ProductGroup`: one variant per shade, each with its own URL, price and `gtin13` | ✅ product links |
| Selfridges | ✅ | `ProductGroup`: name without the brand, price and size per variant. No EAN. | ✅ product links; the link text has no brand, so search with the full product name |
| Kylie Cosmetics | ✅ | `ProductGroup`: name, price in £ | ❌ the page loads, but its products are added by JavaScript, so it has no product links |
| Boots | ❌ bot wall | none | ❌ |

Boots, Amazon and Kylie Cosmetics are on the whitelist as screenshot-only shops.
