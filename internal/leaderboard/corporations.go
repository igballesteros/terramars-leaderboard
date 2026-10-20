package leaderboard

import (
	"slices"
	"strings"
)

// OfficialCorporations are the corporations from the base game and the main
// expansions. Add names here when the group starts playing a new expansion.
var OfficialCorporations = []string{
	// Base game (incl. Corporate Era)
	"Beginner Corporation",
	"Credicor",
	"Ecoline",
	"Helion",
	"Interplanetary Cinematics",
	"Inventrix",
	"Mining Guild",
	"Phobolog",
	"Saturn Systems",
	"Teractor",
	"Tharsis Republic",
	"Thorgate",
	"United Nations Mars Initiative",
	// Venus Next
	"Aphrodite",
	"Celestic",
	"Manutech",
	"Morning Star Inc.",
	"Viron",
	// Prelude
	"Cheung Shing Mars",
	"Point Luna",
	"Robinson Industries",
	"Valley Trust",
	"Vitor",
	// Colonies
	"Aridor",
	"Arklight",
	"Polyphemos",
	"Poseidon",
	"Stormcraft Incorporated",
	// Turmoil
	"Lakefront Resorts",
	"Pristar",
	"Septem Tribus",
	"Terralabs Research",
	"Utopia Invest",
}

// Corporations merges the official list with the corporations already used in
// matches, sorted A→Z. Names that differ only in upper/lower case count as the
// same corporation; the first spelling seen is kept (official ones first).
func Corporations(used []string) []string {
	all := []string{}
	seen := map[string]bool{}

	for _, name := range slices.Concat(OfficialCorporations, used) {
		key := strings.ToLower(name)
		if name == "" || seen[key] {
			continue
		}
		seen[key] = true
		all = append(all, name)
	}

	slices.SortFunc(all, func(a, b string) int {
		return strings.Compare(strings.ToLower(a), strings.ToLower(b))
	})
	return all
}

// FindCorporation returns the listed spelling of name, ignoring upper/lower
// case, and whether it is in the list.
func FindCorporation(corporations []string, name string) (string, bool) {
	for _, corporation := range corporations {
		if strings.EqualFold(corporation, name) {
			return corporation, true
		}
	}
	return "", false
}
