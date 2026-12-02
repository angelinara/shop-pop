## 1. Fetch test

- [x] 1.1 Fetch one product page and one search page from each of Boots, Lookfantastic, ASOS and Cult Beauty with a plain Go HTTP request, and record for each whether it returns the page, schema.org `Product`/`Offer` JSON-LD, and product links in the search results
- [x] 1.2 Write the results in the design's Open Questions, and pick search or the web-search fallback for each retailer
- [x] 1.3 Save the fetched pages to `testdata/` for the helper tests

## 2. Data files

- [x] 2.1 Add `data/retailers.json` with the retailers 1.1 showed Go can reach (`id`, `name`, `domain`, `search`)
- [ ] 2.2 Add an `internal/product` package with the retailer and product types, loading the whitelist, and checking a product (each offer's `source` is `fetched` or `pasted`, a `fetched` offer's retailer is on the whitelist, whole-pence prices, at least one offer, a `checked` date)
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
- [ ] 5.2 When the product file already exists, replace the saved offer for each retailer given and keep the other retailers' offers
- [ ] 5.3 Test the slug, a new product, an update that replaces one retailer's offer and keeps another's, and that a failing product writes nothing
- [ ] 5.4 Print the suggested commit message after writing (`data: add`, `data: update` with one `retailer old -> new` line per changed price, or `data: recheck`), and test all three
- [ ] 5.5 Remove `internal/greet` and the placeholder output

## 6. `/shop-add` skill

- [ ] 6.1 Write `.claude/skills/shop-add/SKILL.md`: take a link and `fetch` it, or take text pasted from any shop's page and read the name, size, price and shop from it as a `pasted` offer (asking for anything missing), then `search` each whitelisted retailer, judge which candidates are the same product and size (EAN first, then name and size), and `fetch` each match
- [ ] 6.2 Show me the matches with prices and how sure the skill is (or say no whitelisted retailer has it, and save the pasted offer alone), save only the ones I confirm with `add`, and show the commit message `add` suggests, one product per commit
- [ ] 6.3 Use a web search limited to a retailer's domain when 1.2 picked the fallback for it
- [ ] 6.4 Add `docs/shop-add.md` with its header and columns, and declare it as `metadata.verdict-log` in the skill's front matter
- [ ] 6.5 Log one line per proposed match, accepted or rejected, and ask me for a short reason when I reject one
- [ ] 6.6 Read `.claude/skills/shop-add/memory.md` at the start of each run, if it exists
- [ ] 6.7 Add one real product end to end, rejecting at least one match, and check its product file and log lines

## 7. Site page

- [ ] 7.1 Add an Astro content collection that reads `../data/products/*.json` with the `glob()` loader and a schema matching the product file
- [ ] 7.2 Add a `cheapestOffer` function in `website/src/lib/` and test it with Vitest, including a tie and a single offer
- [ ] 7.3 Replace the placeholder `index.astro` with the product list: name, each offer's retailer, price in pounds, checked date and link, with the cheapest marked, `pasted` offers marked "not checked", and "no price comparison available" on a product with no `fetched` offers
- [ ] 7.4 Check `just lint`, `just test` and `just build` pass, and the page shows the product from 6.7
