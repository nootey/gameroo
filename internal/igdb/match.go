package igdb

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

type GameType int

const (
	TypeMainGame            GameType = 0
	TypeDLC                 GameType = 1
	TypeExpansion           GameType = 2
	TypeBundle              GameType = 3
	TypeStandaloneExpansion GameType = 4
	TypeEpisode             GameType = 6
	TypeSeason              GameType = 7
	TypeRemake              GameType = 8
	TypeRemaster            GameType = 9
	TypeExpandedGame        GameType = 10
	TypePort                GameType = 11
)

const (
	// A game can be played before its release date, in early access.
	earlyAccess = 2 * 365 * 24 * time.Hour
	// A newer version with the same name must have at least this share of the ratings, so a small port does not win.
	knownShare = 0.1
	// Below this many ratings, a much better known game with a longer name wins.
	unknownRatings = 30
	wellKnownRatio = 5
)

var (
	gameTypes = []GameType{TypeMainGame, TypeStandaloneExpansion, TypeRemake, TypeRemaster, TypeExpandedGame, TypePort}
	dlcTypes  = []GameType{TypeDLC, TypeExpansion, TypeStandaloneExpansion, TypeEpisode, TypeSeason, TypeBundle}

	note        = regexp.MustCompile(`\s*\(([^)]*)\)`)
	yearAtEnd   = regexp.MustCompile(`^(.+)\s(\(?)((?:19|20)\d{2})\)?$`)
	remakeAtEnd = regexp.MustCompile(`(?i)^(.+)\sremake$`)
	numberStart = regexp.MustCompile(`(\d)(\pL)`)
	ten         = regexp.MustCompile(`\b10\b`)

	// X is not here, because "Mega Man X" is not "Mega Man 10".
	numbers = map[string]string{
		"i": "1", "ii": "2", "iii": "3", "iv": "4", "v": "5", "vi": "6", "vii": "7", "viii": "8", "ix": "9",
		"xi": "11", "xii": "12", "xiii": "13", "xiv": "14", "xv": "15", "xvi": "16", "one": "1", "two": "2", "three": "3",
	}
	brands = [][]string{{"marvels"}, {"tom", "clancys"}}
)

// Query is a game to look for. FirstPlayed picks between versions with the same name.
type Query struct {
	Name        string
	IsDLC       bool
	FirstPlayed time.Time
}

// reading is one way to understand a name. The year is 0 when it is not a hint.
type reading struct {
	base   string
	year   int
	remake bool
}

// SearchTerms returns what to search for, best first. The later ones are for when the first has no match.
func (q Query) SearchTerms() []string {
	var terms []string
	add := func(term string) {
		if !slices.Contains(terms, term) {
			terms = append(terms, term)
		}
	}
	for _, r := range q.readings() {
		add(numberStart.ReplaceAllString(r.base, "$1 $2"))
		if _, title, ok := strings.Cut(r.base, dlcSeparator); ok && q.IsDLC {
			add(title)
		}
	}
	return terms
}

// readings returns the ways to understand the name, best first. The year in "Doom (2016)" is a hint. With no brackets
// it can also be a part of the name: "Unreal Tournament 2004". A 10 can mean an X, but an X never means a 10.
func (q Query) readings() []reading {
	name := strings.TrimSpace(q.Name)
	parts := yearAtEnd.FindStringSubmatch(name)

	year := 0
	if parts != nil {
		number, err := strconv.Atoi(parts[3])
		if err == nil && (q.FirstPlayed.IsZero() || number <= q.FirstPlayed.Year()) {
			year = number
		}
	}

	var list []reading
	if year == 0 || parts[2] == "" {
		list = append(list, q.read(name, 0))
	}
	if year != 0 {
		list = append(list, q.read(parts[1], year))
	}
	for _, r := range list {
		if ten.MatchString(r.base) {
			r.base = ten.ReplaceAllString(r.base, "X")
			list = append(list, r)
		}
	}
	return list
}

// read drops the notes from the name. "Resident Evil 4 Remake" is a remake of "Resident Evil 4".
func (q Query) read(name string, year int) reading {
	r := reading{base: note.ReplaceAllString(name, ""), year: year}
	if parts := remakeAtEnd.FindStringSubmatch(r.base); parts != nil && !q.IsDLC {
		r.base, r.remake = parts[1], true
	}
	return r
}

// BestMatch picks the game that the query means, or nil.
func BestMatch(q Query, found []Game) *Game {
	best := bestGame
	if q.IsDLC {
		best = bestDLC
	}
	for _, r := range q.readings() {
		if match := best(r, q.FirstPlayed, found); match != nil {
			return match
		}
	}
	return nil
}

