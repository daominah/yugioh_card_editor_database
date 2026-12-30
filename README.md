# YuGiOh card editor

This web app can load Konami card text then you can insert your card art, so you
have a high resolution card. Or you can create a completely new custom card from
scratch. Output is a PNG image that has a resolution of 1180x1720 or 590x860
(based on real card size is 59mm x 86mm).

Inspired by [DuelingBook](https://www.duelingbook.com/) custom card maker.

Well tested on Firefox.

## Feature

* High quality, natural resolution ratio output image.
* Can work without network.
* Auto choose font size for card effect, the font can be twitched manually for
  optimizing text space too.
* Crawled cards data from Konami, that can be searched easily by card name to
  be used on the editor.

## Usage

The web app is hosted on [GitHub Page daominah.github.io](https://daominah.github.io/).
To update the site, run `copy_to_daominah.github.io.sh` to sync the `web/`
directory to the local `daominah.github.io` repo, then push the changes.

You can also open `web/index.html` locally in a browser.

## Card data sources

* Konami official [card database](https://www.db.yugioh-card.com/yugiohdb/card_search.action?ope=2&cid=4007&request_locale=en).
* Additional data <https://ygocdb.com/api/v0/cards.zip> for card Password.
  Password is 8-digit number that usually printed on the bottom left of the card.
  Example: "Blue-Eyes White Dragon" has Password 89631139, and ID 4007 in Konami database.

A [GitHub Actions workflow](.github/workflows/update_cards_database_from_konami.yml)
runs daily to crawl the Konami database (`cmd/crawl-konami-db`), enrich it with
card passwords and set info (`cmd/add-card-password`), then push the updated
`konami_db_en.js` to the GitHub Pages repo automatically.

## Full card database (SQLite)

[`data/yugioh.db`](data/yugioh.db) is a self-contained SQLite snapshot covering
Standard (TCG / OCG) and Rush Duel cards across en, ja, ko locales, plus every
Konami set and print. Schema lives in
[`init_schema.sql`](pkg/driver/sqlite/init_schema.sql).

Contents from the 2026-12-22 crawl
(numbers printed by `go run cmd/read-yugiohdb-stats/read_yugiohdb_stats.go`,
update them after each refresh):

| Table                                           | Rows    | Notes                                                                                                                       |
|-------------------------------------------------|---------|-----------------------------------------------------------------------------------------------------------------------------|
| `cards`                                         | 14,448  | Standard cards (TCG / OCG / Master Duel)                                                                                    |
| `cards_rush`                                    | 3,265   | Rush Duel / Duel Links cards                                                                                                |
| `card_texts`                                    | 48,674  | per-locale name and effect (ja: 17,713 / ko: 16,888 / en: 14,073)                                                           |
| `card_passwords`                                | 14,444  | 8-digit passwords from ygocdb.com (Konami's DB does not expose this)                                                        |
| `sets`                                          | 1,598   | every Konami set across all locales                                                                                         |
| `set_cards`                                     | 127,620 | every print of every card; PK is composite (`card_set_code`, `rarity_code`) so one print can be listed at multiple rarities |
| `card_alt_arts`                                 | 17,412  | which print carries which art (`alt{n}`), only for the 1,092 cards with an alternate art (453 Standard, 639 Rush Duel)      |
| `rarities`                                      | 49      | canonical rarity_code → localized rarity name lookup, seeded by `cmd/aggregate-type-attr-rarity`                            |
| `monster_types`, `monster_types_rush`           | 26 + 29 | enum to localized text (e.g. Dragon → ドラゴン族 / 드래곤족)                                                                         |
| `monster_attributes`, `monster_attributes_rush` | 7 + 6   | enum to localized text (e.g. LIGHT → 光属性 / 빛)                                                                               |

Of the 14,448 Standard cards, 99.7% have a YGOCDB password match. Rush cards
do not, since YGOCDB only tracks Standard. 357 cards are flagged as
Special-Summon-only (Nomi / Semi-Nomi monsters).

The number `n` in `card_alt_arts` is Konami's own art number, `alt1` is the default art:

- **Numbers can have gaps**, so count the distinct values instead of taking the largest.
- **Rush Duel numbers from 101 up** appear only on Over Rush Rare (`ORR`) and `FOR` prints.
  The count query below includes them, and they are the only alternates of 397 cards.
  To leave them out, add `AND rarity_code NOT IN ('ORR', 'FOR')`.
- **Prints without a card number are not listed**: Konami has some old ones, such as `EX` sets.
- **Master Duel image IDs are separate**: Konami's pages do not have them,
  they stay in `web/konami_data/alt_arts.js`.

```sql
-- how many alternate arts a card has
SELECT COUNT(DISTINCT alt_art)
FROM card_alt_arts
WHERE card_id = 4766
    AND alt_art != 'alt1';

-- which sets have the art "alt6" of a card
SELECT a.card_set_code, a.rarity_code, sc.set_code, sc.release_date
FROM card_alt_arts a
    JOIN set_cards sc ON sc.card_set_code = a.card_set_code
        AND sc.rarity_code = a.rarity_code
WHERE a.card_id = 4766
    AND a.alt_art = 'alt6'
ORDER BY sc.release_date;
```

To refresh:

```bash
go run cmd/crawl-konami-db-full/crawl_konami_db_full.go
go run cmd/aggregate-type-attr-rarity/aggregate_type_attr_rarity.go
go run cmd/export-all-cards-csv/export_all_cards_csv.go
```

The last command only reads the database (a few seconds)
and writes the human-readable files `data/yugioh_cards.csv`, `data/yugioh_cards.xlsx`,
and `data/yugioh_sets.csv`.

The crawler caches every Konami HTML page under `data/html_cache/`
(gitignored). Pages of older cards are reused indefinitely,
pages of the newest cards are downloaded again after 7 days.
To pick up reprints of older cards in a new set,
delete those cards' cached pages before the crawl.

Two read-only commands query the DB without the `sqlite3` CLI:

- [`cmd/read-yugiohdb-stats`](cmd/read-yugiohdb-stats/read_yugiohdb_stats.go)
  prints the table counts above, plus audit checks for fields the parser failed to fill.
  Modify it freely to add one-off queries.
- [`cmd/read-yugiohdb-by-cardid`](cmd/read-yugiohdb-by-cardid/read_yugiohdb_by_cardid.go)
  takes a card ID or a card name and dumps every stored field of that card,
  joining `card_texts` for all locales, the password, every print with its set and rarity,
  and which sets each alternate art can be obtained from:

```bash
go run cmd/read-yugiohdb-by-cardid/read_yugiohdb_by_cardid.go 4007
go run cmd/read-yugiohdb-by-cardid/read_yugiohdb_by_cardid.go "blue-eyes white dragon"
```

The name can be English, Japanese or Korean, or only a part of a name.
If several cards match, their card IDs are listed to choose from.

[`cmd/masterduel-card-decoder`](cmd/masterduel-card-decoder/masterduel-card-decoder.md)
ranks the next guess in the Master Duel card decoder game
by how well it splits the remaining candidates.

## Frontend development with Claude Code

[Playwright MCP](https://github.com/microsoft/playwright-mcp)
lets Claude Code edit `web/` code and open the card editor in a real browser.
Both you and Claude can see the rendered card,
making the edit-preview feedback loop smooth.

Setup (requires Node.js 18+):

```bash
claude mcp add --scope project playwright -- \
  npx -y @playwright/mcp@latest --browser firefox --allow-unrestricted-file-access
```

Install Firefox for Playwright (separate from your system Firefox):

```bash
npx -y playwright install firefox
```

On Windows, manually edit `.mcp.json` to change `"command"` to `"cmd"`
and prepend `"/c"` to the `"args"` array (see [.mcp.json](.mcp.json)).

The `--allow-unrestricted-file-access` flag lets the browser open `web/index.html`
directly via `file://` URL without running a server.
Note that this grants access to any file on the machine.
Alternatively, remove that flag and run `go run cmd/main-yugioh-card-editor/main.go`
to serve on `http://localhost:20808`.

## All cards list table

Final result is file [yugioh_cards.pdf](data/yugioh_cards.pdf).
All cards shown as a table (without card effect text).

The [Google Drive file yugioh_cards.gsheet](
https://docs.google.com/spreadsheets/d/1qh5XaVlQs907jpf9EwF31S3H9LcZLsj_/edit?usp=sharing&ouid=113696399660843005514&rtpof=true&sd=true).

Steps to generate this file:

1. Run `cmd/export-all-cards-csv` to get files `data/yugioh_cards.csv` and `data/yugioh_cards.xlsx`
   (every card with an English name, set columns from its first English print).
   It reads the existing `data/yugioh.db`,
   run `cmd/crawl-konami-db-full` before it to include new cards.
   The XLSX file already has the rows colored by card type
   (see `writeCardsXLSX` in `cmd/export-all-cards-csv`).
2. Deprecated, now automated by step 1:
   open the CSV as XLSX file in LibreOffice Calc. Format rows color with
   `Format`: `Conditional`, using `Formula is`:

  ```excel
  AND($C2="Monster", $D2="Normal", ISEVEN(ROW()))  // Yellow
  AND($C2="Monster", $D2="Normal", ISODD(ROW()))   // Light Yellow
  AND($C2="Monster", $D2<>"Normal", ISEVEN(ROW())) // Orange
  AND($C2="Monster", $D2<>"Normal", ISODD(ROW()))  // Light Orange
  AND($C2="Spell", ISEVEN(ROW()))                  // Green
  AND($C2="Spell", ISODD(ROW()))                   // Light Green
  AND($C2="Trap", ISEVEN(ROW()))                   // Purple
  AND($C2="Trap", ISODD(ROW()))                    // Light Purple
  ```

3. Upload the XLSX file to Google Drive to Download as PDF
   (LibreOffice hangs when exporting to PDF, probably because of file too large),
   change page size to Height 19.9", Width 19", so 100 rows fit in 1 page.

## Disclaimer

This is an unofficial fan project, not affiliated with or endorsed by Konami.
Yu-Gi-Oh! card names, card text, artwork, and card frame designs
are trademarks and copyrights of Konami.
Fonts belong to their respective owners.
The [BSD 2-Clause License](LICENSE) covers only the source code of this repo.
