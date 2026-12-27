package konami

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"github.com/mywrap/textproc"
	"golang.org/x/net/html"
)

// CardPrint is one printed appearance of a card in a specific regional set.
type CardPrint struct {
	CardID     CardID // Konami card ID, the parent card this print belongs to
	Date       string // "YYYY-MM-DD" as scraped from the Konami card page
	Position   string // full card number, e.g. "LOB-001", "LOCH-JP077"
	SetName    string // e.g. "Legend of Blue-Eyes White Dragon"
	RarityCode string // short code, e.g. "UL", "SE"
	RarityName string // full name, e.g. "Ultimate Rare"
	// AltArt is "alt{n}", n is Konami's number of the art on this print,
	// shared by all languages. "alt1" is the default art.
	// Empty if the page does not say which art the print has.
	AltArt string
}

// SetCode extracts the set abbreviation from Position by taking the prefix
// before the first '-'. "LOCH-JP077" → "LOCH", "LOB-001" → "LOB",
// "OP28-EN001" → "OP28". Returns Position unchanged if there is no '-'.
func (p CardPrint) SetCode() string {
	if i := strings.Index(p.Position, "-"); i > 0 {
		return p.Position[:i]
	}
	return p.Position
}

// DedupCardPrints collapses CardPrints that share the same (Position,
// RarityCode) into a single entry, preferring the shortest non-empty
// RarityName. Konami's per-card pages occasionally list the same code/rarity
// twice with a base name and a "(SPECIAL Ver.)" subvariant; the shorter
// string is the canonical rarity name. Output preserves the original order
// of the kept entries.
func DedupCardPrints(prints []CardPrint) []CardPrint {
	type key struct{ position, rarityCode string }
	chosen := make(map[key]int, len(prints))
	for i, p := range prints {
		k := key{p.Position, p.RarityCode}
		prev, ok := chosen[k]
		if !ok {
			chosen[k] = i
			continue
		}
		// Prefer non-empty over empty; among non-empty, prefer shorter.
		prevName := prints[prev].RarityName
		currName := p.RarityName
		switch {
		case prevName == "" && currName != "":
			chosen[k] = i
		case prevName != "" && currName != "" && len(currName) < len(prevName):
			chosen[k] = i
		}
	}
	keep := make([]bool, len(prints))
	for _, idx := range chosen {
		keep[idx] = true
	}
	out := make([]CardPrint, 0, len(chosen))
	for i, p := range prints {
		if keep[i] {
			out = append(out, p)
		}
	}
	return out
}

// DefaultAltArt is the CardPrint.AltArt of a card's original art.
const DefaultAltArt = "alt1"

// FilterAltArtPrints keeps the prints of cards having at least one art
// other than DefaultAltArt, including the default art prints of those cards.
// Prints must cover every language, because an art can be released in only one.
// They must not go through DedupCardPrints first:
// one card number and rarity can carry several arts, which it collapses.
// The result has no duplicates and is sorted by card, art, card number, rarity.
func FilterAltArtPrints(prints []CardPrint) []CardPrint {
	hasAltArt := make(map[CardID]bool)
	for _, p := range prints {
		if p.Position != "" && p.AltArt != "" && p.AltArt != DefaultAltArt {
			hasAltArt[p.CardID] = true
		}
	}
	var ret []CardPrint
	for _, p := range prints {
		if p.Position != "" && p.AltArt != "" && hasAltArt[p.CardID] {
			ret = append(ret, p)
		}
	}
	compare := func(a, b CardPrint) int {
		return cmp.Or(
			cmp.Compare(a.CardID.Int(), b.CardID.Int()),
			// shorter first puts "alt2" before "alt10"
			cmp.Compare(len(a.AltArt), len(b.AltArt)),
			cmp.Compare(a.AltArt, b.AltArt),
			cmp.Compare(a.Position, b.Position),
			cmp.Compare(a.RarityCode, b.RarityCode),
		)
	}
	slices.SortStableFunc(ret, compare)
	return slices.CompactFunc(ret, func(a, b CardPrint) bool { return compare(a, b) == 0 })
}

