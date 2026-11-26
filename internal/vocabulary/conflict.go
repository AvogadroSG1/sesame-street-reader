package vocabulary

import "fmt"

// claim is one place a term is listed: an Immutable Term, or a Canonical
// Preferred Term or variant that maps to a canonical term.
type claim struct {
	path      string
	term      string
	canonical string // Key of the canonical term; "" for an Immutable Term
}

// checkConflicts runs on the Sets in effect, after overrides. Terms are compared
// ignoring case. It reports the first conflict, naming both files and the term:
//   - a term is Immutable in one set and a Canonical Preferred Term or variant in
//     another, or in the same set;
//   - a term maps to two different canonical terms.
//
// The same term mapped to the same canonical term in two sets is not a conflict.
func checkConflicts(sets []Set) error {
	var immutable []claim
	mapped := map[string][]claim{}
	var order []string // keys of mapped, in first-seen order
	for _, set := range sets {
		for _, term := range set.Immutable {
			immutable = append(immutable, claim{path: set.Path, term: term})
		}
		for _, entry := range set.Canonical {
			canonical := Key(entry.Term)
			add := func(term string) {
				key := Key(term)
				if _, seen := mapped[key]; !seen {
					order = append(order, key)
				}
				mapped[key] = append(mapped[key], claim{path: set.Path, term: term, canonical: canonical})
			}
			add(entry.Term)
			for _, variant := range entry.Variants {
				add(variant)
			}
		}
	}

	for _, im := range immutable {
		if found := mapped[Key(im.term)]; len(found) > 0 {
			return fmt.Errorf("vocabulary conflict: %q is Immutable in %s but maps to canonical %q in %s",
				im.term, im.path, found[0].canonical, found[0].path)
		}
	}
	for _, key := range order {
		found := mapped[key]
		for _, other := range found[1:] {
			if other.canonical != found[0].canonical {
				return fmt.Errorf("vocabulary conflict: %q maps to canonical %q in %s and to canonical %q in %s",
					found[0].term, found[0].canonical, found[0].path, other.canonical, other.path)
			}
		}
	}
	return nil
}
