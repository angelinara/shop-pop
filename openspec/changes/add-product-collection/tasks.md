## 1. Research

- [x] 1.1 Test which shops a plain Go request can read, on a product page and a search page each, and record what their JSON-LD gives in the design's Research section
- [x] 1.2 Save a product page and a search page from each searchable shop, and Boots' bot wall, to `testdata/`, with the shops' page keys redacted

## 2. Data

- [x] 2.1 Add `data/retailers.json` with the shops 1.1 showed Go can reach (`id`, `name`, `domain`, `search`)
- [x] 2.2 Add an `internal/product` package with the retailer and product types, loading the whitelist, and checking a product, with a test per check
- [x] 2.3 Update the checks to the design: `source` is `screenshot` or `fetched`, a `fetched` offer needs a `url` and a whitelisted retailer, and `pricePence` is optional but positive when present; test each change
- [x] 2.4 Make the whitelist test load a small file of its own, so adding a shop doesn't break it
- [x] 2.5 Add Boots and Amazon to `data/retailers.json` as screenshot-only shops, with no `search`
- [x] 2.6 Update the checks: every offer's retailer and the product's `foundAt` are on the whitelist, and a `fetched` offer's retailer is searchable; test each
- [x] 2.7 Add Selfridges as a searchable shop, with its search and product pages in `testdata/` and a test each, and Kylie Cosmetics as screenshot-only

## 3. `shop-pop fetch`

- [x] 3.1 Add an `internal/fetch` package that downloads a page with a browser User-Agent and returns only its JSON-LD blocks, failing when none is a `Product` or `ProductGroup`, tested against the saved pages
- [x] 3.2 Wire `fetch <url>` into `cmd/shop-pop`, printing `{url, jsonld}` as JSON, with errors on stderr and a non-zero exit
- [x] 3.3 Make `fetch` read the standard JSON-LD fields (`name`, `offers.price`, `gtin13`, `gtin12`, `gtin`), and print a list of `{name, ean, offer}` with the size the URL points to, or every size when it can't tell, with no code for any particular shop; test it against each saved product page

## 4. `shop-pop search`

- [x] 4.1 Add an `internal/search` package that fills a shop's `search` URL, downloads the page, and returns up to ten `{name, url}` links on the shop's domain whose link text shares words with the query, best overlap first
- [x] 4.2 Test against the saved search pages that the known product link is among the results
- [x] 4.3 Wire `search <retailer> <query>` into `cmd/shop-pop`, failing on a shop that isn't searchable

## 5. `shop-pop add`

- [x] 5.1 Make `add` read a product as JSON on stdin, check it, make the slug from the name, and write `data/products/<slug>.json`
- [x] 5.2 When the file exists, replace the saved offer for each shop given and keep the other shops' offers
- [x] 5.3 Print the suggested commit message: `data: add`, `data: update` with one `shop old -> new` line per changed price, or `data: recheck`
- [x] 5.4 Test a new product, an update, a recheck, and that a failing product writes nothing
- [x] 5.5 Remove `internal/greet` and the placeholder output

## 6. `/shop-add` skill

- [x] 6.1 Write `.claude/skills/shop-add/SKILL.md`: take one or more screenshots of one product from a shop on the whitelist (rejecting any other shop and asking me to add it first) and read the name, size, price and shop from them as a `screenshot` offer, asking for anything it can't read
- [x] 6.2 `search` each searchable shop, judge which candidates are the same product and size, and `fetch` each match, keeping its link and whichever JSON-LD fields it has for the variant the URL points to
- [x] 6.3 Show me the matches with how sure the skill is, save the ones I confirm with `add`, and show the commit message `add` suggests
- [x] 6.4 Update the skill to use `fetch`'s offer as it is: judge the match, and pass the kept offers to `add` without building them itself
- [x] 6.5 Add `docs/shop-add.md` with its header and columns, declare it as `metadata.verdict-log`, log one line per proposed match, and ask me for a reason when I reject one
- [x] 6.6 Read `.claude/skills/shop-add/memory.md` at the start of each run, if it exists
- [x] 6.7 Let an offer have an optional `differs`, so a similar product can be kept as an alternative, and have the skill offer it
- [x] 6.8 Add one real product end to end, rejecting at least one match, and check its file and log lines

## 7. Site

- [x] 7.1 Add `shop-pop export`: read and check every product in `data/products/`, failing on a broken file, and print what the page shows as JSON, with each shop's name, price text, notes and link
- [x] 7.2 Mark the cheapest offer in `export`, and test it, including a tie, a single offer, and offers with no price and alternatives, which it skips; have `just` write `website/products.json` before the site is linted, built or run
- [x] 7.3 Replace the placeholder `index.astro` with the collection from `website/products.json`, laid out for hundreds of products: a tile for each product with its name and lowest price, a search box, category tags, and a pop-up with every offer's shop, price, note, checked date and link, the cheapest marked
- [x] 7.4 Check `just lint`, `just test` and `just build` pass, and the page shows the product from 6.8

## 8. Categories

- [ ] 8.1 Add `data/categories.json`, the list of categories a product can have, so each is always spelt the same way, including "Own shop only" for a brand's product only its own shop sells, like the Next rucksack and the Papier diary
- [ ] 8.2 Give a product a `category` that must be on the list, checked by `add` and `export`, and set the Kindle's; test each
- [ ] 8.3 Have the skill suggest a category from the list, for me to confirm before it saves
- [ ] 8.4 Print each product's category in `export`, and have the page use it for its tags, where every product is in Other until then
