package cogload

import (
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	cfCondBranchWeight  = 1.0
	cfCondNestingWeight = 1.0
	cfElseBranchWeight  = 1.0
	cfRetryLoopWeight   = 1.5
	cfParallelOpWeight  = 1.5

	stFromToWeight       = 1.5
	stToStateWeight      = 1.5
	stEarsWhileWeight    = 1.0
	stLifecycleOpWeight  = 1.0
	stCyclicReturnWeight = 1.0

	eiDirectedEdgeWeight   = 1.5
	eiRelayHandoffWeight   = 1.5
	eiActorSystemAltWeight = 1.0
	eiTopologyFanBonus     = 1.5

	diagramPresentFactor = 0.5
	diagramAbsentFactor  = 1.0
)

// DiagrammableProseDensity summarizes Diagrammable Prose Density for a Document
// or Section.
type DiagrammableProseDensity struct {
	// Available reports whether both spaCy and GLiNER were available. When false,
	// Reason says why, and the other fields are zero.
	Available bool
	// Reason is why the metric is unavailable.
	Reason string
	// Value is the density per 100 Words: (Score / Words) * 100, or 0 when Words == 0.
	Value float64
	// Score is the total weighted score after the Section diagram-presence factor.
	Score float64
	// RawScore is the total weighted score before the Section diagram-presence factor.
	RawScore float64
	// ControlFlowUnits is the gated count of Control-Flow structural units.
	ControlFlowUnits int
	// StateTransitionUnits is the gated count of State-Transition structural units.
	StateTransitionUnits int
	// EntityInteractionUnits is the gated count of Directed Entity-Interaction structural units.
	EntityInteractionUnits int
	// Diagrams is the number of existing visual diagrams in this scope.
	Diagrams int
	// DiagramFreeSections is the count of prose-bearing Sections with zero diagrams.
	// Populated on Document.
	DiagramFreeSections int
	// DensestBlock is the Prose Block with the highest attenuated Score (first
	// wins a tie), or nil when no Prose Block has a positive Score. Populated on Document.
	DensestBlock *DensestDiagrammableBlock
	// DensestSection is the Section with the highest attenuated Score (first wins
	// a tie), or nil when no Section has a positive Score. Populated on Document.
	DensestSection *DensestDiagrammableSection
}

// BlockDiagrammableProse summarizes Diagrammable Prose Density for one Prose Block.
type BlockDiagrammableProse struct {
	Available              bool
	Reason                 string
	Value                  float64
	Score                  float64
	RawScore               float64
	ControlFlowUnits       int
	StateTransitionUnits   int
	EntityInteractionUnits int
}

// DensestDiagrammableBlock is the Prose Block with the highest attenuated
// Diagrammable Prose Score.
type DensestDiagrammableBlock struct {
	Score                  float64
	Value                  float64
	ControlFlowUnits       int
	StateTransitionUnits   int
	EntityInteractionUnits int
	Line                   int
	Text                   string
}

// DensestDiagrammableSection is the Section with the highest attenuated
// Diagrammable Prose Score.
type DensestDiagrammableSection struct {
	Title    string
	Line     int
	Score    float64
	Value    float64
	Diagrams int
}

// diagrammableAxisCounts tracks per-axis structural units and unattenuated
// scores for a Prose Block or sibling listGroup.
type diagrammableAxisCounts struct {
	ControlFlowUnits       int
	StateTransitionUnits   int
	EntityInteractionUnits int
	CFScore                float64
	STScore                float64
	EIScore                float64
}

func (c *diagrammableAxisCounts) add(other diagrammableAxisCounts) {
	c.ControlFlowUnits += other.ControlFlowUnits
	c.StateTransitionUnits += other.StateTransitionUnits
	c.EntityInteractionUnits += other.EntityInteractionUnits
	c.CFScore += other.CFScore
	c.STScore += other.STScore
	c.EIScore += other.EIScore
}

func (c diagrammableAxisCounts) rawScore() float64 {
	return c.CFScore + c.STScore + c.EIScore
}

