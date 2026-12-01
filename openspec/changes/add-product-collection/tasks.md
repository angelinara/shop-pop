## 1. Fetch test

- [ ] 1.1 Fetch one product page and one search page from each of Boots, Lookfantastic, ASOS and Cult Beauty with a plain Go HTTP request, and record for each whether it returns the page, schema.org `Product`/`Offer` JSON-LD, and product links in the search results
- [ ] 1.2 Write the results in the design's Open Questions, and pick search or the web-search fallback for each retailer
- [ ] 1.3 Save the fetched pages to `testdata/` for the helper tests

## 2. Data files

- [ ] 2.1 Add `data/retailers.json` with the four retailers (`id`, `name`, `domain`, `search`)
- [ ] 2.2 Add an `internal/product` package with the retailer and product types, loading the whitelist, and checking a product (known retailers, whole-pence prices, at least one offer, a `checked` date)
- [ ] 2.3 Test each check with a passing product and one failing case per rule

## 3. `shop-pop fetch`

- [ ] 3.1 Add an `internal/fetch` package that reads the JSON-LD `Product` and `Offer` from a page and returns name, size, price in pence, EAN and URL
- [ ] 3.2 Fail with a clear error when the page has no product data or no price
- [ ] 3.3 Test against the saved pages from 1.3, checking the exact values
- [ ] 3.4 Wire `fetch <url>` into `cmd/shop-pop`, printing the result as JSON

## 4. `shop-pop search`

- [ ] 4.1 Add an `internal/search` package that fills a retailer's `search` URL and returns up to five product links on its domain
- [ ] 4.2 Test against the saved search pages from 1.3
- [ ] 4.3 Wire `search <retailer> <query>` into `cmd/shop-pop`, failing on a retailer that isn't in the whitelist

## 5. `shop-pop add`

- [ ] 5.1 Make `add` read a product as JSON on stdin, check it, make the slug from the name, and write `data/products/<slug>.json`
- [ ] 5.2 Refuse to overwrite an existing product file
- [ ] 5.3 Test the slug, the overwrite refusal, and that a failing product writes nothing
- [ ] 5.4 Remove `internal/greet` and the placeholder output

## 6. `/shop-add` skill

- [ ] 6.1 Write `.claude/skills/shop-add/SKILL.md`: take a link, `fetch` it, `search` each other whitelisted retailer, judge which candidates are the same product and size (EAN first, then name and size), and `fetch` each match
- [ ] 6.2 Show me the matches with prices and how sure the skill is, and save only the ones I confirm, with `add`
- [ ] 6.3 Use a web search limited to a retailer's domain when 1.2 picked the fallback for it
- [ ] 6.4 Add one real product end to end and check its file

## 7. Site page

- [ ] 7.1 Add an Astro content collection that reads `../data/products/*.json` with the `glob()` loader and a schema matching the product file
- [ ] 7.2 Add a `cheapestOffer` function in `website/src/lib/` and test it with Vitest, including a tie and a single offer
- [ ] 7.3 Replace the placeholder `index.astro` with the product list: name, each offer's retailer, price in pounds, checked date and link, with the cheapest marked
- [ ] 7.4 Check `just lint`, `just test` and `just build` pass, and the page shows the product from 6.4