// CardLocaleText holds locale-specific text for one card in one language.
type CardLocaleText struct {
	// Name is the official printed name: kanji for JA (e.g. 青眼の白龍),
	// Hangul for KO, English for EN.
	Name string
	// NamePronunciation is the phonetic kana reading taken from the
	// <span class="ruby"> child of <h1> on JA pages. The previous parser
	// also lumped the bare <span> (English name) into this field; the
	// current parser narrows it to the ruby span only, so this field is
	// kana-only. Empty for EN and KO pages.
	NamePronunciation string
	// NameEnglishOnPage is the EN name as printed on the page's <h1> bare
	// <span> (no class). Only JA and KO pages saved before around 2026-10-28
	// carry it: Konami removed the span from current pages.
	// EN pages never had it (the page is already EN),
	// and it is always empty for Rush JA pages (no EN span).
	// The crawler uses it first for cards.card_name_en,
	// then falls back to the EN page name.
	NameEnglishOnPage string
	Effect            string
	PendulumEffect    string
	// AttributeText is the localized attribute display: "LIGHT" / "光属性" / "빛".
	// Empty for Spell and Trap cards.
	AttributeText string
	// MonsterTypeText is the localized type display: "Dragon" / "ドラゴン族" /
	// "드래곤족" / Rush-only kanji like "竜族". Sourced verbatim from the first
	// slash-separated token of <p class="species">, but only when the page
	// is a monster page (detected via len(item_box_value) >= 4, the
	// ATK/DEF/level/attribute slots). Empty for spells, traps, and any
	// non-monster row.
	MonsterTypeText string
}

// ParseCardPrints extracts all prints from the #update_list section of a
// Konami card page (yugiohdb or rushdb). One t_row per regional set print.
// Convenience wrapper; for the bulk crawl, use Parser to share one parsed
// DOM tree across LocaleText / Prints / Card / RushCard.
func ParseCardPrints(cardPageHTML []byte, cardID CardID) []CardPrint {
	return NewParser(cardPageHTML, cardID).Prints()
}

func parseCardPrintsFromNode(root *html.Node, cardID CardID) []CardPrint {
	getNode := func(parent *html.Node, xpath string) *html.Node {
		nodes, _ := textproc.HTMLXPath(parent, xpath)
		if len(nodes) == 0 {
			return &html.Node{}
		}
		return nodes[0]
	}

	rows, _ := textproc.HTMLXPath(root,
		`//*[@id="update_list"]//*[starts-with(@class,"t_row")]`)
	prints := make([]CardPrint, 0, len(rows))
	for _, row := range rows {
		position := strings.TrimSpace(
			textproc.HTMLGetText(getNode(row, `//*[@class="card_number"]`)))
		if position == "" {
			continue
		}
		date := strings.TrimSpace(
			textproc.HTMLGetText(getNode(row, `//*[@class="time"]`)))
		setName := strings.TrimSpace(
			textproc.HTMLGetText(getNode(row, `.//*[contains(@class,"pack_name")]`)))
		rarityCode := strings.TrimSpace(
			textproc.HTMLGetText(getNode(row, `.//*[contains(@class,"lr_icon")]//p`)))
		rarityName := strings.TrimSpace(
			textproc.HTMLGetText(getNode(row, `.//*[contains(@class,"lr_icon")]//span`)))
		prints = append(prints, CardPrint{
			CardID:     cardID,
			Date:       date,
			Position:   position,
			SetName:    setName,
			RarityCode: rarityCode,
			RarityName: rarityName,
			AltArt:     parseAltArt(row),
		})
	}
	return prints
}

// parseAltArt reads the art number from the print row's class "pack_iid_{n}",
// which the page uses to show the matching card image.
func parseAltArt(row *html.Node) string {
	for _, attr := range row.Attr {
		if attr.Key != "class" {
			continue
		}
		for _, class := range strings.Fields(attr.Val) {
			number, isFound := strings.CutPrefix(class, "pack_iid_")
			if !isFound {
				continue
			}
			if n, err := strconv.Atoi(number); err == nil {
				return "alt" + strconv.Itoa(n)
			}
		}
	}
	return ""
}

// ParseCardLocaleText extracts locale-specific name and effect text from a
// Konami card page. For JA pages, NamePronunciation holds the katakana from
// the ruby span and Name holds the printed kanji. For EN/KO pages
// NamePronunciation is empty. Convenience wrapper; for the bulk crawl, use
// Parser to share one parsed DOM tree across LocaleText / Prints / Card /
// RushCard.
func ParseCardLocaleText(cardPageHTML []byte, cardID CardID) CardLocaleText {
	return NewParser(cardPageHTML, cardID).LocaleText()
}

