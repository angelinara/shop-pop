---
name: shop-add
description: Add one product to the shop-pop collection from screenshots of its page in a shop on the whitelist. Use when the user runs /shop-add or gives screenshots of a product to add.
metadata:
  verdict-log: docs/shop-add.md
---

# Add a product

Run from the repo root. The helpers are `go run ./cmd/shop-pop <command>`.

First read the lessons in `memory.md`, beside this file, if it exists, and follow
them. Never edit it: `/distill` writes it.

## 1. Read the screenshots

They show one product in one shop. If they show more than one, ask which.

1. Find the shop in `data/retailers.json` by name or domain. If it isn't there,
   stop and ask the user to add it first.
2. Read:
   - **name**: brand, product and size, like `La Roche-Posay Cicaplast Balm B5 40ml`
   - **price** in pence, like `1100`, if shown
   - **ean** and **url**, if shown
3. Ask for the name or size if you can't read them.
4. Ask for the page's link if the screenshots don't show it, so the page can link
   to the shop. If the user has none, save the offer without a `url`.

The screenshot offer:

```json
{
  "retailer": "boots",
  "source": "screenshot",
  "pricePence": 1100,
  "url": "https://www.boots.com/..."
}
```

## 2. Find it in the other shops

```bash
go run ./cmd/shop-pop search --except boots "La Roche-Posay Cicaplast Balm B5"
```

Search with the name without the size, and `--except` the screenshot's shop. It
prints each shop's `results`, or its `error`.

For each shop, pick the result with the same product and size, if any, and fetch
it:

```bash
go run ./cmd/shop-pop fetch <url>
```

It prints the product, with an offer ready to save:

```json
[{ "name": "...", "ean": "...", "image": "...", "offer": { ... } }]
```

If it prints several sizes, pick the right one by its name, or by the product
number its offer's `url` shares with the link you fetched. Ask if you can't tell.

## 3. Confirm and save

Show each match with how sure you are and why:

```
La Roche-Posay Cicaplast Balm B5 40ml, Boots screenshot: £11.00
Category: Skincare
Highlight: Balm

1. lookfantastic  £9.60   likely: same name and 40ml
2. cultbeauty     £11.00  unsure: size not shown
```

Ask whether to keep each one, reject it, or keep it as an alternative: a similar
product, like a newer model or another colour. If they reject it, ask for a short
reason.

Suggest one category from `data/categories.json` for what the product is, even
when no other shop sells it, and ask the user to confirm it. If the user wants one
that isn't on the list, they add it to the list first.

Suggest a `highlight` too: the words of the name that say what the product is,
like `Concealer`, `Lip Kit` or `Daily Diary`, which the page shows in bold. Keep
it short, and copy it exactly as it's written in the name. The user confirms it
with the category.

If the user corrects the product, like "it's 30ml", fix the name and check the
matches again.

The product's `image` is the address of a shop's photo of it, which the page
links to. Take it from the first kept match that has one, but never from an
alternative: that's a different product. If none has one, ask the user for the
address of the photo on the screenshot's shop, like the one "Copy image address"
gives. If they have none, save the product without an `image`.

Look at the photo before you save it: download it into a new, empty temporary
folder, view it, then delete it. A good photo:

- shows this product, in its shade, colour or size where the photo can show it
- shows the product itself, clearly, not only a model, a swatch, a texture, a
  room or a set it comes in
- is sharp, and has no "image coming soon" placeholder, and no banner or price
  over it

If it isn't good, try the next kept match's photo. If none is good, save the
product without an `image`, and tell the user why. Show the photo you picked, or
why there's none, with the matches you show the user.

Save the screenshot offer and each kept match's `offer`, unchanged. `foundAt` is
the screenshot's shop, and `ean` is from the screenshot or a kept match, if any,
but never from an alternative, like the `image`. Give an alternative's offer a `differs` that says
everything that's different, like `"2026 model, Graphite"`:

```bash
go run ./cmd/shop-pop add <<'JSON'
{ "name": "...", "highlight": "Balm", "category": "Skincare", "ean": "...", "image": "https://...", "foundAt": "boots", "offers": [...] }
JSON
```

Show the user the `commit` message it prints. Don't commit. If `add` fails, fix
the product and run it again.

## 4. Log the verdicts

Add one line per match to the end of `docs/shop-add.md`. The status is
`accepted`, `rejected` or `alternative`, and the product is the saved file's name
without `.json`. The reason is the user's words for a rejection, `differs` for an
alternative, and empty for a match that's accepted:

```
- 2026-12-14 | la-roche-posay-cicaplast-balm-b5-40ml | johnlewis | <url> | likely | rejected | 100ml, not 40ml
```
