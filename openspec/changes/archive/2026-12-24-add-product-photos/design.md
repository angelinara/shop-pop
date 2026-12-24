## Context

`shop-pop fetch` reads a product page's schema.org JSON-LD for the name, EAN and
offer. All six searchable shops' test pages in `internal/fetch/testdata/` also
give an `image` there: a single address on ASOS and John Lewis, a list on
Selfridges and Space NK, and one per size on Lookfantastic and Cult Beauty. The
photos are served from the shops' image servers, like `images.asos-media.com` or
`main.thgimages.com`, not from the shops' own domains.

The page shows each product as a tile, a button that opens the product's popover
with its offers. The tiles stay text-only.

## Goals / Non-Goals

**Goals:**

- Save one photo address per product, read by `fetch` or given to `/shop-add`.
- Show the photo only when I ask for it, from the product's popover.

**Non-Goals:**

- Keeping copies of photos, or resizing them.
- Photos on the tiles, or more than one photo per product.
- A command that backfills photos. The existing products are few enough to fill
  in once by hand.

## Decisions

**Link to the shop's photo, don't keep a copy.** The photos are the shops' and
brands' work. Linking keeps them on their servers, and leaves nothing to store or
keep in step. The alternative, downloading into `website/public/`, never breaks but
hosts other people's photos and grows the repo.

**One `image` on the product, not on each offer.** The page shows one photo per
product, so a field per offer would only add a choice the page never makes. The
skill takes it from the first kept match that has one, never from an alternative,
since that's a different product.

**Only check that `image` is `https`.** Offer links must be on the shop's domain,
but photos are on separate image servers, so there's no domain to check them
against. `https` avoids mixed-content warnings.

**Take the first of a list.** The first photo is the main one on every test page.

**A nested popover, with no JavaScript.** The "See photo" link is a button with
`popovertarget` inside the product's popover, so the photo's popover opens on top
of it, and Escape closes only the photo. The `<img>` has `loading="lazy"`, and
browsers don't load a lazy image while its popover is hidden, so it downloads only
when opened. It has `referrerpolicy="no-referrer"`, since some image servers refuse
photos shown on other sites by the address they're shown from.

**One box for every photo.** Shops' photos range from a few hundred to thousands
of pixels across. The page fits each into the same box, at most 24rem across and
high and smaller on a short screen, with `object-fit: contain`, so none is cut
off or stretched, and the popover doesn't jump while the photo loads.

**The agent judges each photo before saving it.** A shop's first photo is
sometimes a model, a swatch, a set or a placeholder. `/shop-add` looks at the
photo, takes the next kept match's if it isn't good, and saves none rather than a
bad one.

**Backfill once, from what's already saved.** A product with a kept fetched offer
gets its photo by fetching that offer's link again and taking the listing's
`image`, through `add` so it's checked like any other. A product with only a
screenshot offer, or only alternatives, stays without a photo unless I give its
address.

## Risks / Trade-offs

- [A shop changes or removes a photo] → The browser shows the alt text, the
  product's name. Adding the product again fetches a fresh address.
- [An image server refuses other sites] → `no-referrer` gets past most such checks.
  If one still refuses, the product can be given another shop's photo.
- [Screenshot-only products have no fetched photo] → The skill asks for one.
