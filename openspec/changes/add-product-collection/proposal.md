## Why

Seeing a product in a shop such as Boots is often what makes me want it, but the
same product is usually cheaper at an online retailer such as Lookfantastic, ASOS
or Cult Beauty. I want a curated collection of the products I like, where each
product shows its price at every retailer I trust, so I can buy from the cheapest
one. Today shop-pop is an empty scaffold.

## What Changes

- Add a retailer whitelist, `data/retailers.json`, holding only the shops the Go
  helpers can reach (Lookfantastic, Cult Beauty and ASOS to start) and how to
  search each one.
- Add one JSON file per product in `data/products/`, holding the product, the
  retailer where I found it, and an offer (retailer, link, price, date checked) for
  each retailer that sells it.
- Turn the `shop-pop` Go binary into three helper commands for the skill:
  `fetch <url>` reads a product page, `search <retailer> <query>` lists candidate
  links on a retailer, and `add` checks a product and writes its file, or updates
  the prices in an existing one.
- Add a `/shop-add` Claude Code skill. Given a product link, or text pasted from
  any shop's page (including shops such as Boots or Amazon that block automated
  requests), it runs the helpers,
  judges which search results are the same product and size, asks me to confirm,
  and saves the product. Running it again on a saved product updates its prices,
  and git keeps the earlier ones.
- Log every match I confirm or reject, with my reason for each rejection, in
  `docs/shop-add.md`. My `distill` skill can turn that log into lessons the skill
  reads on its next runs, so its matching improves over time. The skill does the reasoning and the Go helpers do the
  work.
- Replace the placeholder site page with a list of the products, each showing its
  offers with the cheapest one marked and a link to buy from each retailer. The
  data is built into the static site.
- Remove the `internal/greet` placeholder package.

Not in this change: tags, discount codes, automatic price refresh, price history,
and services.

## Capabilities

### New Capabilities

None. This change sets `skip_specs` and adds no spec. The data files, the helper
commands, the skill and the site page are set out in the design and tasks.

### Modified Capabilities

None.

## Impact

- New files: `data/retailers.json`, `data/products/*.json`,
  `.claude/skills/shop-add/SKILL.md`, the verdict log `docs/shop-add.md`, and Go packages under `internal/` for
  fetching, searching and the product files.
- Changed files: `cmd/shop-pop/main.go` (subcommands), `website/src/pages/index.astro`
  (product list), and a new Astro content collection that reads `data/products/`.
- Removed: `internal/greet`.
- External: the helpers make plain HTTP requests to the whitelisted retailers'
  websites. No new services or accounts.
