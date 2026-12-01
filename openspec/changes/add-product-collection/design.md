## Context

shop-pop is a scaffold: a placeholder Go binary (`cmd/shop-pop`), a placeholder
package (`internal/greet`) and a one-page Astro site (`website/`). This change makes
it a curated collection of products I like, each priced at the retailers I trust.

The flow starts in a shop. I see a product, for example in Boots, and give the
`/shop-add` skill either a link to it or a block of text about it. The text can come
from any shop, even one that blocks automated requests (Boots, Amazon): I select
the whole page with Cmd+A, copy it with Cmd+C, and paste it. The skill finds the same
product at the whitelisted retailers, I confirm the matches, and the product is
saved. The site is static, so the collection is built into it.

```
/shop-add <url or text>
   ├─▶ shop-pop fetch <url>                  link: name, size, price, EAN
   ├─  Claude reads the text                 text: name, size, price, retailer
   ├─▶ shop-pop search <retailer> "<name>"   per whitelisted retailer → links
   ├─  Claude: same product and size?        judgment
   ├─▶ shop-pop fetch <candidate>            price per match
   ├─  I confirm the matches
   └─▶ shop-pop add                          writes or updates data/products/<slug>.json
                                                    │
                          Astro build ◀─────────────┘  static page, cheapest marked
```

## Goals / Non-Goals

**Goals:**
- Add a product from one link or one block of pasted text, from any shop, with
  offers from the whitelisted retailers.
- Show every product with its offers and the cheapest one marked, and say clearly
  when a price can't be checked or a product can't be compared.
- Keep the skill to reasoning, and put fetching, searching and file writing in Go.
- Keep the site static, with no server and no database.

**Non-Goals:**
- Tags, discount codes, automatic price refresh, price history and services.
- Searching, fetching or refreshing shops outside the whitelist.
- Delivery costs, member prices and price per ml. "Cheapest" means the lowest
  listed price.
- A way for anyone other than me to add products.

## Decisions

**1. Git is the data store, with one JSON file per product.**
Products live in `data/products/<slug>.json` and the whitelist in
`data/retailers.json`, committed to the repo. There is no database and no other
store. The files hold only the current state, and git holds the history: every
earlier price is in a past commit, and `git log -p` on a product file shows how
its prices changed. Astro reads the files at build time.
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
      "source": "pasted",
      "url": "https://www.boots.com/...",
      "pricePence": 1100,
      "checked": "2026-12-01"
    },
    {
      "retailer": "lookfantastic",
      "source": "fetched",
      "url": "https://www.lookfantastic.com/p/...",
      "pricePence": 960,
      "checked": "2026-12-01"
    }
  ]
}
```

- The whitelist holds only shops the Go helpers can reach. The fetch test (task
  1.1) found three: Lookfantastic, Cult Beauty and ASOS. Boots blocks automated
  requests, so it's not on the whitelist. A shop is added only once `fetch` and
  `search` are shown to work on it.
- Each offer has a `source`. `fetched` means `fetch` read the price, and the
  retailer must be an `id` in the whitelist. `pasted` means the price came from my
  text, and the retailer can be any shop. `add` checks both rules.
- `foundAt` can be any shop.
- Prices are whole pence, so comparing them never hits floating-point rounding.
  The site formats them as pounds.
- `ean` is optional, because not every page gives one.
- The slug comes from the product name. If that file already exists, `add`
  updates it: each offer it was given replaces the saved offer for the same
  retailer, and offers for other retailers stay as they are. This is how prices
  get refreshed, and git keeps every earlier price.

**3. The helpers print JSON and the skill reasons over it.**
Each command writes one JSON result to stdout and errors to stderr with a non-zero
exit code. Then the skill can chain commands without parsing prose.
- `fetch <url>` prints `{name, size, pricePence, ean, url}`.
- `search <retailer> <query>` prints up to five `{name, url}` candidates.
- `add` reads a product as JSON on stdin, checks it, and writes the file, or
  updates the existing one (see Decision 2).

Reading a block of text is also the skill's job, with no Go helper. Claude picks out
the name, size, price and shop, and asks me for anything missing. That shop's offer
is saved with `source: "pasted"`, with the link if I gave one. This is how a shop
outside the whitelist, such as Boots or Amazon, gets an offer.

When no whitelisted retailer sells the product, the skill says so and still saves
it, with only the pasted offer.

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
a price is. It also marks a `pasted` offer as "from your paste, not checked", and a
product with no `fetched` offers as "no price comparison available".

**7. One commit per product added or updated, with a readable message.**
Git history is only as useful as the commits, so each product change gets its own
commit, with a message that says what changed. `add` prints the suggested message,
because it already knows the old and new prices. The skill shows it to me, and I
commit.

```
data: add la-roche-posay-cicaplast-baume-b5-40ml

data: update la-roche-posay-cicaplast-baume-b5-40ml

