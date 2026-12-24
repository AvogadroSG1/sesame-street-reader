package calibration

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

type neutralityRule struct {
	category string
	re       *regexp.Regexp
}

var (
	numericMetricCueRe = regexp.MustCompile(
		`\b(?:` +
			`mean[\s_-]+sentence[\s_-]+length|` +
			`max(?:imum)?[\s_-]+sentence[\s_-]+length|` +
			`flesch[\s_-]+kincaid(?:[\s_-]+grade)?|` +
			`(?:(?:mean|max(?:imum)?)[\s_-]+)?paragraph[\s_-]+length(?:\.(?:mean|max))?|` +
			`measure[\s-]+of[\s-]+textual[\s-]+lexical[\s-]+diversity|` +
			`lexical[\s_-]+diversity|` +
			`nominalization(?:s|[\s_-]+density)?|` +
			`(?:mean[\s_-]+)?t[\s_-]+unit[\s_-]+length|` +
			`clauses[\s_-]+per[\s_-]+t[\s_-]+unit|` +
			`(?:requirement[\s/_-]+)?action[\s_-]+density(?:[\s_-]+per[\s_-]+sentence)?|` +
			`list[\s_-]+as[\s_-]+prose(?:(?:[\s/_-]+enumeration)?[\s_-]+density)?|` +
			`enumeration[\s_-]+density|` +
			`entity[\s/_-]+layer[\s_-]+churn(?:\.(?:mean_distinct_entities|transition_rate))?|` +
			`entity[\s_-]+churn|` +
			`mean[\s_-]+distinct[\s_-]+entities|` +
			`prose[\s_-]+comparison(?:(?:[\s_-]+(?:&|and)[\s_-]+pseudo[\s_-]+table)?[\s_-]+density)?|` +
			`pseudo[\s_-]+table[\s_-]+density|` +
			`diagrammable[\s_-]+prose(?:[\s_-]+(?:density|score))?|` +
			`cognitive[\s_-]+load|` +
			`readability(?:[\s_-]+score)?|` +
			`msl|fkg|fkgl|mtld|mltu|mlt|score|grade` +
			`)(?:\s*(?:<=|>=|[<>=:~≤≥])\s*|\s+|-\s*)[+-]?\d+(?:\.\d+)?%?`,
	)

	evaluativeQualityRe = regexp.MustCompile(
		`\b(?:good|bad|better|worse|worst|best|ideal|optimal|recommended|preferred|superior|inferior|poor|cleanest|messy)\b`,
	)

	// evaluativeNeutralFollowWords lists standard engineering terms where an
	// otherwise evaluative word forms a neutral technical compound (e.g. "HTTP
	// 400 Bad Request", "Bad Gateway", "Bad Sector", "Best Effort QoS",
	// "Worst-Case Latency").
	evaluativeNeutralFollowWords = map[string][]string{
		"best":  {"effort"},
		"worst": {"case"},
		"bad": {
			"request", "requests",
			"gateway", "gateways",
			"sector", "sectors",
			"block", "blocks",
			"packet", "packets",
			"checksum", "checksums",
			"descriptor", "descriptors",
			"frame", "frames",
			"certificate", "certificates",
			"signature", "signatures",
		},
	}

	materialGradePrefixes = []string{
		"steel", "stainless", "aluminum", "aluminium", "titanium",
		"brass", "copper", "alloy", "iron", "carbon", "plastic",
		"polymer", "ceramic", "concrete", "lumber", "timber",
		"fuel", "oil", "bolt", "fastener", "marine", "industrial",
		"commercial", "medical", "military", "automotive", "aerospace",
		"optical", "food", "battery", "capacitor",
	}

	materialGradeFollowWords = []string{
		"bolt", "bolts", "screw", "screws", "nut", "nuts",
		"washer", "washers", "stud", "studs", "fastener", "fasteners",
		"steel", "stainless", "aluminum", "aluminium", "titanium", "alloy",
		"pipe", "piping", "tubing", "wire", "cable", "oil", "fuel",
		"concrete", "lumber", "plywood", "chain", "chains",
		"flange", "flanges", "plate", "sheet", "rod", "bar",
	}

	awsS3Prefixes = []string{"amazon", "aws"}

	sampleIDRoleRe = regexp.MustCompile(
		`\bs[1-9]\d*[\s-]+(?:anchors?|baselines?|hotspots?|spectrum|samples?|excerpts?|contrasts?)\b`,
	)

	// prepositionalReadingContext requires reading/writing after prepositions
	// ("for", "of", "on") to pair with a textual/load noun so storage I/O
	// phrases like "Limits on Writing to Shared Storage" or "Limits for Reading
	// from Replicas" remain accepted.
	prepositionalReadingContext = `(?:` +
		`(?:reading|writing)[\s-]+(?:load|level|levels|ease|difficulty|grade|grades|score|scores|complexity|length|posture|style|prose|target|targets)|` +
		`prose(?:[\s-]+(?:length|load|density|complexity|level|grade|score|style))?|` +
		`calibration(?:[\s-]+(?:load|level|grade|score))?|` +
		`readability(?:[\s-]+(?:load|level|grade|score))?|` +
		`(?:sentence|sentences|paragraph|paragraphs)(?:[\s-]+(?:length|load|density|complexity|level|grade|score))?|` +
		`cognitive[\s-]+load(?:[\s-]+(?:level|grade|score))?|` +
		`score|scores` +
		`)`

	contextualNeutralityRules = []neutralityRule{
		{
			category: "prescriptive framing",
			re: regexp.MustCompile(
				`\b(?:prescribed|suggested|default)[\s-]+(?:` +
					`(?:reading|prose|calibration|readability|sentence|sentences|paragraph|paragraphs|cognitive|writing|grade|score)(?:[\s-]+(?:length|load|density|complexity|level|grade))?[\s-]+(?:(?:target|threshold|baseline|limit)[\s-]+values?|targets?|thresholds?|limits?|baselines?|values?|scores?|grades?|levels?|postures?)|` +
					`(?:(?:target|threshold|baseline|limit)[\s-]+values?|targets?|thresholds?|limits?|baselines?|values?|scores?|grades?|levels?|postures?)[\s-]+(?:for|of|on)(?:[\s-]+the)?[\s-]+` + prepositionalReadingContext +
					`)\b`,
			),
		},
		{
			category: "grade-level framing",
			re: regexp.MustCompile(
				`\b(?:grade[\s-]+levels?|\d+(?:st|nd|rd|th)[\s-]+grade)\b`,
			),
		},
		{
			category: "prescriptive/calibration framing",
			re: regexp.MustCompile(
				`\b(?:(?:target|threshold|baseline|limit)[\s-]+values?|target|targets|threshold|thresholds|limit|limits|baseline|baselines|anchor|anchors|hotspot|hotspots|level|levels|grade|grades|difficulty|posture|contrast|band|bands|spectrum)(?:` +
					`[\s-]+(?:for|of|on)(?:[\s-]+the)?[\s-]+` + prepositionalReadingContext + `|` +
					`[\s-]+(?:reading|prose|calibration|readability|sentence|sentences|paragraph|paragraphs|cognitive|writing|score|scores)(?:[\s-]+(?:length|load|density|complexity|level|grade|score))?` +
					`)\b`,
			),
		},
		{
			category: "prescriptive/calibration framing",
			re: regexp.MustCompile(
				`\b(?:(?:reading|prose|calibration|readability|sentence|sentences|paragraph|paragraphs|cognitive|score|scores)` +
					`(?:[\s-]+(?:length|load|density|complexity|readability|grade|level|value|values|range|style|sample|score|scores|metric|metrics|tier|band))?|` +
					`writing[\s-]+(?:length|load|density|complexity|readability|grade|level|style|prose|posture|score|scores|quality))` +
					`[\s-]+(?:(?:target|threshold|baseline|limit)[\s-]+values?|target|targets|threshold|thresholds|limit|limits|baseline|baselines|anchor|anchors|hotspot|hotspots|score|scores|level|levels|grade|grades|difficulty|posture|contrast|band|bands|spectrum)\b`,
			),
		},
		{
			category: "calibration role framing",
			re: regexp.MustCompile(
				`\b(?:` +
					`(?:anchors?|baselines?|hotspots?|spectrum|contrasts?)[\s-]+(?:samples?|excerpts?|passages?)|` +
					`(?:samples?|excerpts?)[\s-]+(?:anchors?|baselines?|hotspots?|spectrum|contrasts?)|` +
					`core[\s-]+spectrum|specialized[\s-]+hotspots?` +
					`)\b`,
			),
		},
		{
			category: "prescriptive/calibration framing",
			re: regexp.MustCompile(
				`\b(?:` +
					`difficulty[\s-]+levels?|` +
					`level[\s-]+of[\s-]+difficulty|` +
					`(?:low|mid|medium|high)[\s-]+(?:reading|cognitive|prose|calibration)[\s-]+load|` +
					`(?:low|mid|medium|high)[\s-]+load[\s-]+(?:prose|reading|writing|samples?|excerpts?|passages?|text)|` +
					`(?:reading|cognitive|prose|calibration)[\s-]+load|` +
					`flesch[\s-]+kincaid` +
					`)\b`,
			),
		},
		{
			category: "reader-effort framing",
			re: regexp.MustCompile(
				`\b(?:` +
					`too[\s-]+(?:easy|hard|dense|heavy|complex|simple|wordy|verbose)|` +
					`(?:easy|easier|hard|harder|difficult)[\s-]+to[\s-]+read|` +
					`like[\s-]+reading|` +
					`(?:easy|easier|hard|harder|difficult|dense|light|heavy|simple|complex|verbose|wordy)[\s-]+(?:prose|reading|writing)|` +
					`walls?[\s-]+of[\s-]+text|` +
					`difficulty` +
					`)\b`,
			),
		},
	}
)

