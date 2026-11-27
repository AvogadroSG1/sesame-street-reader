package vocabulary

import "fmt"

// claim is one place a term is listed: an Immutable Term, a Canonical
// Preferred Term or variant, or an Entity name or alias.
type claim struct {
	path      string
	term      string
	canonical string // Key of the canonical term or Entity; "" for an Immutable Term
}

// checkConflicts runs on the Sets in effect, after overrides. Terms are compared
// ignoring case. It reports conflicts between Immutable Terms and Canonical
// Preferred Terms, divergent canonical mappings, overlapping Entity spellings,
// and Entity spellings suppressed by entity_ignore.
func checkConflicts(sets []Set) error {
	var immutable []claim
	mapped := map[string][]claim{}
	var order []string // keys of mapped, in first-seen order
	entityMapped := map[string][]claim{}
	var entityOrder []string
	var entityIgnore []claim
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
		for _, entity := range set.Entities {
			canonical := Key(entity.Name)
			addEntity := func(term string) {
				key := Key(term)
				if _, seen := entityMapped[key]; !seen {
					entityOrder = append(entityOrder, key)
				}
				entityMapped[key] = append(entityMapped[key], claim{
					path: set.Path, term: term, canonical: canonical,
				})
			}
			addEntity(entity.Name)
			for _, alias := range entity.Aliases {
				addEntity(alias)
			}
		}
		for _, term := range set.EntityIgnore {
			entityIgnore = append(entityIgnore, claim{path: set.Path, term: term})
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
	for _, key := range entityOrder {
		found := entityMapped[key]
		for _, other := range found[1:] {
			if other.canonical != found[0].canonical {
				return entityConflict(found[0], other)
			}
		}
	}
	for _, ignored := range entityIgnore {
		if found := entityMapped[Key(ignored.term)]; len(found) > 0 {
			return entityIgnoreConflict(found[0], ignored)
		}
	}
	return nil
}
func entityConflict(first, second claim) error {
	if first.path == second.path {
		return fmt.Errorf("vocabulary conflict: Entity spelling %q maps to canonical Entity %q and Entity %q within %s",
			first.term, first.canonical, second.canonical, first.path)
	}
	return fmt.Errorf("vocabulary conflict: Entity spelling %q maps to canonical Entity %q in %s and canonical Entity %q in %s",
		first.term, first.canonical, first.path, second.canonical, second.path)
}

func entityIgnoreConflict(entity, ignored claim) error {
	if entity.path == ignored.path {
		return fmt.Errorf("vocabulary conflict: Entity spelling %q for canonical Entity %q also appears in entity_ignore within %s",
			entity.term, entity.canonical, entity.path)
	}
	return fmt.Errorf("vocabulary conflict: Entity spelling %q for canonical Entity %q in %s also appears in entity_ignore in %s",
		entity.term, entity.canonical, entity.path, ignored.path)
}