lookfantastic 9.60 -> 8.95
asos 10.50 -> 10.00
```

- The subject names the product. The body has one line per offer whose price
  changed, so `git log --grep lookfantastic` finds every price change at that
  retailer.
- The message is ASCII only (`->` and no `£`), to match my commit rules.
- When no price changed and only the `checked` dates moved, the message is
  `data: recheck <slug>`, so price changes stand out from rechecks.
- *Alternative: one commit for several products.* Fewer commits, but the history
  can no longer say which product changed when.

**8. The skill logs every match verdict so it can learn.**
Each match I confirm or reject is a lesson in what counts as the same product. The
skill logs them in `docs/shop-add.md` and declares that file as
`metadata.verdict-log` in its `SKILL.md`. Then my `distill` skill can turn the
rejections into lessons in `.claude/skills/shop-add/memory.md`, which the skill
reads at the start of each run.

```
# shop-add

Logged by /shop-add, newest first.

Columns: date | product | retailer | candidate | confidence | status | reason

- 2026-12-03 | la-roche-posay-cicaplast-baume-b5-40ml | asos | https://... | likely | rejected | 100ml, not 40ml
- 2026-12-03 | la-roche-posay-cicaplast-baume-b5-40ml | cultbeauty | https://... | sure (EAN match) | accepted |
```

- There's one line per proposed match, whether it was accepted or rejected.
- When I reject a match, the skill asks for a short reason, because `distill`
  ignores rejections that don't give one.
- The log is plain ASCII, like the `/improve` log, and is committed with the
  product it belongs to.
- The skill never edits `memory.md` itself. Only `distill` adds to it, and I review
  that before committing.
- *Alternative: improve the skill by editing `SKILL.md` by hand.* That works, but
  the cases that led to each rule get lost, and there's no record to check a new
  rule against.

**9. The Go code uses the standard library plus `golang.org/x/net/html`.**
`net/http` handles requests and `x/net/html` finds the JSON-LD blocks and the
search links. Tests run against saved pages in `testdata/`, so they never touch the
network.

## Risks / Trade-offs

- **Retailers block plain HTTP requests.** → The fetch test (task 1.1) found Boots
  blocks them, so it's off the whitelist and gets offers from pasted text. ASOS
  rejects Go's default User-Agent, so the helpers send a browser User-Agent.
- **A page lists several sizes.** → Lookfantastic and Cult Beauty put every size in
  one page, as separate offers. `fetch` picks the offer whose `sku` matches the
  URL's product or `variation` number, never the first one.
- **A product page has no structured data or no price.** → `fetch` fails clearly,
  naming what is missing. The skill tells me and leaves that offer out, rather
  than guessing.
- **Prices go stale.** → Each offer shows its `checked` date. Re-running
  `/shop-add` on the product updates its offers through `add`. An automatic
  refresh is out of scope here.
- **Price history is only in git.** → Compare past prices with `git log -p` on the
  product file, or search the commit messages (Decision 7). The site shows current
  prices only.
- **Several products committed together.** → The history gets coarser but nothing
  is lost. The skill suggests one commit per product.
- **Sale prices and RRPs.** → `fetch` records the price the page offers now, not
  the RRP.
- **A wrong match.** → I confirm every match before it is saved, and each
  rejection with its reason teaches the skill through `distill` (Decision 8).

## Open Questions

- Should an out-of-stock offer be saved with a flag, or left out? This change
  leaves it out.

### Answered: can Go read each retailer? (task 1.1, 2026-12-01)

Tested with La Roche-Posay Cicaplast Balm B5 40ml (ASOS doesn't sell it, so ASOS
used a Dr. Jart+ cleanser). Each page was requested with Go's default User-Agent
and with a browser one.

| Retailer | Product page | Search page | Decision |
|---|---|---|---|
| Lookfantastic | ✅ JSON-LD `Product` with one `Offer` per size | ✅ product links in the HTML | whitelist, use `search` |
| Cult Beauty | ✅ same as Lookfantastic, same product numbers | ✅ product links in the HTML | whitelist, use `search` |
| ASOS | ⚠️ browser User-Agent only. JSON-LD `Product` has no `Offer`; the price is in ASOS's own JSON (`"price":{"current":{"value":24}}`) | ⚠️ browser User-Agent only, product links in the HTML | whitelist, use `search` |
| Boots | ❌ bot wall ("Pardon Our Interruption") with both User-Agents | ❌ blocked, or the connection dropped | not on the whitelist, pasted text only |

What this means for the build:
- No retailer needs the web-search fallback. The three whitelisted shops all
  return product links from `search`.
- `fetch` sends a browser User-Agent, and picks the offer for the size in the URL.
  The first offer on the Lookfantastic page was the 100ml (£16.39), while the 40ml
  was £11.
- `fetch` needs one extra rule for ASOS, reading its own price JSON when the
  JSON-LD has no `Offer`.
- Every product page has an EAN, but not in the JSON-LD. Lookfantastic and Cult
  Beauty have one `"barcode"` per size, and ASOS has an `"ean"`. `fetch` reads it
  from there, so EAN matching still works.
- Lookfantastic and Cult Beauty share product numbers (13938507 on both), which
  is a strong match signal between those two.
