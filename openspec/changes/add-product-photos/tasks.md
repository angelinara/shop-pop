## 1. Fetch

- [x] 1.1 Add `Image` to `Listing` and read it in `readListing` from the JSON-LD `image`, taking the first of a list
- [x] 1.2 Give a size with no `image` its product's, in `readListings`
- [x] 1.3 Test the single, list, size and missing cases against the pages in `testdata/`

## 2. Product

- [x] 2.1 Add `Image` to `Product`
- [x] 2.2 Refuse an `image` that isn't `https` in `Check`, with a test
- [x] 2.3 Keep the old `image` in `Merge` when the newer product has none, with a test

## 3. Export

- [ ] 3.1 Add `image` to the exported product, `""` when there's none, with a test

## 4. Page

- [ ] 4.1 Add a "See photo" button beside Close, shown only when the product has an `image`
- [ ] 4.2 Add the photo's popover: the lazy, no-referrer `<img>` with the name as alt text, and a Close button
- [ ] 4.3 Check in the browser that the photo downloads only when opened, and that Escape closes only the photo

## 5. Skill

- [ ] 5.1 Save a kept match's `image` in `/shop-add`, never an alternative's
- [ ] 5.2 Ask for the photo's address when no kept match has one
