package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/daominah/yugioh_card_editor_database/pkg/base"
	"golang.org/x/text/unicode/norm"
	"golang.org/x/text/width"
	_ "modernc.org/sqlite"
)

// Inputs (edit for each run, or pass a card ID or a card name on the command line):
const (
	defaultCard = "4007"
	// a short part of a name can match hundreds of cards
	maxListedCards = 50
)

func main() {
	query := defaultCard
	if len(os.Args) > 1 {
		// a name typed without quotes arrives as several arguments
		query = strings.Join(os.Args[1:], " ")
	}

	projectRoot, err := base.GetProjectRootDir()
	if err != nil {
		log.Fatalf("error base.GetProjectRootDir: %v", err)
	}

	db, err := sql.Open("sqlite", filepath.Join(projectRoot, "data/yugioh.db"))
	if err != nil {
		log.Fatalf("error sql.Open: %v", err)
	}
	defer db.Close()

	// a number is always a card ID, even though one card is named "7" (card ID 6053)
	cardID, err := strconv.Atoi(query)
	if err != nil {
		names, err := readCardNames(db)
		if err != nil {
			log.Fatalf("error readCardNames: %v", err)
		}
		cards := findCardsByName(names, query)
		if len(cards) == 0 {
			log.Fatalf("no card name contains %q, check the spelling or try a shorter part of the name", query)
		}
		if len(cards) > 1 {
			printNamedCards(cards)
			log.Fatalf("%d cards match %q, run again with one card_id", len(cards), query)
		}
		cardID = cards[0].cardID
	}

	fmt.Printf("card_id %d\n", cardID)
	if err := printCardRow(db, cardID); err != nil {
		log.Fatalf("error printCardRow: %v", err)
	}
	if err := printCardTexts(db, cardID); err != nil {
		log.Fatalf("error printCardTexts: %v", err)
	}
	if err := printCardPassword(db, cardID); err != nil {
		log.Fatalf("error printCardPassword: %v", err)
	}
	if err := printSetCards(db, cardID); err != nil {
		log.Fatalf("error printSetCards: %v", err)
	}
	if err := printCardAltArts(db, cardID); err != nil {
		log.Fatalf("error printCardAltArts: %v", err)
	}
}

// readCardNames reads the names of every Standard and Rush Duel card in all languages.
func readCardNames(db *sql.DB) ([]cardName, error) {
	rows, err := db.Query(`
        SELECT t.card_id, t.name, r.card_id IS NOT NULL AS is_rush_duel
        FROM card_texts t
        LEFT JOIN cards_rush r ON r.card_id = t.card_id
        WHERE t.name != ''
        ORDER BY t.card_id, t.lang`)
	if err != nil {
		return nil, fmt.Errorf("error db.Query: %w", err)
	}
	defer rows.Close()

	var names []cardName
	for rows.Next() {
		var n cardName
		if err := rows.Scan(&n.cardID, &n.name, &n.isRushDuel); err != nil {
			return nil, fmt.Errorf("error rows.Scan: %w", err)
		}
		names = append(names, n)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error rows.Err: %w", err)
	}
	return names, nil
}

// findCardsByName returns the cards that a name can mean, ordered by card ID:
// the cards with exactly this name, or if there is none, the cards whose name contains it.
// Names are compared by normalizeCardName.
func findCardsByName(names []cardName, query string) []namedCard {
	wanted := normalizeCardName(query)
	if wanted == "" {
		return nil
	}

	wholeMatches := make(map[int]bool)
	partMatches := make(map[int]bool)
	for _, n := range names {
		normalized := normalizeCardName(n.name)
		if normalized == wanted {
			wholeMatches[n.cardID] = true
		}
		if strings.Contains(normalized, wanted) {
			partMatches[n.cardID] = true
		}
	}
	matches := wholeMatches
	if len(matches) == 0 {
		matches = partMatches
	}

	cardByID := make(map[int]*namedCard)
	for _, n := range names {
		if !matches[n.cardID] {
			continue
		}
		card, isAdded := cardByID[n.cardID]
		if !isAdded {
			card = &namedCard{cardID: n.cardID, isRushDuel: n.isRushDuel}
			cardByID[n.cardID] = card
		}
		card.names = append(card.names, n.name)
	}
	var cards []namedCard
	for _, card := range cardByID {
		cards = append(cards, *card)
	}
	sort.Slice(cards, func(i, j int) bool { return cards[i].cardID < cards[j].cardID })
	return cards
}