func parseCardLocaleTextFromNode(root *html.Node, _ CardID) CardLocaleText {
	getNode := func(parent *html.Node, xpath string) *html.Node {
		nodes, _ := textproc.HTMLXPath(parent, xpath)
		if len(nodes) == 0 {
			return &html.Node{}
		}
		return nodes[0]
	}

	var t CardLocaleText

	// Name: text-nodes only from the card name h1, skipping child element nodes
	// (the ruby span on JA pages holds the katakana pronunciation, not the name).
	h1 := getNode(root, xpathCardNameBox+`//h1`)
	if h1.Parent != nil {
		t.Name, t.NamePronunciation, t.NameEnglishOnPage = parseCardNameAndPronunciation(h1)
	}

	// Effect text
	cardTexts, _ := textproc.HTMLXPath(root, `//*[@class="CardText"]`)
	if len(cardTexts) >= 2 {
		effect := strings.TrimSpace(htmlGetCardText(cardTexts[1]))
		effect = strings.TrimPrefix(effect, "Card Text")
		effect = strings.TrimPrefix(effect, "カードテキスト")
		effect = strings.TrimPrefix(effect, "카드 텍스트")
		t.Effect = strings.TrimSpace(effect)
	}

	// Pendulum effect (empty string for non-pendulum cards)
	t.PendulumEffect = strings.TrimSpace(
		htmlGetCardText(getNode(root, `//div[contains(@class,"pen_effect")]`)))

	// First item_box_value span is the attribute text for monsters. Spell/Trap
	// cards have only 1-2 such spans (their subtype text), so checking >= 4
	// distinguishes monster pages from spell/trap pages: the four monster slots
	// are attribute, level/rank/link, ATK, and DEF.
	//
	// On the same monster-page condition, the first slash-separated token of
	// <p class="species"> is the localized monster type (Konami's species
	// format is type-first; subsequent tokens are subtype/abilities like
	// "Effect"/"通常"/"Tuner"). Stored verbatim — no enum lookup needed.
	values, _ := textproc.HTMLXPath(root, `//span[@class="item_box_value"]`)
	if len(values) >= 4 {
		t.AttributeText = strings.TrimSpace(textproc.HTMLGetText(values[0]))
		speciesText := textproc.HTMLGetText(getNode(root, `//*[@class="species"]`))
		if tokens := strings.Split(speciesText, "/"); len(tokens) > 0 {
			t.MonsterTypeText = strings.TrimSpace(tokens[0])
		}
	}

	return t
}

// parseCardNameAndPronunciation splits the card name h1 node into three parts.
// Konami's <h1> structure is locale-dependent
// (the <span>[EN name]</span> is only on pages saved before around 2026-10-28):
//   - JA: <span class="ruby">[kana]</span>  [kanji text]  <span>[EN name]</span>
//   - KO:                                   [hangul text] <span>[EN name]</span>
//   - EN:                                   [EN text]
//   - Rush JA: <span class="ruby">[kana]</span>  [kana again]
//
// The discriminator across all of these is the "ruby" class:
//   - text-node children always belong to name (kanji/hangul/EN as printed)
//   - element with class="ruby" is the kana pronunciation (JA + Rush JA)
//   - element WITHOUT class="ruby" is the EN-name span (JA and KO carry it)
//
// Returning EN-on-page separately lets the crawler write cards.card_name_en
// from the JA pass (when the span exists)
// while keeping name_katakana kana-only on JA and empty on KO.
func parseCardNameAndPronunciation(h1 *html.Node) (name, pronunciation, nameEN string) {
	var nameParts, pronunciationParts, nameENParts []string
	for child := h1.FirstChild; child != nil; child = child.NextSibling {
		switch child.Type {
		case html.TextNode:
			if t := strings.TrimSpace(child.Data); t != "" {
				nameParts = append(nameParts, t)
			}
		case html.ElementNode:
			t := strings.TrimSpace(textproc.HTMLGetText(child))
			if t == "" {
				continue
			}
			if hasClass(child, "ruby") {
				pronunciationParts = append(pronunciationParts, t)
			} else {
				nameENParts = append(nameENParts, t)
			}
		}
	}
	return strings.Join(nameParts, " "),
		strings.Join(pronunciationParts, " "),
		strings.Join(nameENParts, " ")
}

// hasClass reports whether n's class attribute contains the given token.
func hasClass(n *html.Node, class string) bool {
	for _, attr := range n.Attr {
		if attr.Key == "class" && slices.Contains(strings.Fields(attr.Val), class) {
			return true
		}
	}
	return false
}