func (c diagrammableAxisCounts) totalUnits() int {
	return c.ControlFlowUnits + c.StateTransitionUnits + c.EntityInteractionUnits
}

func unavailableDiagrammableProse(reason string) DiagrammableProseDensity {
	return DiagrammableProseDensity{Reason: reason}
}

func unavailableBlockDiagrammableProse(reason string) BlockDiagrammableProse {
	return BlockDiagrammableProse{Reason: reason}
}

func (w *walker) markDiagrammableProseUnavailable(reason string) {
	w.result.DiagrammableProse = unavailableDiagrammableProse(reason)
	for i := range w.result.Sections {
		w.result.Sections[i].DiagrammableProse = unavailableDiagrammableProse(reason)
	}
	for i := range w.result.Blocks {
		w.result.Blocks[i].DiagrammableProse = unavailableBlockDiagrammableProse(reason)
	}
}

// spacyGlinerAvailability reports whether both spaCy and GLiNER are available
// for a strict ADR 0002 metric, and the unavailability reason when false.
func (w *walker) spacyGlinerAvailability() (bool, string) {
	if !w.syntaxParsed {
		reason := w.syntaxReason
		if reason == "" {
			reason = defaultSyntaxReason
		}
		return false, reason
	}
	caps := w.result.SyntaxCapabilities
	if caps.Spacy.Available && caps.Gliner.Available {
		return true, ""
	}
	var reasons []string
	if !caps.Spacy.Available {
		reason := caps.Spacy.Reason
		if reason == "" {
			reason = "spaCy capability is unavailable"
		}
		reasons = append(reasons, "spaCy: "+reason)
	}
	if !caps.Gliner.Available {
		reason := caps.Gliner.Reason
		if reason == "" {
			reason = "GLiNER capability is unavailable"
		}
		reasons = append(reasons, "GLiNER: "+reason)
	}
	return false, strings.Join(reasons, "; ")
}

func sentenceControlFlowCounts(cf ControlFlow) (int, float64) {
	nesting := max(0, cf.MaxCondDepth-1)
	units := cf.CondClauses + nesting + cf.ElseBranches + cf.RetryLoops + cf.ParallelOps
	score := cfCondBranchWeight*float64(cf.CondClauses) +
		cfCondNestingWeight*float64(nesting) +
		cfElseBranchWeight*float64(cf.ElseBranches) +
		cfRetryLoopWeight*float64(cf.RetryLoops) +
		cfParallelOpWeight*float64(cf.ParallelOps)
	return units, score
}

type stEventKind uint8

const (
	stEventFromTo stEventKind = iota + 1
	stEventToState
	stEventEarsWhile
	stEventLifecycleOp
)

type resolvedSTEvent struct {
	kind      stEventKind
	offset    int
	fromState string
	toState   string
	isExit    bool
}

func looksNumericStateToken(text string) bool {
	text = strings.TrimSpace(strings.TrimLeft(text, "`"))
	if text == "" {
		return true
	}
	r0, size0 := utf8.DecodeRuneInString(text)
	if unicode.IsNumber(r0) {
		return true
	}
	if len(text) > size0 {
		r1, _ := utf8.DecodeRuneInString(text[size0:])
		if unicode.IsNumber(r1) {
			switch r0 {
			case '$', '+', '-', '−', '~', '<', '>', 'v', 'V', '€', '£', '¥':
				return true
			}
		}
	}
	return false
}

func isNonStateArtifact(text string) bool {
	if text == "" || strings.HasPrefix(text, "-") || strings.Contains(text, "://") {
		return true
	}
	return strings.ContainsAny(text, "/\\.:=()[]{},;?&*@#%!'\"")
}

