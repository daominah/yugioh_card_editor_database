---
name: create-card-result
description: Create the image and data file of an official Yu-Gi-Oh card that has no result yet, using the web card editor, with the English effect text split into numbered effects ① ② ③ like the Japanese card. Use when the user asks to create, make, or render a card by name or card ID, e.g. "create Fydraulis Harmonia", or asks to split a card's English text into ① ② ③. To update a card image that already exists, use refresh-card-results instead. Not for custom cards.
---

# Create Card Result

Turn the name of an official card into a finished card image.

The editor already provides almost everything: name, stats, password, default art.
The main work is the effect text:
**English wording, split into numbered effects like the Japanese card**.

**Keep this file up to date with every decision settled with the owner.**

## Output

A new directory `~/Desktop/create_{cardName}`, or a short name for several cards,
holding two files for each card:

- **`{name}.png`: the card image**,
  exactly 1180x1720 pixels, the whole card edge to edge.
- **`{name}.json`: the card data**,
  which the editor can import again.

| Card          | `{name}`                                      | Example                                    |
|---------------|-----------------------------------------------|--------------------------------------------|
| Original art  | `{cardName}_{cardID}`                         | `s_p_little_knight_19188`                  |
| Alternate art | `{cardName}_{cardID}_{artNumber}_{setNumber}` | `s_p_little_knight_19188_art02_MAMO-EN030` |

- `{cardName}`: the official English name in lower case, with letters, digits and `.` kept
  and `_` for every other character, like `raidraptor___ultimate_falcon`.
- The original art has no art number in its name, even if the card has alternate arts.
- An image in the Rush Duel layout has `_rd` at the end of its name.
  It shares the JSON of the standard version, so render both.

The owner reviews the files, then copies the approved ones to their Syncthing directory,
`D:/syncthing/Master_Duel_art_full`, which is **read only** for this skill:

- `upscayled_2048`: the owner's upscaled card art, used as input.
- `yugioh_card_editor/card_result` and `yugioh_card_editor/card_json`:
  the owner's approved images and data files.

### Effect Text

The official English text is one block, without numbers,
so it is hard to see where an effect starts.
The Japanese text numbers each effect.
The result combines the two:

- **The Japanese card decides the structure**:
  how many effects, their numbers and order,
  and which text has no number.
- **The official English card decides the wording**:
  every sentence stays as the official text, with only these exceptions:
  - **Order and line breaks**: sentences move to follow the Japanese structure,
    and each effect gets its number (see the layout below).
  - **Words that point at an effect**, like "this effect" or "this way",
    are replaced when the new structure breaks them (see "Adapted Wording").
  - **Options in one effect**, "either: A, OR: B",
    are split into `● ` lines like the Japanese text (see "Adapted Wording").

The layout, one item per line:

- **Text without a number**
  (once per turn limit, materials, how to summon an `IsSpecialSummonOnly` monster, etc.)
  comes first, in the Japanese order, even when the English text has it at the end.
- **Each effect** starts on a new line with its number: `① `, `② `, `③ `.
- **Each `●` line** of the Japanese text starts on a new line with `● `.
  These lines are usually options: the player chooses one,
  then the other options cannot happen anymore.
  Some cards apply all of them, like `Fydraulis Harmonia`:
  the sentence before the `●` lines says which.

A card whose Japanese text has no numbers, like a Normal Monster, keeps its English text as is.

**Copy the numbers from the Japanese card.**

Background, already handled by copying:

- Text with a number is an effect.
  `Imsety, Glory of Horus` Special Summons itself from the GY by its effect ①
  (Japanese text says `①の方法`, "method ①"), so `Necrovalley` stops it.
- Text without a number is a rule, not an effect.
  `The Bystial Lubellion` Special Summons itself from the GY by a rule without a number
  (Japanese text says `場合のみ...特殊召喚できる`, "can be Special Summoned only if ..."),
  so `Necrovalley` does not stop it.

#### Adapted Wording

English text points at an effect by its position: "this effect", "the following effects".
Once the sentences are moved and numbered, those words point at nothing,
so replace them with the number, or with "the effect" when there is only one,
and keep the rest of the sentence.
`{number}` is the number of that effect on the Japanese card:

| Official English                                                          | Result                                                        | Example   |
|---------------------------------------------------------------------------|---------------------------------------------------------------|-----------|
| `use this effect of`, the only effect                                     | `use the effect of`                                           |           |
| `use this effect of`, one of several                                      | `use the {number} effect of`                                  | `①`, `②`  |
| `use each of the following effects of`, some effects                      | `use each of the {numbers} effects of`                        | `② and ③` |
| `use each of the following effects of`, every effect                      | `use each effect of`                                          |           |
| `Special Summon "{name}" once per turn this way`, the summon has a number | `Special Summon "{name}" once per turn using method {number}` | `①`       |

The same goes for any other limit, like "once per Duel" or "up to four times per turn".

**Pendulum Monster**: when the Japanese limit says `モンスター効果` or `P効果`,
write "monster effect" or "Pendulum effect" instead of "effect",
like `use the Pendulum effect of "Archfiend Eccentrick"`:
the two texts of the card have separate limits.

