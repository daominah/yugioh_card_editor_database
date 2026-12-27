package konami

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestCardPrintSetCode(t *testing.T) {
	cases := []struct {
		position string
		want     string
	}{
		// regional codes: prefix before the first '-' is the set abbreviation
		{"LOCH-JP077", "LOCH"},
		{"DBLE-KRS03", "DBLE"},
		{"OP28-EN001", "OP28"},
		// no '-' means the whole position is the abbreviation (rare/legacy)
		{"LOB001", "LOB001"},
		// leading '-' has no prefix to extract; return as-is
		{"-EN001", "-EN001"},
		// empty
		{"", ""},
	}
	for _, c := range cases {
		t.Run(c.position, func(t *testing.T) {
			// GIVEN a CardPrint with the given Position
			p := CardPrint{Position: c.position}

			// WHEN SetCode is called
			got := p.SetCode()

			// THEN the result matches the expected set abbreviation
			if got != c.want {
				t.Errorf("Position %q SetCode got %q, want %q", c.position, got, c.want)
			}
		})
	}
}

func TestDedupCardPrints(t *testing.T) {
	t.Run("empty input returns empty slice", func(t *testing.T) {
		// WHEN deduplicating an empty slice
		got := DedupCardPrints(nil)

		// THEN the result is empty (not nil-vs-empty asserted, just length 0)
		if len(got) != 0 {
			t.Errorf("got %d entries, want 0", len(got))
		}
	})

	t.Run("no duplicates: every entry kept in original order", func(t *testing.T) {
		// GIVEN three distinct (Position, RarityCode) pairs
		in := []CardPrint{
			{Position: "POTE-JP001", RarityCode: "SR", RarityName: "スーパーレア仕様"},
			{Position: "POTE-JP001", RarityCode: "SE", RarityName: "シークレットレア仕様"},
			{Position: "POTE-JP002", RarityCode: "N", RarityName: "ノーマル仕様"},
		}

		// WHEN deduplicating
		got := DedupCardPrints(in)

		// THEN all three are returned in the original order
		if !reflect.DeepEqual(got, in) {
			t.Errorf("got %+v, want %+v", got, in)
		}
	})

	t.Run("same key with SPECIAL Ver. subvariant: shortest RarityName wins", func(t *testing.T) {
		// GIVEN one (Position, RarityCode) listed twice on the same Konami page,
		// the second occurrence carrying a "(SPECIAL Ver.)" suffix
		base := CardPrint{
			Position: "QCAC-JP019", RarityCode: "QCSE",
			RarityName: "クォーターセンチュリーシークレットレア仕様",
		}
		special := CardPrint{
			Position: "QCAC-JP019", RarityCode: "QCSE",
			RarityName: "クォーターセンチュリーシークレットレア仕様(SPECIAL Ver.)",
		}

		// WHEN deduplicating with the longer variant first, then the shorter one
		got := DedupCardPrints([]CardPrint{special, base})

		// THEN the shorter (canonical) RarityName is the one kept
		if len(got) != 1 {
			t.Fatalf("got %d entries, want 1", len(got))
		}
		if got[0].RarityName != base.RarityName {
			t.Errorf("RarityName got %q, want %q", got[0].RarityName, base.RarityName)
		}
	})

	t.Run("non-empty RarityName preferred over empty", func(t *testing.T) {
		// GIVEN one entry with empty RarityName and one with a real value,
		// sharing the same (Position, RarityCode)
		empty := CardPrint{Position: "X-001", RarityCode: "UR", RarityName: ""}
		real := CardPrint{Position: "X-001", RarityCode: "UR", RarityName: "Ultra Rare"}

		// WHEN deduplicating with the empty entry encountered first
		got := DedupCardPrints([]CardPrint{empty, real})

		// THEN the non-empty entry wins (shorter empty string does NOT outrank it)
		if len(got) != 1 {
			t.Fatalf("got %d entries, want 1", len(got))
		}
		if got[0].RarityName != real.RarityName {
			t.Errorf("RarityName got %q, want %q", got[0].RarityName, real.RarityName)
		}
	})

	t.Run("different RarityCode on same Position: both kept", func(t *testing.T) {
		// GIVEN one Position printed at two different rarities (Ultra and Secret)
		ur := CardPrint{Position: "POTE-JP001", RarityCode: "SR", RarityName: "スーパーレア仕様"}
		se := CardPrint{Position: "POTE-JP001", RarityCode: "SE", RarityName: "シークレットレア仕様"}

		// WHEN deduplicating
		got := DedupCardPrints([]CardPrint{ur, se})

		// THEN both rows are kept (the PK is composite, not Position alone)
		if len(got) != 2 {
			t.Fatalf("got %d entries, want 2", len(got))
		}
	})

	t.Run("order of remaining entries preserved", func(t *testing.T) {
		// GIVEN a mixed slice where some entries have duplicates and some do not,
		// arranged so the kept entries appear at indices 0, 2, 3 of the input
		in := []CardPrint{
			{Position: "A-001", RarityCode: "N", RarityName: "ノーマル"},          // kept (index 0)
			{Position: "A-001", RarityCode: "N", RarityName: "ノーマル(SPECIAL)"}, // dropped: longer
			{Position: "B-001", RarityCode: "SR", RarityName: "スーパーレア"},       // kept (index 2)
			{Position: "C-001", RarityCode: "UR", RarityName: "ウルトラレア"},       // kept (index 3)
		}

		// WHEN deduplicating
		got := DedupCardPrints(in)

		// THEN the three kept entries appear in their original input order
		if len(got) != 3 {
			t.Fatalf("got %d entries, want 3", len(got))
		}
		wantPositions := []string{"A-001", "B-001", "C-001"}
		for i, p := range got {
			if p.Position != wantPositions[i] {
				t.Errorf("entry %d Position got %q, want %q", i, p.Position, wantPositions[i])
			}
		}
	})
}

