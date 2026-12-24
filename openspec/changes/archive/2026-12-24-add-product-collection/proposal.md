## Why

Seeing a product in a shop such as Boots is often what makes me want it, but the
same product is usually cheaper online, at Lookfantastic, Cult Beauty and the like.
I want a curated collection of the products I like, where each product shows where
else it's sold and at what price, so I can buy from the cheapest shop. Today
shop-pop is an empty scaffold.

## What Changes

- Add a `/shop-add` Claude Code skill. I give it one or more screenshots of one
  product's page from any shop on the whitelist, including shops such as Boots or
  Amazon that block automated requests. It reads the product from the screenshots, finds the same product at each
  searchable shop, asks me to confirm the matches, and saves the product. The
  skill does the reasoning and the Go helpers do the work.
- Add a whitelist of every shop I accept, `data/retailers.json`, so the input stays
  curated. Searchable shops, which the helpers search and fetch: Lookfantastic,
  Cult Beauty, ASOS, John Lewis, Space NK and Selfridges. Screenshot-only shops,
  which block automated requests or need JavaScript to show search results: Boots,
  Amazon and Kylie Cosmetics.
- Turn the `shop-pop` Go binary into three helpers for the skill:
  - `search [--except <retailer>] <query>` lists candidate product links on every
    searchable shop.
  - `fetch <url>` reads a product page's schema.org JSON-LD and returns its name,
    EAN and offer, ready for `add`, or every size's if it can't tell which.
  - `add` checks a product and writes its file, or updates an existing one.
- Add a fourth, `export`, for the site: it prints what the page shows as JSON, with the
  cheapest offer marked.
- Store one JSON file per product in `data/products/`, committed to git. Git is the
  data store and keeps every earlier price.
- From each searchable shop, always keep the link, plus whatever its JSON-LD gives,
  such as the price. A missing field is left empty, and I can fill it in later with
  a screenshot of that shop's page.
- Log every match I confirm or reject in `docs/shop-add.md`, so my `distill` skill
  can turn my reasons into lessons that improve the skill's matching.
- Replace the placeholder site page with the collection: each product, its offers
  with the cheapest marked, and a link to each shop. The data is built into the
  static site.
- Remove the `internal/greet` placeholder package.

Not in this change: tags, discount codes, automatic price refresh, price history on
the site, services, and code written for any one shop.

## Capabilities

### New Capabilities

None. This change sets `skip_specs` and adds no spec. The skill, helpers, data
files and site page are set out in the design and tasks.

### Modified Capabilities

None.

## Impact

- New: `.claude/skills/shop-add/SKILL.md`, `data/retailers.json`,
  `data/products/*.json`, `docs/shop-add.md`, and the Go packages
  `internal/product`, `internal/fetch` and `internal/search`.
- Changed: `cmd/shop-pop/main.go` (subcommands) and `website/src/pages/index.astro`
  (the collection), which shows what `export` prints.
- Removed: `internal/greet`.
- Dependencies: `golang.org/x/net/html`, to find JSON-LD and links in HTML.
- External: the helpers make plain HTTP requests to the searchable shops'
  websites, with a browser User-Agent. No accounts or other services.