**Options in one effect**, "you can either: A, OR: B":
when the Japanese text has `●` lines, write one `● ` line per option
after "you can activate 1 of these effects:", like `B-Buster Drake`.

Official English:

```
Once per turn, you can either: Target 1 LIGHT Machine monster you control; equip this card to that target, OR: Unequip this card and Special Summon it.
```

Result:

```
① Once per turn, you can activate 1 of these effects:
● Target 1 LIGHT Machine monster you control; equip this card to that target.
● Unequip this card and Special Summon it.
```

#### "Once per Turn This Way"

Whether "this way" changes depends on whether the Special Summon has a number.
The field `IsSpecialSummonOnly` (`pkg/konami/schema.go`,
column `is_special_summon_only` in the database) tells the two kinds of monster apart:
English card text usually says "Cannot be Normal Summoned/Set" when it is true.

|                           | `The Bystial Lubellion` | `Imsety, Glory of Horus` |
|---------------------------|-------------------------|--------------------------|
| `IsSpecialSummonOnly`     | true                    | false                    |
| Can be Normal Summoned    | No                      | Yes                      |
| Its own Special Summon is | a rule, no number       | effect ①                 |
| "this way"                | stays                   | becomes "using method ①" |

`The Bystial Lubellion`: keep the whole summoning rule on one line, "this way" included,
because the sentence it points at is right before it.

```
Cannot be Normal Summoned/Set. Must be Special Summoned (from your hand or GY) by Tributing 1 Level 6 or higher DARK Dragon monster. You can only Special Summon "The Bystial Lubellion" once per turn this way.
You can only use each effect of "The Bystial Lubellion" once per turn.
① You can send this card from your hand to the GY; ...
```

`Imsety, Glory of Horus`: the limit moves to the top, away from the summon it points at,
so it needs the number.

```
You can only Special Summon "Imsety, Glory of Horus" once per turn using method ①.
You can only use each of the ② and ③ effects of "Imsety, Glory of Horus" once per turn.
① If you control "King's Sarcophagus", you can Special Summon this card (from your GY).
② You can send 2 cards from your hand to the GY, including this card; ...
③ If another card(s) you control leaves the field ...
```

Extra Deck monsters follow `The Bystial Lubellion`, even though the field is false for them:
they can never be Normal Summoned, so how to summon them is always a rule without a number.

#### Example: `S:P Little Knight`, Effect Text

Official English:

```
2 Effect Monsters
If this card is Link Summoned using a Fusion, Synchro, Xyz, or Link Monster as material: You can target 1 card on the field or in either GY; banish it, also your monsters cannot attack directly this turn. When your opponent activates a card or effect (Quick Effect): You can target 2 face-up monsters on the field, including a monster you control; banish both until the End Phase. You can only use each effect of "S:P Little Knight" once per turn.
```

Result, the same for both arts:

```
2 Effect Monsters
You can only use each effect of "S:P Little Knight" once per turn.
① If this card is Link Summoned using a Fusion, Synchro, Xyz, or Link Monster as material: You can target 1 card on the field or in either GY; banish it, also your monsters cannot attack directly this turn.
② When your opponent activates a card or effect (Quick Effect): You can target 2 face-up monsters on the field, including a monster you control; banish both until the End Phase.
```

### Rest of the Card

- **Set number**: the first English print that carries this art, like `AGOV-EN046`.
  If the art has no English print, use its first Japanese print.
- **Year**: the release year of that print,
  from `set_cards.release_date`.
- **Name, stats and password**: from the database.
- **Art**: from `upscayled_2048` if it exists there,
  otherwise the editor's default art at 2048px.
- **Alternate art**: the card number is printed with the art number, like `#19188 art2`.
  The effect text is the same for every art of a card.
- **Layout**: Rush Duel by default, or standard only when the user asks for it.
  The standard version is still rendered along with it, because it writes the JSON.
  The Rush Duel layout shows the password only when the card number has no art number:
  `29301450 #19188` for the original art, but only `#19188 art2` for the alternate art.
  It has no LEGEND mark, on purpose.

#### Example: `S:P Little Knight`, Both Arts

|             | Original art | Alternate art |
|-------------|--------------|---------------|
| Set number  | `AGOV-EN046` | `MAMO-EN030`  |
| Year        | 2023         | 2026          |
| Card number | `#19188`     | `#19188 art2` |

The alternate art was printed in Japanese first, in `LOCH-JP028`,
but the card shows its first English print.

### Final Report

- The output directory.
- For each card: the new effect text, set number, year, and which art was used.
- Each card rendered with the editor's default art, because `upscayled_2048` has no file for it:
  the user can add a file there and ask to render again.
- For each alternate art: the picture used, the art number, set number and year it was matched to,
  and why, for the user to confirm.
- Any place where the English and Japanese texts do not match one to one,
  and what was chosen.

## Steps

Follow in this order.

Before the first run, check the needs listed in skill `refresh-card-results`:
`web_tests/node_modules`, Playwright's Firefox, and the screen it was tested on.

### Read the Card

By the name or card ID the user gives:

`go run cmd/read-yugiohdb-by-cardid/read_yugiohdb_by_cardid.go "{cardID or name}"`

It prints the stats, password, English and Japanese texts, prints, and alternate arts.

- If several cards match a name, they are listed: run it again with the right card ID.
- If the card has no English text there, tell the user and stop.

### Check for an Existing Result

Search `card_result` for the card ID, and view what is found.
Continue with the requested images that are not there yet: another art or layout is a new image.
For those already there, tell the user and suggest skill `refresh-card-results`.

### Write the Effect Text

Follow "Effect Text" above,
then read the result once more against the English and Japanese texts.

- To find where an effect starts in the Japanese text, search for `①：`, with the `：`:
  it can be in the middle of a line, and `①` alone is only a mention, as in `①②の効果`.
- A Pendulum Monster has two texts, each with its own numbers:
  `pendulum_effect` goes to `PendulumEffect`, `effect` goes to `CardEffect`.

### Choose the Set Number and Year

Follow "Rest of the Card" above.

- `card_alt_arts` lists the prints of each art (`alt1` is the original art).
  A card without rows there has a single art, so use all its prints.
- An English print has `-EN` in its number,
  or is an early number without a region whose `game_version` is `TCG`, like `LOB-001`.

### Choose the Art

Search `upscayled_2048` for the card ID, and view the file.
File names vary:

- `_up2048` or nothing after the card ID: the original art.
- `_art02_{setNumber}`: an alternate art, maybe named after another print than the chosen one.
- `_alt{artID}`: an alternate art, `web/konami_data/alt_arts.js` lists the art IDs of each card.
- `cutin`, `frame`, `profileicon` or `transparent` in the name: not card art.

If there is no file of the wanted art, **use the editor's default art at 2048px**,
and tell the user in the final report:

- Original art: leave `art` out of the plan, the script loads it.
- Alternate art: download `https://mdygo2048.daominah.uk/{artID}.png`
  to the temporary directory, and use that file as `art`.

**For every alternate art, render with the best match, then ask the user to confirm it
in the final report**: the database links an art number to its set numbers, but not to a picture.

To match an art ID to its art number, compare it with card IDs close to it:
they are usually released around the same time.
For example, art ID `20263` of `Aussa the Earth Charmer` is art 2, `DK01-JP001` from 2024-04:
card ID 20255 is from 2024-04, and 20285 from 2024-05.

### Write the Card Data

One JSON per card in a temporary directory,
with the same fields as [card_example.json](./card_example.json),
the original art of `S:P Little Knight`:

- An alternate art differs in only three fields, here for art 2:
  `MiscKonamiCardID` is `19188 art2`, `MiscKonamiSet` is `MAMO-EN030`, `MiscYear` is `2026`.
- `MonsterATKStr` and `MonsterDEFStr`: `atk_str` and `def_str` from the database,
  which keep values like `?`.
- `CardType`, `CardSubtype` and the other fields take the database values as they are.
  A Spell or Trap leaves the monster fields empty or 0.
- `MiscCreator`: `daominah.github.io`.

### Render

Write the plan file in the same directory, then run the script.
A Firefox window opens, so the user can watch:

`node .claude/skills/refresh-card-results/render_cards.cjs {planFile}`

```json
{
	"outputDir": "C:/Users/tungd/Desktop/create_s_p_little_knight",
	"cards": [
		{
			"name": "s_p_little_knight_19188",
			"layout": "standard",
			"art": "D:/syncthing/Master_Duel_art_full/upscayled_2048/s_p_little_knight_19188.png",
			"sourceJson": "{temporaryDirectory}/s_p_little_knight_19188.json",
			"fields": {}
		},
		{
			"name": "s_p_little_knight_19188_rd",
			"layout": "rushduel",
			"art": "D:/syncthing/Master_Duel_art_full/upscayled_2048/s_p_little_knight_19188.png",
			"sourceJson": "{temporaryDirectory}/s_p_little_knight_19188.json",
			"fields": {}
		}
	]
}
```

- Put all cards of one request in one plan.
- Each card has two entries with the same `sourceJson` and `art`:
  the standard version, and the Rush Duel version with `_rd` at the end of `name`.
  When the user asks for the standard layout only, leave the second entry out.
- When the script reports that a card has no default art, ask the user for the art file.
- The script never overwrites a file. To redo a card, move its previous output files away first.

### Check Every Image

View each one:

- The art is the right one, and fills its frame.
- Name, attribute, stars (or link rating and arrows), Pendulum scale, ATK and DEF are right.
- Set number, card number and year are right.
- The effect text is complete and stays inside its box.
- Keep the automatic text size, except in three cases:
  - A line anywhere in the text holds only one word, like "turn." after "once per".
  - A hyphenated word is split at its hyphen: "face-up" must stay whole on one line,
    not "face-" at the end of a line and "up" at the start of the next.
  - The script printed `WARNING ... text too close to ...`:
    the text touches the black line above ATK and DEF of a monster,
    or is too close to the bottom-left corner of the box of a Spell or Trap.

  Then set `textFont` and `textScaleY` as described in skill `refresh-card-results`,
  and render again.

### Report and Stop

Follow "Final Report" above.