func bestGame(r reading, firstPlayed time.Time, found []Game) *Game {
	wanted := words(r.base)
	if len(wanted) == 0 {
		return nil
	}

	var equal, starts, holding, bundles []*Game
	for i := range found {
		game := &found[i]
		have := words(game.Name)
		switch {
		case r.year != 0 && game.ReleaseDate().Year() != r.year:
		case r.remake && game.Type != TypeRemake:
		case !firstPlayed.IsZero() && game.ReleaseDate().After(firstPlayed.Add(earlyAccess)):
		case game.Type == TypeBundle && slices.Equal(have, wanted):
			bundles = append(bundles, game)
		case !slices.Contains(gameTypes, game.Type):
		case slices.Equal(have, wanted):
			equal = append(equal, game)
		case indexOf(have, wanted) == 0:
			starts = append(starts, game)
		case indexOf(have, wanted) > 0:
			holding = append(holding, game)
		}
	}

	if best := newestKnown(equal, firstPlayed); best != nil {
		longer := mostRated(starts)
		if longer != nil && best.RatingCount < unknownRatings && longer.RatingCount > unknownRatings &&
			longer.RatingCount > best.RatingCount*wellKnownRatio {
			return longer
		}
		return best
	}
	for _, group := range [][]*Game{bundles, append(starts, holding...)} {
		if best := mostRated(group); best != nil {
			return best
		}
	}
	return nil
}

const dlcSeparator = " - "

// bestDLC takes an equal name first. Else the title of the DLC must be in the name, after the first word of its game:
// "Marvel's Spider-Man: Turf Wars" for "Spider Man Remastered - Turf Wars".
func bestDLC(r reading, _ time.Time, found []Game) *Game {
	parent, title, split := strings.Cut(r.base, dlcSeparator)
	full, parentWords, titleWords := words(r.base), words(parent), words(title)

	var equal, holding []*Game
	for i := range found {
		game := &found[i]
		if !slices.Contains(dlcTypes, game.Type) {
			continue
		}
		have := words(game.Name)
		switch {
		case slices.Equal(have, full):
			equal = append(equal, game)
		case split && len(titleWords) > 0 && len(parentWords) > 0 && len(have) > 0 && have[0] == parentWords[0] &&
			indexOf(have, titleWords) > 0:
			holding = append(holding, game)
		}
	}
	if best := mostRated(equal); best != nil {
		return best
	}
	return mostRated(holding)
}

// newestKnown returns the newest version that was out on the first day of play. Small ports do not count.
func newestKnown(games []*Game, firstPlayed time.Time) *Game {
	best := mostRated(games)
	if best == nil || firstPlayed.IsZero() {
		return best
	}

	least := float64(best.RatingCount) * knownShare
	for _, game := range games {
		date := game.ReleaseDate()
		if game.Type == TypePort || date.IsZero() || date.After(firstPlayed) || float64(game.RatingCount) < least {
			continue
		}
		if best.ReleaseDate().After(firstPlayed) || date.After(best.ReleaseDate()) {
			best = game
		}
	}
	return best
}

func mostRated(games []*Game) *Game {
	var best *Game
	for _, game := range games {
		if best == nil || game.RatingCount > best.RatingCount {
			best = game
		}
	}
	return best
}

// indexOf returns where wanted starts in have, or -1. A number right after it means a different part of the series.
func indexOf(have, wanted []string) int {
	for start := 0; start+len(wanted) <= len(have); start++ {
		end := start + len(wanted)
		if !slices.Equal(have[start:end], wanted) {
			continue
		}
		if end < len(have) && isNumber(have[end]) {
			return -1
		}
		return start
	}
	return -1
}

func isNumber(word string) bool {
	_, err := strconv.Atoi(word)
	return err == nil || word == "x"
}

// words makes names easy to compare: small letters with no accents or signs, digits for numbers, and no brand or "the".
func words(name string) []string {
	name = strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) || strings.ContainsRune("'’™®", r) {
			return -1
		}
		return unicode.ToLower(r)
	}, norm.NFD.String(name))
	name = numberStart.ReplaceAllString(strings.ReplaceAll(name, "&", " and "), "$1 $2")

	list := strings.FieldsFunc(name, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	list = slices.DeleteFunc(list, func(word string) bool { return word == "the" })
	for i, word := range list {
		if number, ok := numbers[word]; ok {
			list[i] = number
		}
	}
	for _, brand := range brands {
		if len(list) > len(brand) && slices.Equal(list[:len(brand)], brand) {
			return list[len(brand):]
		}
	}
	return list
}
