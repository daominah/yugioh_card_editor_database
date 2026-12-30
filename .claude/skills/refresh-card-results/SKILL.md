---
name: refresh-card-results
description: Re-render the owner's existing card images with the current web card editor, and put old and new side by side for comparison. Use when the user asks to refresh, re-render, or update card results in the Syncthing `card_result` directory, for one card or for all alternate arts of a card.
---

# Refresh Card Results

Old card images fall behind the editor (star look, layout) and may print
a wrong set number or year.
This skill renders them again and ends with old and new images side by side,
for the owner to compare.

## Arguments

- `$ARGUMENTS`: the scope, which cards to refresh. If not provided, ask the user. Examples:
  - All arts of a card, by name or card ID: "Blue-Eyes White Dragon", "4007".
  - Only some arts: "Blue-Eyes White Dragon art11, art13".
  - Several cards: "Aleister the Invoker, Accesscode Talker".

`{cardName}` below is the card name as written in the file names, like `blue_eyes_white_dragon`.
For several cards, ask the user for a short name of the batch to use instead.

## Inputs

All under `D:/syncthing/Master_Duel_art_full`, **read only**:

- `upscayled_2048`: the art, usually `{cardName}_{cardID}_{artNumber}_{setNumber}_up2048.png`.
- `yugioh_card_editor/card_json`: the card data that the editor imports.
- `yugioh_card_editor/card_result`: the existing card images.

Also needed:

- `web_tests/node_modules`: run `npm ci` in `web_tests` if it is missing.
- Playwright's Firefox: run `npx playwright install firefox` in `web_tests` if it is missing.

Tested only on Windows with an external monitor of 3840x2160 at 200% scale.
Expected output there: each card is a PNG of exactly 1180x1720 pixels,
showing the whole card edge to edge, with no page background around it.
On another screen, compare one card with an existing good one first.

The output goes to `~/Desktop/refresh_{cardName}_cards`.
**Never edit the `card_result` and `card_json` directories directly**:
the owner copies the approved files there.

## Steps

Follow in this order:

- **List the current state.** For each existing image, view it and note:
  - Star look, compared with a card rendered by the current editor.
  - Set number, card number and year printed on the card.
  - Do not judge by file timestamps: the owner sets them all to 2001-01-01.

- **Check the data against the database:**
  `go run cmd/read-yugiohdb-by-cardid/read_yugiohdb_by_cardid.go "{cardID or name}"`
  - If several cards match a name, they are listed: run it again with the right card ID.
  - The set number must be a print that carries this art.
  - The year is the release year of that set number.
  - Rush Duel cards have their own card ID.

- **Show the plan.** One table sorted by art number:
  card, set number, year, what is wrong now.
  - Fewer than 10 cards: continue right away, without asking to confirm.
  - 10 cards or more: wait for approval.

  List separately the cards already good, and the cards the owner makes by hand:
  - Extended art: the editor does not support art over the frame.
  - Vietnamese names: the font renders the diacritics badly.

- **Write the plan file** in a temporary directory, then render.
  A Firefox window opens, so the user can watch:

  `node .claude/skills/refresh-card-results/render_cards.cjs {planFile}`

  Follow the format of [plan_example.json](./plan_example.json), three rows from a real run:
  a Rush Duel layout, a standard layout, and a new card without an old image.

  - `name`: output file name without extension, with the corrected art number and set number.
    End it with `_rd` for a standard card drawn in the Rush Duel layout.
  - `layout`: `rushduel` by default, or `standard` when the user asks for it.
    An existing standard image gets a new `_rd` version, with the existing image as `oldPng`.
    The standard version is rendered too only when its data changes (see the last step).
    For `rushduel`, the script decides two things on purpose:
    - The password is shown only on a standard card (`_rd`) without an art number.
      With an art number, like `#19188 art2`, the bottom line has no room for it,
      and a real Rush Duel card has no password.
    - The LEGEND mark is left off: the editor has only a placeholder for it.
  - `art`: the art file from `upscayled_2048`, always the first choice:
    the owner picked or fixed these arts by hand.
    Only when that directory has no file for this art, leave `art` out:
    the script then uses the editor's default art, always at 2048px.
    The default art is found by card ID, so an alternate art also needs
    a plain `MiscKonamiCardID` with the art's ID in `AltArtID`.
  - `fields`: values that replace those in `sourceJson`; everything else is kept.
    For an old JSON with outdated fields,
    use the JSON of a recently refreshed art of the same card.
  - `oldPng`: leave it out for a new card.
  - `textFont` and `textScaleY`: the effect text size and vertical stretch,
    the same as "Your font size" and "Your scaleY" in the editor. Set both or neither.
    Use the editor's steps: 0.2 for `textFont`, 0.02 for `textScaleY`.
    Use them when the automatic size gives one of these:
    - A line with only one word, or at most 6 characters (like "x 100."):
      a slightly smaller font saves that line, and the stretch fills the box again.
    - A hyphenated word split at its hyphen: "face-up" must stay whole on one line,
      not "face-" at the end of a line and "up" at the start of the next.
      A slightly smaller font, often only 0.2 less, fixes it.

    Even when some vertical space remains, keep `textScaleY`
    at most 1.1 if `textFont` is over 32, else at most 1.2.
    The JSON does not store them.

  The script checks the whole plan first, and never overwrites a file.
  When it reports that a card has no default art, ask the user for the art file.
  To redo a card, move its previous output files away first.

  When it prints `WARNING ... text too close to ...`, redo that card:
  keep the `textFont` in the warning and lower `textScaleY` by 0.02 at a time,
  below 1 if needed, until the warning is gone.
  It covers two places in the standard layout:
  - **Monster**: the last line of text must not touch the black line above ATK and DEF,
    including the tails of letters like "p" and "g". A gap of 1 pixel is enough.
  - **Spell or Trap**: the text must stay clear of the bottom-left corner of its box.

- **Check every new image** by viewing it: art, stars, set number, card number, year,
  text not cut off, no bad line break (see `textFont` above),
  text not touching the black line above ATK and DEF,
  no strip of page background on the edges.

- **Report and stop.** Give the output directory, which now holds for each card:
  - `{name}.png` and `{name}.json`: the new card.
    A card named `_rd` has no JSON of its own: it shares the JSON of its standard version.
    If `card_json` has no standard version yet, or its set number or year is outdated,
    render the standard card too.
  - `{name}_old.png`: the existing card, sorted right after the new one.

  Mention any old file whose name differs from its new one.