// isStateLikeToken reports whether a resolved token looks like a named state
// identifier: an uppercase state token (e.g. OPEN, HALF_OPEN, DEAD_LETTER) or
// a Code Span containing an uppercase or lowercase snake_case state token.
func isStateLikeToken(text string, isCodeSpan bool) bool {
	if looksNumericStateToken(text) || isNonStateArtifact(text) || len(text) < 2 {
		return false
	}
	if text[len(text)-1] == '-' {
		return false
	}
	c0 := text[0]
	if c0 >= 'A' && c0 <= 'Z' {
		upperCount := 0
		for i := 0; i < len(text); i++ {
			ch := text[i]
			switch {
			case ch >= 'A' && ch <= 'Z':
				upperCount++
			case (ch >= '0' && ch <= '9') || ch == '_' || ch == '-':
			default:
				return false
			}
		}
		return upperCount >= 2
	}
	if isCodeSpan && c0 >= 'a' && c0 <= 'z' {
		hasUnderscore := false
		letterCount := 0
		for i := 0; i < len(text); i++ {
			ch := text[i]
			switch {
			case ch >= 'a' && ch <= 'z':
				letterCount++
			case ch == '_':
				hasUnderscore = true
			case ch >= '0' && ch <= '9':
			default:
				return false
			}
		}
		return hasUnderscore && letterCount >= 2
	}
	return false
}

