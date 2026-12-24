## Why

A product's name doesn't always bring it to mind: I want to see what it looks like
before I go to a shop. The tiles should stay text-only, so the photo needs a quiet
way in from the product's popover.

## What Changes

- `shop-pop fetch` reads the product's photo address from the page's schema.org
  JSON-LD `image`, as it already reads the name, EAN and offer.
- A product gains an optional `image`: the address of one shop's photo of it. The
  site links to the shop's photo and never keeps a copy, so there's nothing to store
  and no shop's photo is hosted here.
- `shop-pop add` checks that an `image` is an `https` address.
- `shop-pop export` passes the `image` to the site.
- The product's popover gets a quiet "See photo" link under the product's name, shown only when
  the product has an `image`. It opens a second popover with just the photo, which
  only downloads when it opens. Escape or its Close button closes it.
- `/shop-add` saves the photo of a kept match. When no match has one, it asks me
  for the address of the photo on the screenshot's shop, as it asks for the page's
  link, and saves the product without one if I have none.

## Capabilities

### New Capabilities

None. This change sets `skip_specs` and adds no spec. The fetch, product, export,
page and skill changes are set out in the design and tasks.

### Modified Capabilities

None.

## Impact

- `internal/fetch`: `Listing` gains `Image`, read in `readListing`.
- `internal/product`: `Product` gains `Image`, checked in `Check` and kept by
  `Merge`.
- `internal/site`: the exported product gains `image`.
- `website/src/pages/index.astro`: the "See photo" link and the photo popover.
- `.claude/skills/shop-add/SKILL.md`: saving or asking for the photo.
- Existing products are backfilled once: from a kept fetched offer where there is
  one, and otherwise from a photo address I give.
- The page loads photos from the shops' own image servers, which may change or
  remove them. A broken photo shows its alt text, the product's name.