// ValidateMetadataNeutrality validates that a calibration sample's title and
// genre are non-empty and free of evaluative quality judgments, prescriptive
// reading/calibration framing, reader-effort cues, calibration role leaks, and
// numeric metric/score hints. Standalone neutral technical nouns and standard
// engineering compounds (such as "target", "threshold", "limit", "baseline",
// "high load", "bad request", "best effort", "worst-case", or hardware/cloud
// terms like "Amazon S3" and "Grade 8 Bolts") are permitted outside evaluative
// or reading/calibration framing.
func ValidateMetadataNeutrality(title, genre string) error {
	if strings.TrimSpace(title) == "" {
		return errors.New("calibration metadata title must not be empty")
	}
	if strings.TrimSpace(genre) == "" {
		return errors.New("calibration metadata genre must not be empty")
	}

	if err := validateMetadataFieldNeutrality("title", title); err != nil {
		return err
	}
	if err := validateMetadataFieldNeutrality("genre", genre); err != nil {
		return err
	}
	return nil
}

func validateMetadataFieldNeutrality(field, value string) error {
	norm := normalizeMetadataField(value)

	if match := findNumericMetricCueMatch(norm); match != "" {
		return fmt.Errorf("calibration metadata %s contains numeric metric/score cue %q", field, match)
	}
	if match := findEvaluativeQualityMatch(norm); match != "" {
		return fmt.Errorf("calibration metadata %s contains evaluative framing %q", field, match)
	}
	if match := findSampleIDRoleMatch(norm); match != "" {
		return fmt.Errorf("calibration metadata %s contains calibration role framing %q", field, match)
	}
	for _, rule := range contextualNeutralityRules {
		if match := rule.re.FindString(norm); match != "" {
			return fmt.Errorf("calibration metadata %s contains %s %q", field, rule.category, match)
		}
	}
	return nil
}