// isToStateToken accepts standard state tokens plus single-word lowercase
// Code Span identifiers (e.g. `idle`, `running`) for explicit to/into targets.
func isToStateToken(text string, isCodeSpan bool) bool {
	if isStateLikeToken(text, isCodeSpan) {
		return true
	}
	if !isCodeSpan || looksNumericStateToken(text) || isNonStateArtifact(text) || len(text) < 2 {
		return false
	}
	if text[len(text)-1] == '-' || text[0] < 'a' || text[0] > 'z' {
		return false
	}
	for i := range len(text) {
		ch := text[i]
		switch {
		case (ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9') || ch == '_' || ch == '-':
		default:
			return false
		}
	}
	return true
}

func normalizeStateName(text string) string {
	return strings.ToUpper(strings.TrimSpace(text))
}

func sentenceStateTransitionEvents(s *Sentence) []resolvedSTEvent {
	st := s.StateTransitions
	total := len(st.FromTo) + len(st.ToState) + len(st.EarsWhile) + len(st.LifecycleOps)
	if total == 0 {
		return nil
	}
	events := make([]resolvedSTEvent, 0, total)
	for _, item := range st.FromTo {
		fromText, _, okFrom := s.resolveSyntaxSpan(item.From)
		toText, _, okTo := s.resolveSyntaxSpan(item.To)
		if !okFrom || !okTo {
			continue
		}
		if looksNumericStateToken(fromText) || looksNumericStateToken(toText) ||
			isNonStateArtifact(fromText) || isNonStateArtifact(toText) {
			continue
		}
		fromNorm := normalizeStateName(fromText)
		toNorm := normalizeStateName(toText)
		if fromNorm == "" || toNorm == "" || fromNorm == toNorm {
			continue
		}
		events = append(events, resolvedSTEvent{
			kind:      stEventFromTo,
			offset:    item.From.Start,
			fromState: fromNorm,
			toState:   toNorm,
		})
	}
	for _, item := range st.ToState {
		toText, isCode, ok := s.resolveSyntaxSpan(item.To)
		if !ok || !isToStateToken(toText, isCode) {
			continue
		}
		events = append(events, resolvedSTEvent{
			kind:    stEventToState,
			offset:  item.To.Start,
			toState: normalizeStateName(toText),
		})
	}
	for _, item := range st.EarsWhile {
		stateText, isCode, ok := s.resolveSyntaxSpan(item.State)
		if !ok || !isStateLikeToken(stateText, isCode) {
			continue
		}
		events = append(events, resolvedSTEvent{
			kind:    stEventEarsWhile,
			offset:  item.State.Start,
			toState: normalizeStateName(stateText),
		})
	}
	for _, item := range st.LifecycleOps {
		stateText, isCode, ok := s.resolveSyntaxSpan(item.State)
		if !ok || !isStateLikeToken(stateText, isCode) {
			continue
		}
		events = append(events, resolvedSTEvent{
			kind:    stEventLifecycleOp,
			offset:  item.State.Start,
			toState: normalizeStateName(stateText),
			isExit:  item.Exit,
		})
	}
	sort.SliceStable(events, func(i, j int) bool {
		return events[i].offset < events[j].offset
	})
	return events
}

type stEdge struct {
	from string
	to   string
}

type stCycleTracker struct {
	seenStates      map[string]struct{}
	seenTransitions map[stEdge]struct{}
	lastState       string
}

func newSTCycleTracker() *stCycleTracker {
	return &stCycleTracker{
		seenStates:      make(map[string]struct{}),
		seenTransitions: make(map[stEdge]struct{}),
	}
}

func scoreStateTransitionEvents(events []resolvedSTEvent, tracker *stCycleTracker) (int, float64) {
	var units int
	var score float64
	for _, ev := range events {
		switch ev.kind {
		case stEventFromTo:
			units++
			score += stFromToWeight
			edge := stEdge{from: ev.fromState, to: ev.toState}
			_, seenTarget := tracker.seenStates[ev.toState]
			_, seenEdge := tracker.seenTransitions[edge]
			if seenTarget && !seenEdge && tracker.lastState != ev.toState {
				units++
				score += stCyclicReturnWeight
			}
			tracker.seenTransitions[edge] = struct{}{}
			tracker.seenStates[ev.fromState] = struct{}{}
			tracker.seenStates[ev.toState] = struct{}{}
			tracker.lastState = ev.toState
		case stEventToState:
			units++
			score += stToStateWeight
			if _, seen := tracker.seenStates[ev.toState]; seen && tracker.lastState != ev.toState {
				units++
				score += stCyclicReturnWeight
			}
			tracker.seenStates[ev.toState] = struct{}{}
			tracker.lastState = ev.toState
		case stEventEarsWhile:
			units++
			score += stEarsWhileWeight
		case stEventLifecycleOp:
			units++
			score += stLifecycleOpWeight
			if ev.isExit {
				tracker.seenStates[ev.toState] = struct{}{}
				tracker.lastState = ""
			} else {
				if _, seen := tracker.seenStates[ev.toState]; seen && tracker.lastState != ev.toState {
					units++
					score += stCyclicReturnWeight
				}
				tracker.seenStates[ev.toState] = struct{}{}
				tracker.lastState = ev.toState
			}
		}
	}
	return units, score
}

type entityRole uint8

const (
	entityRoleUnknown entityRole = iota
	entityRoleActor
	entityRoleSystem
)

func classifyEntityRole(label string) entityRole {
	switch strings.ToLower(strings.TrimSpace(label)) {
	case "actor":
		return entityRoleActor
	case "software system", "service", "platform", "architectural layer":
		return entityRoleSystem
	default:
		return entityRoleUnknown
	}
}

type eiEdge struct {
	fromKey string
	toKey   string
}

type eiPredicateTurn struct {
	edges     []eiEdge
	hasActor  bool
	hasSystem bool
}

func (t eiPredicateTurn) role() entityRole {
	if t.hasActor && !t.hasSystem {
		return entityRoleActor
	}
	if t.hasSystem && !t.hasActor {
		return entityRoleSystem
	}
	return entityRoleUnknown
}

type eiSentenceRecord struct {
	turns []eiPredicateTurn
}

type eiEdgeKey struct {
	from string
	to   string
}

type eiTracker struct {
	seenEdges           map[eiEdgeKey]struct{}
	distinctEntities    map[string]struct{}
	prevSentenceTargets map[string]struct{}
	prevTurnRole        entityRole
	roleTransitions     int
	fanBonusAwarded     bool
}

func newEITracker() *eiTracker {
	return &eiTracker{
		seenEdges:        make(map[eiEdgeKey]struct{}),
		distinctEntities: make(map[string]struct{}),
	}
}

func collectEntityRoles(blocks []Block, indices []int) map[string]entityRole {
	roles := make(map[string]entityRole)
	for _, bi := range indices {
		for si := range blocks[bi].Sentences {
			for _, m := range blocks[bi].Sentences[si].entityMentions {
				role := classifyEntityRole(m.label)
				if role == entityRoleUnknown {
					continue
				}
				key := entityFoldKey(m.name)
				if existing, ok := roles[key]; !ok || (existing != entityRoleActor && role == entityRoleActor) {
					roles[key] = role
				}
			}
		}
	}
	return roles
}

func validSyntaxSpan(sp SyntaxSpan, textLen int) bool {
	return sp.Start >= 0 && sp.End > sp.Start && sp.End <= textLen
}

func bindSpanEntity(sp SyntaxSpan, mentions []entityMention, textLen int) (entityMention, bool) {
	if !validSyntaxSpan(sp, textLen) {
		return entityMention{}, false
	}
	var best entityMention
	bestOverlap := 0
	for _, m := range mentions {
		ovStart := max(m.start, sp.Start)
		ovEnd := min(m.end, sp.End)
		overlap := ovEnd - ovStart
		if overlap > bestOverlap {
			bestOverlap = overlap
			best = m
		}
	}
	return best, bestOverlap > 0
}

func bindSpanEntities(spans []SyntaxSpan, mentions []entityMention, textLen int) []entityMention {
	var matched []entityMention
	for _, sp := range spans {
		if !validSyntaxSpan(sp, textLen) {
			continue
		}
		for _, m := range mentions {
			if m.start < sp.End && sp.Start < m.end {
				matched = append(matched, m)
			}
		}
	}
	return matched
}

func subjectEntityMention(mentions []entityMention, subject *SyntaxSpan, textLen int) *entityMention {
	if subject == nil {
		return nil
	}
	if m, ok := bindSpanEntity(*subject, mentions, textLen); ok {
		return &m
	}
	return nil
}

func resolveSentenceBlockEI(sentences []Sentence, roleMap map[string]entityRole, prevTarget, prevSubject *entityMention) ([]eiSentenceRecord, *entityMention, *entityMention) {
	records := make([]eiSentenceRecord, len(sentences))
	for si := range sentences {
		s := &sentences[si]
		textLen := utf8.RuneCountInString(s.syntaxText)
		var turns []eiPredicateTurn
		groupToTurn := make(map[int]int)
		var curLastTarget, curLastSubject *entityMention

		for _, inter := range s.EntityInteractions {
			var subj entityMention
			if inter.SubjectPronoun {
				switch {
				case prevTarget != nil:
					subj = *prevTarget
				case prevSubject != nil:
					subj = *prevSubject
				default:
					continue
				}
			} else if inter.SubjectSpan != nil {
				m, ok := bindSpanEntity(*inter.SubjectSpan, s.entityMentions, textLen)
				if !ok {
					continue
				}
				subj = m
			} else {
				continue
			}

			fromKey := entityFoldKey(subj.name)
			seenTargets := make(map[string]struct{})
			var targets []entityMention
			for _, candidate := range bindSpanEntities(inter.ObjectSpans, s.entityMentions, textLen) {
				toKey := entityFoldKey(candidate.name)
				if toKey == fromKey {
					continue
				}
				if _, dup := seenTargets[toKey]; dup {
					continue
				}
				seenTargets[toKey] = struct{}{}
				targets = append(targets, candidate)
			}
			for _, candidate := range bindSpanEntities(inter.RecipientSpans, s.entityMentions, textLen) {
				toKey := entityFoldKey(candidate.name)
				if toKey == fromKey {
					continue
				}
				if _, dup := seenTargets[toKey]; dup {
					continue
				}
				seenTargets[toKey] = struct{}{}
				targets = append(targets, candidate)
			}
			if len(targets) == 0 {
				continue
			}

			subjCopy := subj
			curLastSubject = &subjCopy
			fromRole := classifyEntityRole(subj.label)
			if fromRole == entityRoleUnknown {
				fromRole = roleMap[fromKey]
			}

			turnIdx := -1
			if inter.PredicateGroup > 0 {
				if existing, ok := groupToTurn[inter.PredicateGroup]; ok {
					turnIdx = existing
				}
			}
			if turnIdx < 0 {
				turnIdx = len(turns)
				turns = append(turns, eiPredicateTurn{})
				if inter.PredicateGroup > 0 {
					groupToTurn[inter.PredicateGroup] = turnIdx
				}
			}
			switch fromRole {
			case entityRoleActor:
				turns[turnIdx].hasActor = true
			case entityRoleSystem:
				turns[turnIdx].hasSystem = true
			}
			for _, tgt := range targets {
				turns[turnIdx].edges = append(turns[turnIdx].edges, eiEdge{
					fromKey: fromKey,
					toKey:   entityFoldKey(tgt.name),
				})
				tgtCopy := tgt
				curLastTarget = &tgtCopy
			}
		}

		records[si] = eiSentenceRecord{turns: turns}
		prevTarget = curLastTarget
		if curLastSubject != nil {
			prevSubject = curLastSubject
		} else {
			prevSubject = subjectEntityMention(s.entityMentions, s.NsubjSpan, textLen)
		}
	}
	return records, prevTarget, prevSubject
}

func scoreEISentences(records []eiSentenceRecord, tracker *eiTracker) (int, float64) {
	if len(records) == 0 {
		return 0, 0
	}
	units := 0
	score := 0.0
	for _, rec := range records {
		if len(rec.turns) == 0 {
			tracker.prevSentenceTargets = nil
			continue
		}
		curTargets := make(map[string]struct{})
		relayedSubjects := make(map[string]struct{})
		for _, turn := range rec.turns {
			for _, edge := range turn.edges {
				key := eiEdgeKey{from: edge.fromKey, to: edge.toKey}
				if _, exists := tracker.seenEdges[key]; !exists {
					tracker.seenEdges[key] = struct{}{}
					units++
					score += eiDirectedEdgeWeight
				}
				tracker.distinctEntities[edge.fromKey] = struct{}{}
				tracker.distinctEntities[edge.toKey] = struct{}{}
				curTargets[edge.toKey] = struct{}{}

				if _, inPrev := tracker.prevSentenceTargets[edge.fromKey]; inPrev {
					if _, relayed := relayedSubjects[edge.fromKey]; !relayed {
						relayedSubjects[edge.fromKey] = struct{}{}
						units++
						score += eiRelayHandoffWeight
					}
				}

				if !tracker.fanBonusAwarded && len(tracker.distinctEntities) >= 3 && len(tracker.seenEdges) >= 2 {
					tracker.fanBonusAwarded = true
					units++
					score += eiTopologyFanBonus
				}
			}

			role := turn.role()
			if role != entityRoleUnknown && tracker.prevTurnRole != entityRoleUnknown && role != tracker.prevTurnRole {
				tracker.roleTransitions++
				if tracker.roleTransitions >= 2 {
					units++
					score += eiActorSystemAltWeight
				}
			}
			tracker.prevTurnRole = role
		}
		tracker.prevSentenceTargets = curTargets
	}
	return units, score
}

// passesCompoundingGate reports whether structural units across the three axes
// satisfy the minimum structural mass gate (spec §3.2):
//  1. Any single axis has >= 2 structural units, OR
//  2. At least 2 distinct axes each have >= 1 unit and total units >= 3.
func passesCompoundingGate(cf, st, ei int) bool {
	if cf >= 2 || st >= 2 || ei >= 2 {
		return true
	}
	activeAxes := 0
	if cf >= 1 {
		activeAxes++
	}
	if st >= 1 {
		activeAxes++
	}
	if ei >= 1 {
		activeAxes++
	}
	return activeAxes >= 2 && cf+st+ei >= 3
}

func (w *walker) measureDiagrammableProse() {
	if ok, reason := w.spacyGlinerAvailability(); !ok {
		w.markDiagrammableProseUnavailable(reason)
		return
	}

	blocks := w.result.Blocks
	sections := w.result.Sections

	type listGroupAggregate struct {
		totals            diagrammableAxisCounts
		distinctItems     map[int]struct{}
		contributingItems map[int]struct{}
		blockIndices      []int
	}

	rawCounts := make([]diagrammableAxisCounts, len(blocks))
	blockSTEvents := make([][]resolvedSTEvent, len(blocks))
	groups := make(map[int]*listGroupAggregate)

	for bi := range blocks {
		block := &blocks[bi]
		var bc diagrammableAxisCounts
		var stEvents []resolvedSTEvent
		for si := range block.Sentences {
			units, score := sentenceControlFlowCounts(block.Sentences[si].ControlFlow)
			bc.ControlFlowUnits += units
			bc.CFScore += score
			stEvents = append(stEvents, sentenceStateTransitionEvents(&block.Sentences[si])...)
		}
		blockSTEvents[bi] = stEvents
		if len(stEvents) > 0 {
			stUnits, stScore := scoreStateTransitionEvents(stEvents, newSTCycleTracker())
			bc.StateTransitionUnits = stUnits
			bc.STScore = stScore
		}
		roleMap := collectEntityRoles(blocks, []int{bi})
		eiRecords, _, _ := resolveSentenceBlockEI(block.Sentences, roleMap, nil, nil)
		if len(eiRecords) > 0 {
			eiUnits, eiScore := scoreEISentences(eiRecords, newEITracker())
			bc.EntityInteractionUnits = eiUnits
			bc.EIScore = eiScore
		}
		rawCounts[bi] = bc
		if block.Kind == KindListItem && block.listGroup > 0 {
			g := groups[block.listGroup]
			if g == nil {
				g = &listGroupAggregate{
					distinctItems:     make(map[int]struct{}),
					contributingItems: make(map[int]struct{}),
				}
				groups[block.listGroup] = g
			}
			g.blockIndices = append(g.blockIndices, bi)
			g.totals.add(bc)
			if block.listItem > 0 {
				g.distinctItems[block.listItem] = struct{}{}
				if bc.totalUnits() > 0 {
					g.contributingItems[block.listItem] = struct{}{}
				}
			}
		}
	}

	// Resolve and score state transitions and entity interactions in group
	// context across sibling list_item Prose Blocks BEFORE deciding listGroup
	// eligibility, so cross-bullet pronoun resolution (e.g. "- A calls B." /
	// "- It calls C."), relays, cyclic returns, actor<->system alternations,
	// and fan bonuses are captured cleanly.
	for _, g := range groups {
		if len(g.distinctItems) < 2 {
			continue
		}
		stTracker := newSTCycleTracker()
		eiTracker := newEITracker()
		groupRoles := collectEntityRoles(blocks, g.blockIndices)
		var prevTarget, prevSubject *entityMention
		groupCounts := make([]diagrammableAxisCounts, len(g.blockIndices))
		groupContributing := make(map[int]struct{})
		var recomputed diagrammableAxisCounts
		for idx, bi := range g.blockIndices {
			bc := rawCounts[bi]
			if len(blockSTEvents[bi]) > 0 {
				stUnits, stScore := scoreStateTransitionEvents(blockSTEvents[bi], stTracker)
				bc.StateTransitionUnits = stUnits
				bc.STScore = stScore
			}
			var records []eiSentenceRecord
			records, prevTarget, prevSubject = resolveSentenceBlockEI(blocks[bi].Sentences, groupRoles, prevTarget, prevSubject)
			eiUnits, eiScore := scoreEISentences(records, eiTracker)
			bc.EntityInteractionUnits = eiUnits
			bc.EIScore = eiScore
			groupCounts[idx] = bc
			recomputed.add(bc)
			if bc.totalUnits() > 0 && blocks[bi].listItem > 0 {
				groupContributing[blocks[bi].listItem] = struct{}{}
			}
		}
		if len(groupContributing) >= 2 {
			for idx, bi := range g.blockIndices {
				rawCounts[bi] = groupCounts[idx]
			}
			g.contributingItems = groupContributing
			g.totals = recomputed
		}
	}
	// Evaluate the structural compounding gate per Prose Block, or collectively
	// across sibling list_item Prose Blocks sharing a Markdown listGroup when at
	// least two distinct sibling listItems contribute structural units.
	gatedCounts := make([]diagrammableAxisCounts, len(blocks))
	for bi := range blocks {
		block := &blocks[bi]
		gateTarget := rawCounts[bi]
		if block.Kind == KindListItem && block.listGroup > 0 {
			if g := groups[block.listGroup]; g != nil && len(g.contributingItems) >= 2 {
				gateTarget = g.totals
			}
		}
		if passesCompoundingGate(
			gateTarget.ControlFlowUnits,
			gateTarget.StateTransitionUnits,
			gateTarget.EntityInteractionUnits,
		) {
			gatedCounts[bi] = rawCounts[bi]
		}
	}

	doc := DiagrammableProseDensity{
		Available:           true,
		Diagrams:            w.result.Diagrams,
		DiagramFreeSections: w.result.DiagramFreeSections,
	}

	for bi := range blocks {
		block := &blocks[bi]
		sec := &sections[block.Section]
		factor := diagramAbsentFactor
		if sec.Diagrams > 0 {
			factor = diagramPresentFactor
		}

		c := gatedCounts[bi]
		raw := c.rawScore()
		score := raw * factor
		density := 0.0
		if block.Words > 0 {
			density = (score / float64(block.Words)) * 100
		}

		block.DiagrammableProse = BlockDiagrammableProse{
			Available:              true,
			Value:                  density,
			Score:                  score,
			RawScore:               raw,
			ControlFlowUnits:       c.ControlFlowUnits,
			StateTransitionUnits:   c.StateTransitionUnits,
			EntityInteractionUnits: c.EntityInteractionUnits,
		}

		sec.DiagrammableProse.ControlFlowUnits += c.ControlFlowUnits
		sec.DiagrammableProse.StateTransitionUnits += c.StateTransitionUnits
		sec.DiagrammableProse.EntityInteractionUnits += c.EntityInteractionUnits
		sec.DiagrammableProse.RawScore += raw
		sec.DiagrammableProse.Score += score

		if score > 0 && (doc.DensestBlock == nil || score > doc.DensestBlock.Score) {
			doc.DensestBlock = &DensestDiagrammableBlock{
				Score:                  score,
				Value:                  density,
				ControlFlowUnits:       c.ControlFlowUnits,
				StateTransitionUnits:   c.StateTransitionUnits,
				EntityInteractionUnits: c.EntityInteractionUnits,
				Line:                   block.Line,
				Text:                   block.opening,
			}
		}
	}

	for si := range sections {
		sec := &sections[si]
		sec.DiagrammableProse.Available = true
		sec.DiagrammableProse.Diagrams = sec.Diagrams
		if sec.Words > 0 {
			sec.DiagrammableProse.Value = (sec.DiagrammableProse.Score / float64(sec.Words)) * 100
		}

		doc.ControlFlowUnits += sec.DiagrammableProse.ControlFlowUnits
		doc.StateTransitionUnits += sec.DiagrammableProse.StateTransitionUnits
		doc.EntityInteractionUnits += sec.DiagrammableProse.EntityInteractionUnits
		doc.RawScore += sec.DiagrammableProse.RawScore
		doc.Score += sec.DiagrammableProse.Score

		if sec.DiagrammableProse.Score > 0 && (doc.DensestSection == nil || sec.DiagrammableProse.Score > doc.DensestSection.Score) {
			doc.DensestSection = &DensestDiagrammableSection{
				Title:    sec.Title,
				Line:     sec.Line,
				Score:    sec.DiagrammableProse.Score,
				Value:    sec.DiagrammableProse.Value,
				Diagrams: sec.Diagrams,
			}
		}
	}

	if w.result.Words > 0 {
		doc.Value = (doc.Score / float64(w.result.Words)) * 100
	}
	w.result.DiagrammableProse = doc
}
