# HTML Comments

- For elements with begin/end tags (`<div>`, `<svg>`, etc.):
  place describing comments inside, between the tags.
- For self-closing elements (`<img>`, `<input>`, etc.):
  place describing comments before the element.

# Pixel Values

- Use even numbers for all pixel values in CSS and SVG
  (points, positions, dimensions, stroke widths),
  so scaling down by 0.5 produces no half-pixel artifacts.

# Dev Server

- Run `go run cmd/main-yugioh-card-editor/main.go` to start the server at http://localhost:20808

# SQLite Access

- `sqlite3` CLI is not available on this machine.
- To query `data/yugioh.db`, modify and run
  `cmd/read-yugiohdb-stats/read_yugiohdb_stats.go`.
  That file can be freely extended with extra queries and reused between sessions.
- To dump every stored field of one card, run
  `go run cmd/read-yugiohdb-by-cardid/read_yugiohdb_by_cardid.go "{cardID or name}"`.
  Use it to find a card ID too: the name can be English, Japanese or Korean, or a part of a name.
  If several cards match, it lists their card IDs: run it again with one of them.
  It joins `cards` (or `cards_rush`), `card_texts`, `card_passwords`,
  `set_cards`, `card_alt_arts`, `sets`, and `rarities`.
- Both commands are read-only: they run `SELECT` statements and never write.
- `data/yugioh.db` can be safely deleted and re-created by running
  `go run cmd/crawl-konami-db-full/crawl_konami_db_full.go`,
  then `go run cmd/aggregate-type-attr-rarity/aggregate_type_attr_rarity.go`:
  the crawl alone leaves the rarity, monster type and attribute tables empty.
- Konami card pages are cached under `data/html_cache/`.
  Cached pages of cards below `latestKnownCardID` (or `latestKnownRushCardID`) never expire,
  the others expire after 7 days.
- An old card reprinted in a new set keeps its old card ID,
  so its cached page misses the new print or its rarity:
  delete that card's cached page, then crawl again.

# Testing

- Playwright tests live in `web_tests/` (including `package.json`,
  `package-lock.json`, `playwright.config.ts`, and `node_modules/`).
  Run tests with `cd web_tests && npx playwright test`.

# konami.CardID

- `konami.CardID` is a string type, but its values are numeric IDs.
  For any ordering or comparison logic (sorting, range checks, thresholds),
  use the `Int()` method instead of comparing the strings lexicographically.

# Suspicious Empty Fields

- The `--- suspicious empty fields ---` section of `cmd/read-yugiohdb-stats` flags
  possible parser misses. Investigated on the 2026-12-22 crawl:
  every remaining non-zero count is Konami's own data, not a parser miss.
- 412 `cards.card_name_en` are empty: cards with no EN page
  (Konami removed the English name from JA and KO pages around 2026-10-28):
  144 cards first printed in 2026-10 or later, and 268 other cards without an English release.
- 52 `set_cards.release_date` are empty: Konami's date cell is empty
  (42 `JUMP`, 3 `JMP`, 1 `JMPS`, and `DL1` to `DL5` prizes).
- 28 Pendulum rows with `pendulum_scale=0`: Konami's page shows scale 0.
- 7 non-Link monsters with `level_rank_link=0`:
  real Rank 0 Xyz and Level 0 Synchro monsters.
- 7 ja `card_texts` rows with empty `effect`: Rush Ritual monsters
  whose text box is empty on Konami's page.
- 3 `set_cards` rows without rarity (`RD/26IM-KR002`, `RD/26IM-KR003`, `RD/P001-KR001`):
  Konami's page shows no rarity icon.
  A larger count usually means pages cached before a set's release,
  when Konami had not published its rarities yet.
- Rush Duel empty `card_subtype` (19 rows) was a parser bug, fixed:
  Fusion, Ritual and Union species tokens are katakana or Hangul on Rush pages.

# Accepted Findings

The owner reviewed these known gaps and accepted them: do not raise them again in reviews.

- **Cards released in English first have no `cards` row** (37 cards on the 2026-12-22 crawl):
  the crawl saves card stats only from JA pages,
  so these cards have only `card_texts`, `set_cards` and `card_alt_arts` rows,
  and `cmd/read-yugiohdb-by-cardid` stops with an error for them.
  This heals itself: the row appears once Konami adds the card's JA page.
- **Two different cards can share a card number and rarity**
  (e.g. `DL1-002` `SR`: Axe of Despair and Buster Blader),
  and `set_cards` keeps only the first one crawled.
  This is very rare, probably a mistake on Konami's side:
  nobody wants the same card number on different cards.
