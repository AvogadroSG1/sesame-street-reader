package mcpserver

// The approved discovery text. Decision 12 (tool descriptions and server
// instructions) and decision 15 (Mermaid guidance) own every word. Edit these
// only to follow a new decision, and update the fixtures in testdata with them.

// instructionsOpening is the approved opening of the server instructions.
const instructionsOpening = "Use read_workflow only for guidance you lack. Before drafting, check the destination with list_target_values and list_vocabulary_sets. For existing Markdown, start with measure_document. Use its Section positions with measure_sections to inspect hotspots. After editing, measure again. Treat Target Values as diagnostic. If update_target_values is unavailable, report that limitation instead of writing through the CLI."

// mermaidGuidance is the approved Mermaid rule, appended to the opening with one
// space.
const mermaidGuidance = "If the user declines mermaid_validate.py, use another validator only with separate approval for this diagram. If no validator is approved, use the Quick Validation Checklist in mermaid-base/SKILL.md. Report the manual check and say you skipped automated validation."

// Instructions is the server instructions string. Server discovery and legacy
// initialization return it unchanged.
const Instructions = instructionsOpening + " " + mermaidGuidance

const (
	measureDocumentOpening = "Measure cognitive load across a Markdown Document. Returns Document metrics, signed differences from Target Values and a page of the Section index. next_index_start gives the next page’s index_start when more rows remain. measure_sections provides Prose Block detail. read_workflow explains how to interpret the results."

	measureSharedEnding = "Leaves the Document unchanged. Returns available metrics immediately, with setup stage and reasons for gaps. Manual setup or retry uses sesame-street-reader sidecar install. The result supplies the full command when needed."

	resultLimitSentence = "The result limit is 64 KiB, including a text copy of at most 20 KiB."

	pathDescription = "Markdown file to measure. Exactly one of path or text is required."

	textDescription = "Inline Markdown to measure instead of a file. Exactly one of text or path is required."

	directoryDescription = "Optional folder for inline text only. Invalid with path. It selects the project settings and Vocabulary Sets. Omission uses only User Preferences and the user’s Vocabulary Sets."

	indexStartDescription = "Zero-based Section position where this page begins. Defaults to zero. Rankings cover the full Document on every page."

	measureDocumentTitle = "Measure Document"
)

// modeDescription is the active-mode sentence for each install mode.
var modeDescription = map[InstallMode]string{
	InstallAsk:    "Only user approval via a host prompt allows background downloads and disk writes of several GB.",
	InstallAlways: "Setup automatically downloads and saves several GB of missing models in the background.",
	InstallNever:  "Offline measurement. Automatic setup is disabled.",
}

// MeasureDocumentDescription returns the approved description of
// measure_document for mode: the opening, the mode sentence and the shared
// ending joined with one space, then the result limit with one leading space.
func MeasureDocumentDescription(mode InstallMode) string {
	return measureDocumentOpening + " " + modeDescription[mode] + " " + measureSharedEnding + " " + resultLimitSentence
}

const (
	measureSectionsOpening = "Re-measure the supplied Markdown for selected Sections. Returns whole Sections in request order with Prose Block metrics and line numbers. Reports all omitted positions on partial success. Returns an error if the first Section or the omission report cannot fit. measure_document provides the index. read_workflow covers revision techniques."

	sectionsDescription = "Required list of zero-based positions or heading strings from the current Document. Both can appear together. Ambiguous headings return an error with matching positions when they fit."

	includeTextDescription = "Include Sentence text in each Prose Block. Defaults to false."

	measureSectionsTitle = "Measure Sections"
)

// MeasureSectionsDescription returns the approved description of
// measure_sections for mode, joined the same way as measure_document's.
func MeasureSectionsDescription(mode InstallMode) string {
	return measureSectionsOpening + " " + modeDescription[mode] + " " + measureSharedEnding + " " + resultLimitSentence
}

const (
	listTargetValuesDescription = "List effective Target Values for a file or directory and the source of each value. Returns the complete list or a size error. Leaves preferences unchanged. update_target_values edits them. read_workflow explains how to interpret targets. " + resultLimitSentence

	listVocabularySetsDescription = "List the active Vocabulary Sets for a directory. Returns the complete list or a size error. Leaves vocabulary unchanged. read_workflow explains how to preserve Immutable Terms. " + resultLimitSentence

	listPathDescription = "Required file or directory whose location determines which Target Values apply."

	listDirectoryDescription = "Required directory where the Document lives or will be written."

	listTargetValuesTitle = "List Target Values"

	listVocabularySetsTitle = "List Vocabulary Sets"
)

const (
	updateTargetValuesDescription = "Set or remove Target Values in one preferences file. Creates the file if missing and returns the resulting Target Values. A size error leaves the file unchanged or absent. At least one key is required. A key cannot appear in both set and unset. list_target_values shows effective values without writing. read_workflow covers preference changes. " + resultLimitSentence

	updateScopeDescription = "Required destination. user selects User Preferences. project selects one Project Config."

	updateDirectoryDescription = "Directory containing the Project Config. Required for project and omitted for user."

	updateSetDescription = "Map of metric keys to numeric Target Values, such as mean_sentence_length set to 15. Defaults to an empty map."

	updateUnsetDescription = "List of metric keys to remove from this scope. Inherited values may become effective again. Defaults to an empty list."

	updateIfMatchDescription = "Optional precondition token from a User Preferences snapshot. When supplied, the write succeeds only if User Preferences at that destination still match; otherwise nothing is written."

	updateTargetValuesTitle = "Update Target Values"
)

const (
	readWorkflowDescription = "Read bundled Markdown guidance for cognitive-load writing and Mermaid diagrams. With no arguments, returns the writer skill and the full file index. An exact key returns one file without the index. Both forms include Mermaid guidance. Reads no host files and runs no scripts."

	readWorkflowFileDescription = "Optional exact index key, such as mermaid-base/SKILL.md. Omission returns cognitive-load-writer/SKILL.md and the index. Empty or unlisted keys are invalid."

	readWorkflowTitle = "Read Workflow"

	// workflowMermaidGuidance is the mermaid_guidance of every read_workflow
	// result. It conveys both rules of decision 9: reading Markdown grants no
	// permission, and Path B applies without the Mermaid skills. Decision 15's
	// approved guidance follows verbatim.
	workflowMermaidGuidance = "Reading Markdown grants no permissions and activates no skill. If the host lacks mermaid-diagram-builder, follow Path B in cognitive-load-writer/references/diagram-rewrites.md: ask which format to use unless the user already chose one. " + mermaidGuidance
)