// normalizeCardName keeps only lowercase letters and digits,
// so a name typed by hand or taken from a file name
// ("s_p_little_knight") equals the official one ("S:P Little Knight").
func normalizeCardName(name string) string {
	var withoutAccents strings.Builder
	for _, r := range norm.NFD.String(name) {
		// only the accents of Latin letters:
		// the Japanese voiced sound mark is also a combining mark, but it makes another letter
		if r >= 0x0300 && r <= 0x036F {
			continue
		}
		withoutAccents.WriteRune(r)
	}

	var normalized strings.Builder
	// NFKC also makes full-width and half-width letters equal
	for _, r := range norm.NFKC.String(withoutAccents.String()) {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			normalized.WriteRune(unicode.ToLower(r))
		}
	}
	return normalized.String()
}

// printNamedCards lists cards for the user to choose one card ID.
func printNamedCards(cards []namedCard) {
	for i, card := range cards {
		if i == maxListedCards {
			fmt.Printf("  ... and %d more\n", len(cards)-maxListedCards)
			return
		}
		game := "Standard"
		if card.isRushDuel {
			game = "Rush Duel"
		}
		fmt.Printf("  %5d  %s  %s\n", card.cardID, pad(game, 9), strings.Join(card.names, " | "))
	}
}

// printCardRow prints the stats row from `cards`,
// falling back to `cards_rush` because Standard and Rush Duel cards
// share one card_id space and a given ID lives in exactly one of the two.
func printCardRow(db *sql.DB, cardID int) error {
	for _, table := range []string{"cards", "cards_rush"} {
		rows, err := queryRows(db, "SELECT * FROM "+table+" WHERE card_id = ?", cardID)
		if err != nil {
			return fmt.Errorf("error queryRows %s: %w", table, err)
		}
		if len(rows) == 0 {
			continue
		}
		printSection(table)
		printVertical(rows[0])
		return nil
	}
	return fmt.Errorf("card_id %d is in neither cards nor cards_rush", cardID)
}

// printCardTexts prints every stored column, one block per locale,
// so the name, its katakana reading, the effect, the Pendulum effect,
// and the display text of attribute and monster type all show up.
func printCardTexts(db *sql.DB, cardID int) error {
	rows, err := queryRows(db, "SELECT * FROM card_texts WHERE card_id = ? ORDER BY lang", cardID)
	if err != nil {
		return fmt.Errorf("error queryRows card_texts: %w", err)
	}
	if len(rows) == 0 {
		printSection("card_texts (no row)")
		return nil
	}
	for _, row := range rows {
		printSection("card_texts " + row.value("lang"))
		printVertical(row)
	}
	return nil
}

// printCardPassword prints the ygocdb.com password row, absent for Rush Duel
// cards and for the handful of Standard cards ygocdb.com does not list yet.
func printCardPassword(db *sql.DB, cardID int) error {
	rows, err := queryRows(db, "SELECT * FROM card_passwords WHERE card_id = ?", cardID)
	if err != nil {
		return fmt.Errorf("error queryRows card_passwords: %w", err)
	}
	if len(rows) == 0 {
		printSection("card_passwords (no row)")
		return nil
	}
	printSection("card_passwords")
	printVertical(rows[0])
	return nil
}

// printSetCards prints every print of the card across all locales,
// joining `sets` for the set name and `rarities` for the canonical rarity name.
func printSetCards(db *sql.DB, cardID int) error {
	rows, err := queryRows(db, `
        SELECT sc.card_set_code, sc.set_code,
               COALESCE(NULLIF(s.name_en, ''), NULLIF(s.name_ja, ''), NULLIF(s.name_ko, ''), '') AS set_name,
               s.game_version, sc.release_date,
               sc.rarity_code, sc.rarity_name, r.rarity_name_en
        FROM set_cards sc
        LEFT JOIN sets s ON s.set_code = sc.set_code
        LEFT JOIN rarities r ON r.rarity_code = sc.rarity_code
        WHERE sc.card_id = ?
        ORDER BY sc.release_date, sc.card_set_code, sc.rarity_code`, cardID)
	if err != nil {
		return fmt.Errorf("error queryRows set_cards: %w", err)
	}
	if len(rows) == 0 {
		printSection("set_cards (no row)")
		return nil
	}
	printSection(fmt.Sprintf("set_cards (%d prints)", len(rows)))
	printTable(rows)
	return nil
}

// printCardAltArts prints which set each art of the card can be obtained from.
// Only cards having an alternate art have rows.
func printCardAltArts(db *sql.DB, cardID int) error {
	rows, err := queryRows(db, `
        SELECT a.alt_art, a.card_set_code, a.rarity_code, sc.release_date,
               COALESCE(NULLIF(s.name_en, ''), NULLIF(s.name_ja, ''), NULLIF(s.name_ko, ''), '') AS set_name
        FROM card_alt_arts a
        LEFT JOIN set_cards sc ON sc.card_set_code = a.card_set_code
            AND sc.rarity_code = a.rarity_code
        LEFT JOIN sets s ON s.set_code = sc.set_code
        WHERE a.card_id = ?
        ORDER BY CAST(SUBSTR(a.alt_art, 4) AS INTEGER), sc.release_date, a.card_set_code, a.rarity_code`, cardID)
	if err != nil {
		return fmt.Errorf("error queryRows card_alt_arts: %w", err)
	}
	if len(rows) == 0 {
		printSection("card_alt_arts (no row, the card has a single art)")
		return nil
	}
	arts := make(map[string]bool)
	for _, row := range rows {
		arts[row.value("alt_art")] = true
	}
	printSection(fmt.Sprintf("card_alt_arts (%d arts)", len(arts)))
	printTable(rows)
	return nil
}