func normalizeMetadataField(s string) string {
	return strings.Join(strings.Fields(strings.ToLower(s)), " ")
}

func findNumericMetricCueMatch(norm string) string {
	for _, loc := range numericMetricCueRe.FindAllStringIndex(norm, -1) {
		if isMaterialGradeMatch(norm, loc) {
			continue
		}
		return norm[loc[0]:loc[1]]
	}
	return ""
}

func isMaterialGradeMatch(norm string, loc []int) bool {
	match := norm[loc[0]:loc[1]]
	if !strings.HasPrefix(match, "grade") {
		return false
	}
	if hasPrecededWord(norm[:loc[0]], materialGradePrefixes) {
		return true
	}
	return hasFollowedTechnicalWord(norm[loc[1]:], materialGradeFollowWords)
}

func findSampleIDRoleMatch(norm string) string {
	for _, loc := range sampleIDRoleRe.FindAllStringIndex(norm, -1) {
		match := norm[loc[0]:loc[1]]
		if strings.HasPrefix(match, "s3") && hasPrecededWord(norm[:loc[0]], awsS3Prefixes) {
			continue
		}
		return match
	}
	return ""
}

var worstCaseDisallowedAfter = []string{
	"writing", "prose", "reading", "quality", "style", "example", "examples", "sample", "samples", "text", "document",
}

func findEvaluativeQualityMatch(norm string) string {
	for _, loc := range evaluativeQualityRe.FindAllStringIndex(norm, -1) {
		match := norm[loc[0]:loc[1]]
		if words, ok := evaluativeNeutralFollowWords[match]; ok && hasFollowedTechnicalWord(norm[loc[1]:], words) {
			if match == "worst" && isWorstCaseEvaluative(norm[loc[1]:]) {
				return match
			}
			continue
		}
		return match
	}
	return ""
}

func isWorstCaseEvaluative(rest string) bool {
	afterCase := strings.TrimPrefix(strings.TrimLeft(rest, " -"), "case")
	return hasFollowedTechnicalWord(afterCase, worstCaseDisallowedAfter)
}

func hasPrecededWord(prefix string, words []string) bool {
	if len(prefix) == 0 || (prefix[len(prefix)-1] != ' ' && prefix[len(prefix)-1] != '-') {
		return false
	}
	head := prefix[:len(prefix)-1]
	for _, word := range words {
		if !strings.HasSuffix(head, word) {
			continue
		}
		if len(head) == len(word) {
			return true
		}
		b := head[len(head)-len(word)-1]
		if (b < 'a' || b > 'z') && (b < '0' || b > '9') && b != '_' {
			return true
		}
	}
	return false
}

func hasFollowedTechnicalWord(rest string, words []string) bool {
	if len(rest) == 0 || (rest[0] != ' ' && rest[0] != '-') {
		return false
	}
	tail := rest[1:]
	for _, word := range words {
		if !strings.HasPrefix(tail, word) {
			continue
		}
		if len(tail) == len(word) {
			return true
		}
		b := tail[len(word)]
		if (b < 'a' || b > 'z') && (b < '0' || b > '9') && b != '_' {
			return true
		}
	}
	return false
}
