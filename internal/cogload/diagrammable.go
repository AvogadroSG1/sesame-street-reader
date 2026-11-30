package cogload

import "strings"

const (
	cfCondBranchWeight  = 1.0
	cfCondNestingWeight = 1.0
	cfElseBranchWeight  = 1.0
	cfRetryLoopWeight   = 1.5
	cfParallelOpWeight  = 1.5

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
// scores for a Prose Block or sibling listGroup. StateTransition and
// EntityInteraction fields are populated by subsequent slices (ssr-b8o.4 and ssr-b8o.5).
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
		contributingItems map[int]struct{}
	}

	rawCounts := make([]diagrammableAxisCounts, len(blocks))
	groups := make(map[int]*listGroupAggregate)

	for bi := range blocks {
		block := &blocks[bi]
		var bc diagrammableAxisCounts
		for si := range block.Sentences {
			units, score := sentenceControlFlowCounts(block.Sentences[si].ControlFlow)
			bc.ControlFlowUnits += units
			bc.CFScore += score
		}
		rawCounts[bi] = bc
		if block.Kind == KindListItem && block.listGroup > 0 {
			g := groups[block.listGroup]
			if g == nil {
				g = &listGroupAggregate{contributingItems: make(map[int]struct{})}
				groups[block.listGroup] = g
			}
			g.totals.add(bc)
			if bc.totalUnits() > 0 && block.listItem > 0 {
				g.contributingItems[block.listItem] = struct{}{}
			}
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
