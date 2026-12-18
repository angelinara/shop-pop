---
name: shop-add
description: Add one product to the shop-pop collection from screenshots of its page in a shop on the whitelist. Use when the user runs /shop-add or gives screenshots of a product to add.
metadata:
  verdict-log: docs/shop-add.md
---

# Add a product

Run from the repo root. The helpers are `go run ./cmd/shop-pop <command>`. First
follow the lessons in `memory.md` beside this file, if it exists. Never edit it:
`/distill` writes it.

## 1. Read the screenshots

They show one product in one shop; if more, ask which. Find the shop in
`data/retailers.json` by name or domain, or stop and ask the user to add it.

Read the **name** (brand, product and size, like
`La Roche-Posay Cicaplast Balm B5 40ml`), and the **price** in pence, **ean** and
**url** if shown. Ask for the name or size if you can't read them, and for the
page's link if it isn't shown. The screenshot offer:

```json
{
  "retailer": "boots",
  "source": "screenshot",
  "pricePence": 1100,
  "url": "..."
}
```

## 2. Find it in the other shops

```bash
go run ./cmd/shop-pop search --except boots "La Roche-Posay Cicaplast Balm B5"
```

Search with the name without the size. For each shop, `fetch <url>` the result
with the same product and size, if any. It prints each size's `name`, `ean`,
`image` and an `offer` ready to save. Pick the right size by its name, or by the
product number its offer's `url` shares with the link you fetched, or ask.

## 3. Confirm and save

Show each match with how sure you are and why, and suggest a category from
`data/categories.json` and a `highlight`: the few words of the name that say what the
product is, copied exactly, like `Concealer`, which the page shows in bold.

```
La Roche-Posay Cicaplast Balm B5 40ml, Boots screenshot: £11.00
Category: Skincare   Highlight: Balm   Photo: lookfantastic's, or why none

1. lookfantastic  £9.60   likely: same name and 40ml
2. cultbeauty     £11.00  unsure: size not shown
```

Ask the user to confirm the category and highlight, and whether to keep each
match, reject it (ask for a short reason), or keep it as an alternative: a
similar product, like another size or colour. A new category goes on the list
first. If the user corrects the product, like "it's 30ml", fix the name and check
the matches again.

The `image` is the address of a shop's photo, from the first kept match with a
good one. Download each photo into a new, empty temporary folder, look at it, and
delete it: it must clearly show this product, in its shade or colour where it
can, not only a model, swatch or set, with no placeholder, banner or price. If
no match has a good one, ask for the photo's address on the screenshot's shop.

Save the screenshot offer and each kept match's `offer` unchanged. `foundAt` is
the screenshot's shop. Take `ean` and `image` from the screenshot or a kept match,
never an alternative, and give an alternative's offer a `differs` that says all
that's different, like `"2026 model, Graphite"`. Leave out what you can't get.

```bash
go run ./cmd/shop-pop add <<'JSON'
{ "name": "...", "highlight": "Balm", "category": "Skincare", "ean": "...", "image": "...", "foundAt": "boots", "offers": [...] }
JSON
```

Show the `commit` message it prints, but don't commit. If `add` fails, fix the
product and run it again.

## 4. Log the verdicts

Add a line per match to the end of `docs/shop-add.md`: the product is the saved
file's name without `.json`, the status `accepted`, `rejected` or `alternative`,
and the reason the user's words, the `differs`, or empty:

```
- 2026-12-14 | la-roche-posay-cicaplast-balm-b5-40ml | johnlewis | <url> | likely | rejected | 100ml, not 40ml
```
