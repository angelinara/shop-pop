---
name: shop-add
description: Add one product to the shop-pop collection from screenshots of its page in a shop on the whitelist. Use when the user runs /shop-add or gives screenshots of a product to add.
---

# Add a product

Add one product from screenshots of its page, run from the repo root.

## 1. Read the screenshots

The input is one or more screenshots of **one** product's page in one shop. If
they show more than one product, ask which one to add.

1. Read the shop from the screenshot: its logo, name or address bar.
2. Find it in `data/retailers.json` by name or domain. If it isn't there, stop and
   ask the user to add the shop to the whitelist first.
3. Read these from the screenshots:
   - **name**: the brand and product name with its size, like
     `La Roche-Posay Cicaplast Balm B5 40ml`
   - **price**: the price shown for that size, in pence, like `1100` for £11.00
   - **ean**: the barcode, only if it's shown
   - **url**: only if the address bar shows it
4. Ask the user for anything you can't read: the name or size. The price can be
   left out if the page doesn't show one.

Then make the product, with today's date as `checked`:

```json
{
  "name": "La Roche-Posay Cicaplast Balm B5 40ml",
  "foundAt": "boots",
  "offers": [
    {
      "retailer": "boots",
      "source": "screenshot",
      "pricePence": 1100,
      "checked": "2026-12-09"
    }
  ]
}
```

`foundAt` and `retailer` are the shop's `id` from the whitelist. Leave out `ean`,
`url` and `pricePence` when you don't have them.

## 2. Find it in the other shops

Run the helpers with `go run ./cmd/shop-pop`. Each prints JSON, or an error on
stderr.

For each shop in `data/retailers.json` that has a `search` URL, except the shop
from the screenshot:

1. Search it with the product name, without the size:

   ```bash
   go run ./cmd/shop-pop search lookfantastic "La Roche-Posay Cicaplast Balm B5"
   ```

2. From the links that come back, pick the one that is the same product **and**
   the same size. Many links are menus or other products, so ignore those. If
   none matches, the shop doesn't sell it: skip the shop.
3. Fetch the match:

   ```bash
   go run ./cmd/shop-pop fetch https://www.lookfantastic.com/p/...
   ```

4. From the JSON-LD, read the fields for the size the link points to. A page can
   list several sizes, so check `size`, `name` or `sku` against the link:
   - **price**: `offers.price`, in pence, like `"11.00"` → `1100`
   - **ean**: `gtin13`, `gtin12` or `gtin`, if the product has none yet
   - If the JSON-LD has no price, keep the offer without `pricePence`.

5. Add a `fetched` offer with the link:

   ```json
   {
     "retailer": "lookfantastic",
     "source": "fetched",
     "url": "https://www.lookfantastic.com/p/...",
     "pricePence": 1100,
     "checked": "2026-12-09"
   }
   ```

If `search` or `fetch` fails for a shop, for example with status 403, skip that
shop and say so. Don't retry it.