func TestParseCardPrints_AltArt(t *testing.T) {
	for _, c := range []struct {
		name     string
		pageHTML []byte
		// number of prints per art
		want map[string]int
	}{
		// GIVEN the Blue-Eyes White Dragon page in each language,
		// where some arts were released in only some languages
		{name: "ja", pageHTML: test_konami_ja_4007, want: map[string]int{
			"alt1": 21, "alt2": 8, "alt3": 18, "alt4": 5, "alt5": 1, "alt6": 1, "alt7": 1,
			"alt8": 8, "alt9": 3, "alt10": 1, "alt11": 1, "alt12": 1, "alt13": 1, "alt14": 1,
			"alt15": 1, "alt17": 3, "alt18": 3, "alt19": 3,
		}},
		{name: "en", pageHTML: test_konami_4007, want: map[string]int{
			"alt1": 14, "alt2": 20, "alt3": 24, "alt4": 5, "alt5": 1, "alt6": 2,
			"alt8": 9, "alt9": 3, "alt14": 1, "alt16": 2, "alt17": 2,
		}},
		{name: "ko", pageHTML: test_konami_ko_4007, want: map[string]int{
			"alt1": 12, "alt2": 4, "alt3": 11, "alt4": 4, "alt5": 1,
			"alt8": 9, "alt9": 3, "alt14": 1, "alt17": 3,
		}},
	} {
		// WHEN reading the prints of the page
		got := make(map[string]int)
		for _, p := range ParseCardPrints(c.pageHTML, "4007") {
			got[p.AltArt]++
		}

		// THEN every print with a card number tells which art it carries
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%v prints per art got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestParseCardPrints_NoArtNumber(t *testing.T) {
	// GIVEN a page whose print does not say which art it carries
	page := []byte(`<div id="update_list"><div class="t_row">
		<div class="card_number">LOB-001</div></div></div>`)

	// WHEN reading the prints of the page
	prints := ParseCardPrints(page, "4007")

	// THEN the print is kept, with an unknown art instead of the default one
	if len(prints) != 1 {
		t.Fatalf("prints count got %v, want 1", len(prints))
	}
	if prints[0].Position != "LOB-001" || prints[0].AltArt != "" {
		t.Errorf("got card number %q art %q, want LOB-001 with empty art",
			prints[0].Position, prints[0].AltArt)
	}
}

func TestFilterAltArtPrints(t *testing.T) {
	// GIVEN a card whose prints carry several arts,
	// one card number and rarity carrying two of them
	magicianGirl := []CardPrint{
		{CardID: "4766", Position: "QCAC-JP019", RarityCode: "SE", AltArt: "alt6"},
		{CardID: "4766", Position: "QCAC-JP019", RarityCode: "SE", AltArt: "alt1"},
		{CardID: "4766", Position: "RA03-EN123", RarityCode: "QCSE", AltArt: "alt10"},
		{CardID: "4766", Position: "RA03-EN123", RarityCode: "QCSE", AltArt: "alt2"},
		// GIVEN the same print listed again, for a bonus pack
		{CardID: "4766", Position: "QCAC-JP019", RarityCode: "SE", AltArt: "alt6", SetName: "bonus pack"},
		// GIVEN a print without a card number
		{CardID: "4766", Position: "", RarityCode: "N", AltArt: "alt7"},
	}
	// GIVEN a card printed only with its default art
	singleArt := []CardPrint{
		{CardID: "17403", Position: "POTE-JP001", RarityCode: "SR", AltArt: "alt1"},
		{CardID: "17403", Position: "POTE-JP001", RarityCode: "SE", AltArt: "alt1"},
	}
	// GIVEN a card whose alternate art was released in only one language
	koreanOnly := []CardPrint{
		{CardID: "4007", Position: "LOB-JP001", RarityCode: "UR", AltArt: "alt1"},
		{CardID: "4007", Position: "XXX-KR001", RarityCode: "UR", AltArt: "alt3"},
	}

	// WHEN choosing the prints to save
	var got []string
	for _, p := range FilterAltArtPrints(slices.Concat(magicianGirl, singleArt, koreanOnly)) {
		got = append(got, strings.Join([]string{string(p.CardID), p.AltArt, p.Position, p.RarityCode}, " "))
	}

	// THEN only cards with an alternate art are kept, with their default art prints,
	// once each, in card and art order
	want := []string{
		"4007 alt1 LOB-JP001 UR",
		"4007 alt3 XXX-KR001 UR",
		"4766 alt1 QCAC-JP019 SE",
		"4766 alt2 RA03-EN123 QCSE",
		"4766 alt6 QCAC-JP019 SE",
		"4766 alt10 RA03-EN123 QCSE",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