func printSection(title string) {
	fmt.Printf("\n--- %s ---\n", title)
}

// printVertical prints one column per line, for rows too wide to read as a table.
func printVertical(row dbRow) {
	nameWidth := 0
	for _, column := range row.columns {
		if n := displayWidth(column); n > nameWidth {
			nameWidth = n
		}
	}
	// card effects span several lines; indent the continuation lines
	// so they stay under the first line instead of under the column name.
	indent := strings.Repeat(" ", nameWidth+4)
	for i, column := range row.columns {
		value := strings.ReplaceAll(row.values[i], "\n", "\n"+indent)
		fmt.Printf("  %s  %s\n", pad(column, nameWidth), value)
	}
}

func printTable(rows []dbRow) {
	if len(rows) == 0 {
		return
	}

	widths := make([]int, len(rows[0].columns))
	for i, column := range rows[0].columns {
		widths[i] = displayWidth(column)
	}
	for _, row := range rows {
		for i, value := range row.values {
			if n := displayWidth(value); n > widths[i] {
				widths[i] = n
			}
		}
	}

	cells := make([]string, len(rows[0].columns))
	for i, column := range rows[0].columns {
		cells[i] = pad(column, widths[i])
	}
	fmt.Printf("  %s\n", strings.Join(cells, "  "))
	for _, row := range rows {
		for i, value := range row.values {
			cells[i] = pad(value, widths[i])
		}
		fmt.Printf("  %s\n", strings.Join(cells, "  "))
	}
}

// pad appends spaces so s occupies targetWidth terminal columns,
// leaving the text itself left-aligned within the column.
func pad(s string, targetWidth int) string {
	if n := displayWidth(s); n < targetWidth {
		return s + strings.Repeat(" ", targetWidth-n)
	}
	return s
}

// displayWidth counts the terminal columns a string occupies,
// which is neither its byte count nor its rune count:
// the kanji, kana, and Hangul filling this database render two columns wide,
// so counting runes would leave every localized cell short of its neighbours.
func displayWidth(s string) int {
	total := 0
	for _, r := range s {
		switch width.LookupRune(r).Kind() {
		case width.EastAsianWide, width.EastAsianFullwidth:
			total += 2
		default:
			total++
		}
	}
	return total
}

// queryRows reads any query into column-name plus stringified-value pairs,
// so a `SELECT *` prints every column without this script
// restating the schema of each table.
func queryRows(db *sql.DB, query string, args ...any) ([]dbRow, error) {
	sqlRows, err := db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("error db.Query: %w", err)
	}
	defer sqlRows.Close()

	columns, err := sqlRows.Columns()
	if err != nil {
		return nil, fmt.Errorf("error sqlRows.Columns: %w", err)
	}

	var rows []dbRow
	for sqlRows.Next() {
		scanned := make([]any, len(columns))
		for i := range scanned {
			scanned[i] = new(sql.NullString)
		}
		if err := sqlRows.Scan(scanned...); err != nil {
			return nil, fmt.Errorf("error sqlRows.Scan: %w", err)
		}
		values := make([]string, len(columns))
		for i, cell := range scanned {
			// NULL only reaches here through the LEFT JOINs in printSetCards and printCardAltArts;
			// every table column is declared NOT NULL.
			if nullable := cell.(*sql.NullString); nullable.Valid {
				values[i] = nullable.String
			} else {
				values[i] = "NULL"
			}
		}
		rows = append(rows, dbRow{columns: columns, values: values})
	}
	if err := sqlRows.Err(); err != nil {
		return nil, fmt.Errorf("error sqlRows.Err: %w", err)
	}
	return rows, nil
}

// dbRow is one result row, keeping the column order the query returned.
type dbRow struct {
	columns []string
	values  []string
}

func (r dbRow) value(column string) string {
	for i, c := range r.columns {
		if c == column {
			return r.values[i]
		}
	}
	return ""
}

// cardName is one name of a card, a card has up to one name per language.
type cardName struct {
	cardID     int
	name       string
	isRushDuel bool
}

// namedCard is a card found by name, with its names in every language.
type namedCard struct {
	cardID     int
	names      []string
	isRushDuel bool
}
