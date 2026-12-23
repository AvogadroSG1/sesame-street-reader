# Output schemas

Each fenced block is a standalone JSON Schema and MUST be supplied independently as the corresponding `outputSchema`. Objects MUST NOT contain undeclared properties. Empty arrays mean there are no entries; nullable creation IDs MUST be `null` until known. Producers MUST retain Data's answers verbatim. Data round `id` values MUST be unique and monotonically increasing across the run; `round` is the worker's positive local round number. JSON Schema cannot enforce cross-record ordering, referential integrity, unique `temp_id` values within a proposal, or faithful transcription, so Main MUST verify those invariants. In `blocked_by_temp_ids`, `tmp-*` resolves strictly within that proposal's `new_tickets` (or Charting's `initial_tickets`), while numeric IDs resolve strictly to existing Map tickets. Main resolves references and validates the combined DAG.

A review flag has severity `high` or `medium` and the exact bracketed type tag. A question's `review_flag` is `null` when Data says `none`. Each round's `flags` contains its applicable flags. `status` records Data's `continue` or `approved` response. Plan keys MUST be globally unique across both epics and children, for example `epic-1` and `epic-1/slice-1`; dependency keys MUST resolve to planned entities and MUST NOT refer to themselves. `acceptance` is a nonempty string containing the complete acceptance criteria. `priority` is an integer from 0 to 4; use `2` for the default.

## ChartingWorker

```json
{
  "$schema": "http://json-schema.org/draft-07/schema#",
  "type": "object",
  "additionalProperties": false,
  "required": ["no_fog", "destination", "delivery_posture", "notes", "settled_decisions", "initial_tickets", "not_yet_specified", "out_of_scope", "glossary_delta", "data_rounds", "review_flags"],
  "properties": {
    "no_fog": {"type": "boolean"},
    "destination": {"type": "string", "minLength": 1},
    "delivery_posture": {"enum": ["product-production", "local-production", "poc"]},
    "notes": {"type": "array", "items": {"type": "string", "minLength": 1}},
    "settled_decisions": {"type": "array", "items": {"type": "string", "minLength": 1}},
    "initial_tickets": {"type": "array", "items": {"$ref": "#/definitions/planned_ticket"}},
    "not_yet_specified": {"type": "array", "items": {"type": "string", "minLength": 1}},
    "out_of_scope": {"type": "array", "items": {"type": "string", "minLength": 1}},
    "glossary_delta": {"type": "array", "items": {"$ref": "#/definitions/glossary_term"}},
    "data_rounds": {"type": "array", "minItems": 1, "items": {"$ref": "#/definitions/data_round"}},
    "review_flags": {"type": "array", "items": {"$ref": "#/definitions/review_flag"}}
  },
  "definitions": {
    "planned_ticket": {"type": "object", "additionalProperties": false, "required": ["temp_id", "title", "ticket_type", "question", "blocked_by_temp_ids"], "properties": {"temp_id": {"type": "string", "minLength": 1, "pattern": "^tmp-[A-Za-z0-9-]+$"}, "title": {"type": "string", "minLength": 1}, "ticket_type": {"enum": ["grilling", "research", "prototype", "task-afk-local", "task-hitl-manual-prereq"]}, "question": {"type": "string", "minLength": 1}, "blocked_by_temp_ids": {"type": "array", "items": {"type": "string", "pattern": "^(tmp-[A-Za-z0-9-]+|[0-9]+)$"}}}},
    "glossary_term": {"type": "object", "additionalProperties": false, "required": ["term", "definition"], "properties": {"term": {"type": "string", "minLength": 1}, "definition": {"type": "string", "minLength": 1}}},
    "review_flag": {"type": "object", "additionalProperties": false, "required": ["severity", "type", "description"], "properties": {"severity": {"enum": ["high", "medium"]}, "type": {"enum": ["[TRAP-DOOR]", "[ASSUMPTION]", "[MANUAL-PREREQ]", "[POLICY-TENSION]"]}, "description": {"type": "string", "minLength": 1}}},
    "question": {"type": "object", "additionalProperties": false, "required": ["question", "selection", "answer", "rationale", "confidence", "reopens_if", "review_flag"], "properties": {"question": {"type": "string", "minLength": 1}, "selection": {"type": "string", "minLength": 1}, "answer": {"type": "string", "minLength": 1}, "rationale": {"type": "string", "minLength": 1}, "confidence": {"enum": ["high", "medium", "low"]}, "reopens_if": {"type": "string", "minLength": 1}, "review_flag": {"anyOf": [{"$ref": "#/definitions/review_flag"}, {"type": "null"}]}}},
    "data_round": {"type": "object", "additionalProperties": false, "required": ["id", "worker", "round", "questions", "flags", "status", "delivery_posture"], "properties": {"id": {"type": "integer", "minimum": 1}, "worker": {"type": "string", "pattern": "^(ChartingWorker|Ticket[0-9]+Worker|ToSpecWorker|ToTicketsWorker)(-[0-9]+)?$"}, "round": {"type": "integer", "minimum": 1}, "questions": {"type": "array", "minItems": 1, "items": {"$ref": "#/definitions/question"}}, "flags": {"type": "array", "items": {"$ref": "#/definitions/review_flag"}}, "status": {"enum": ["continue", "approved"]}, "delivery_posture": {"enum": ["product-production", "local-production", "poc"]}}}
  }
}
```

## Ticket<N>Worker

AFK workers return `data_rounds: []`; Main requires at least one verified round and final approval for HITL workers. Set `needs_manual_prereq` for `task-hitl-manual-prereq` or an `afk-local` escalation, and include the exact checklist; Main finalizes escalations via the sequential HITL path. UI prototypes require a high `[ASSUMPTION]` flag.

```json
{
  "$schema": "http://json-schema.org/draft-07/schema#",
  "type": "object",
  "additionalProperties": false,
  "required": ["ticket_id", "ticket_type", "gist", "artifact_paths", "needs_manual_prereq", "manual_checklist", "is_ui_prototype", "new_tickets", "graduated_fog", "out_of_scope", "invalidated_tickets", "glossary_delta", "data_rounds", "review_flags"],
  "properties": {
    "ticket_id": {"type": "string", "minLength": 1},
    "ticket_type": {"enum": ["grilling", "research", "prototype", "task-afk-local", "task-hitl-manual-prereq"]},
    "gist": {"type": "string", "minLength": 1},
    "artifact_paths": {"type": "array", "items": {"type": "string", "minLength": 1}},
    "needs_manual_prereq": {"type": "boolean"},
    "manual_checklist": {"type": "array", "items": {"type": "string", "minLength": 1}},
    "is_ui_prototype": {"type": "boolean"},
    "new_tickets": {"type": "array", "items": {"$ref": "#/definitions/planned_ticket"}},
    "graduated_fog": {"type": "array", "items": {"type": "object", "additionalProperties": false, "required": ["fog_item", "ticket_temp_ids"], "properties": {"fog_item": {"type": "string", "minLength": 1}, "ticket_temp_ids": {"type": "array", "minItems": 1, "items": {"type": "string", "pattern": "^tmp-[A-Za-z0-9-]+$"}}}}},
    "out_of_scope": {"type": "array", "items": {"type": "string", "minLength": 1}},
    "invalidated_tickets": {"type": "array", "items": {"type": "string", "minLength": 1}},
    "glossary_delta": {"type": "array", "items": {"$ref": "#/definitions/glossary_term"}},
    "data_rounds": {"type": "array", "minItems": 0, "items": {"$ref": "#/definitions/data_round"}},
    "review_flags": {"type": "array", "items": {"$ref": "#/definitions/review_flag"}}
  },
  "definitions": {
    "planned_ticket": {"type": "object", "additionalProperties": false, "required": ["temp_id", "title", "ticket_type", "question", "blocked_by_temp_ids"], "properties": {"temp_id": {"type": "string", "minLength": 1, "pattern": "^tmp-[A-Za-z0-9-]+$"}, "title": {"type": "string", "minLength": 1}, "ticket_type": {"enum": ["grilling", "research", "prototype", "task-afk-local", "task-hitl-manual-prereq"]}, "question": {"type": "string", "minLength": 1}, "blocked_by_temp_ids": {"type": "array", "items": {"type": "string", "pattern": "^(tmp-[A-Za-z0-9-]+|[0-9]+)$"}}}},
    "glossary_term": {"type": "object", "additionalProperties": false, "required": ["term", "definition"], "properties": {"term": {"type": "string", "minLength": 1}, "definition": {"type": "string", "minLength": 1}}},
    "review_flag": {"type": "object", "additionalProperties": false, "required": ["severity", "type", "description"], "properties": {"severity": {"enum": ["high", "medium"]}, "type": {"enum": ["[TRAP-DOOR]", "[ASSUMPTION]", "[MANUAL-PREREQ]", "[POLICY-TENSION]"]}, "description": {"type": "string", "minLength": 1}}},
    "question": {"type": "object", "additionalProperties": false, "required": ["question", "selection", "answer", "rationale", "confidence", "reopens_if", "review_flag"], "properties": {"question": {"type": "string", "minLength": 1}, "selection": {"type": "string", "minLength": 1}, "answer": {"type": "string", "minLength": 1}, "rationale": {"type": "string", "minLength": 1}, "confidence": {"enum": ["high", "medium", "low"]}, "reopens_if": {"type": "string", "minLength": 1}, "review_flag": {"anyOf": [{"$ref": "#/definitions/review_flag"}, {"type": "null"}]}}},
    "data_round": {"type": "object", "additionalProperties": false, "required": ["id", "worker", "round", "questions", "flags", "status", "delivery_posture"], "properties": {"id": {"type": "integer", "minimum": 1}, "worker": {"type": "string", "pattern": "^(ChartingWorker|Ticket[0-9]+Worker|ToSpecWorker|ToTicketsWorker)(-[0-9]+)?$"}, "round": {"type": "integer", "minimum": 1}, "questions": {"type": "array", "minItems": 1, "items": {"$ref": "#/definitions/question"}}, "flags": {"type": "array", "items": {"$ref": "#/definitions/review_flag"}}, "status": {"enum": ["continue", "approved"]}, "delivery_posture": {"enum": ["product-production", "local-production", "poc"]}}}
  }
}
```

## ToSpecWorker

```json
{
  "$schema": "http://json-schema.org/draft-07/schema#",
  "type": "object",
  "additionalProperties": false,
  "required": ["spec_path", "test_seams", "glossary_terms_included", "data_rounds", "review_flags"],
  "properties": {
    "spec_path": {"type": "string", "minLength": 1},
    "test_seams": {"type": "array", "minItems": 1, "items": {"type": "string", "minLength": 1}},
    "glossary_terms_included": {"type": "array", "items": {"type": "string", "minLength": 1}},
    "data_rounds": {"type": "array", "minItems": 1, "items": {"$ref": "#/definitions/data_round"}},
    "review_flags": {"type": "array", "items": {"$ref": "#/definitions/review_flag"}}
  },
  "definitions": {
    "review_flag": {"type": "object", "additionalProperties": false, "required": ["severity", "type", "description"], "properties": {"severity": {"enum": ["high", "medium"]}, "type": {"enum": ["[TRAP-DOOR]", "[ASSUMPTION]", "[MANUAL-PREREQ]", "[POLICY-TENSION]"]}, "description": {"type": "string", "minLength": 1}}},
    "question": {"type": "object", "additionalProperties": false, "required": ["question", "selection", "answer", "rationale", "confidence", "reopens_if", "review_flag"], "properties": {"question": {"type": "string", "minLength": 1}, "selection": {"type": "string", "minLength": 1}, "answer": {"type": "string", "minLength": 1}, "rationale": {"type": "string", "minLength": 1}, "confidence": {"enum": ["high", "medium", "low"]}, "reopens_if": {"type": "string", "minLength": 1}, "review_flag": {"anyOf": [{"$ref": "#/definitions/review_flag"}, {"type": "null"}]}}},
    "data_round": {"type": "object", "additionalProperties": false, "required": ["id", "worker", "round", "questions", "flags", "status", "delivery_posture"], "properties": {"id": {"type": "integer", "minimum": 1}, "worker": {"type": "string", "pattern": "^(ChartingWorker|Ticket[0-9]+Worker|ToSpecWorker|ToTicketsWorker)(-[0-9]+)?$"}, "round": {"type": "integer", "minimum": 1}, "questions": {"type": "array", "minItems": 1, "items": {"$ref": "#/definitions/question"}}, "flags": {"type": "array", "items": {"$ref": "#/definitions/review_flag"}}, "status": {"enum": ["continue", "approved"]}, "delivery_posture": {"enum": ["product-production", "local-production", "poc"]}}}
  }
}
```

## ToTicketsWorker

```json
{
  "$schema": "http://json-schema.org/draft-07/schema#",
  "type": "object",
  "additionalProperties": false,
  "required": ["epics", "tickets", "dependencies", "data_rounds", "review_flags"],
  "properties": {
    "epics": {"type": "array", "minItems": 1, "items": {"$ref": "#/definitions/epic"}},
    "tickets": {"type": "array", "minItems": 1, "items": {"$ref": "#/definitions/ticket"}},
    "dependencies": {"type": "array", "items": {"$ref": "#/definitions/dependency"}},
    "data_rounds": {"type": "array", "minItems": 1, "items": {"$ref": "#/definitions/data_round"}},
    "review_flags": {"type": "array", "items": {"$ref": "#/definitions/review_flag"}}
  },
  "definitions": {
    "epic": {"type": "object", "additionalProperties": false, "required": ["plan_key", "title", "description", "design", "acceptance", "priority"], "properties": {"plan_key": {"type": "string", "minLength": 1}, "title": {"type": "string", "minLength": 1, "maxLength": 60}, "description": {"type": "string", "minLength": 1}, "design": {"type": "string", "minLength": 1}, "acceptance": {"type": "string", "minLength": 1}, "priority": {"type": "integer", "minimum": 0, "maximum": 4}}},
    "ticket": {"type": "object", "additionalProperties": false, "required": ["plan_key", "epic_plan_key", "title", "description", "acceptance", "priority"], "properties": {"plan_key": {"type": "string", "minLength": 1}, "epic_plan_key": {"type": "string", "minLength": 1}, "title": {"type": "string", "minLength": 1}, "description": {"type": "string", "minLength": 1}, "acceptance": {"type": "string", "minLength": 1}, "priority": {"type": "integer", "minimum": 0, "maximum": 4}}},
    "dependency": {"type": "object", "additionalProperties": false, "required": ["blocked_plan_key", "blocker_plan_key"], "properties": {"blocked_plan_key": {"type": "string", "minLength": 1}, "blocker_plan_key": {"type": "string", "minLength": 1}}},
    "review_flag": {"type": "object", "additionalProperties": false, "required": ["severity", "type", "description"], "properties": {"severity": {"enum": ["high", "medium"]}, "type": {"enum": ["[TRAP-DOOR]", "[ASSUMPTION]", "[MANUAL-PREREQ]", "[POLICY-TENSION]"]}, "description": {"type": "string", "minLength": 1}}},
    "question": {"type": "object", "additionalProperties": false, "required": ["question", "selection", "answer", "rationale", "confidence", "reopens_if", "review_flag"], "properties": {"question": {"type": "string", "minLength": 1}, "selection": {"type": "string", "minLength": 1}, "answer": {"type": "string", "minLength": 1}, "rationale": {"type": "string", "minLength": 1}, "confidence": {"enum": ["high", "medium", "low"]}, "reopens_if": {"type": "string", "minLength": 1}, "review_flag": {"anyOf": [{"$ref": "#/definitions/review_flag"}, {"type": "null"}]}}},
    "data_round": {"type": "object", "additionalProperties": false, "required": ["id", "worker", "round", "questions", "flags", "status", "delivery_posture"], "properties": {"id": {"type": "integer", "minimum": 1}, "worker": {"type": "string", "pattern": "^(ChartingWorker|Ticket[0-9]+Worker|ToSpecWorker|ToTicketsWorker)(-[0-9]+)?$"}, "round": {"type": "integer", "minimum": 1}, "questions": {"type": "array", "minItems": 1, "items": {"$ref": "#/definitions/question"}}, "flags": {"type": "array", "items": {"$ref": "#/definitions/review_flag"}}, "status": {"enum": ["continue", "approved"]}, "delivery_posture": {"enum": ["product-production", "local-production", "poc"]}}}
  }
}
```

## run-state.json

Main creates and atomically replaces this checkpoint at verified boundaries. `prompt` is immutable. Each committed boundary identifies whether it has a Q&A block; pending degradations and resume override markers survive interruptions until reconciled.

```json
{
  "$schema": "http://json-schema.org/draft-07/schema#",
  "type": "object",
  "additionalProperties": false,
  "required": ["effort", "prompt", "flags", "status", "current_phase", "verified_phases", "completed_tickets", "degraded_tickets", "data_generation", "failed_phase", "failure_reason", "next_data_round_id", "committed_boundaries"],
  "properties": {
    "effort": {"type": "string", "minLength": 1},
    "prompt": {"type": "string", "minLength": 1},
    "flags": {
      "type": "object",
      "additionalProperties": false,
      "required": ["draft", "delivery_posture", "max_tickets"],
      "properties": {
        "draft": {"type": "boolean"},
        "delivery_posture": {"enum": ["product-production", "local-production", "poc", null]},
        "max_tickets": {"type": "integer", "minimum": 1}
      }
    },
    "status": {"enum": ["running", "failed", "complete"]},
    "current_phase": {"enum": ["charting", "wayfinder", "to-spec", "to-tickets", "beads-filing", "complete"]},
    "verified_phases": {"type": "array", "items": {"type": "string"}},
    "completed_tickets": {"type": "array", "items": {"type": "string"}},
    "degraded_tickets": {"type": "array", "items": {"type": "string"}},
    "data_generation": {"type": "integer", "minimum": 1},
    "failed_phase": {"type": ["string", "null"]},
    "failure_reason": {"type": ["string", "null"]},
    "next_data_round_id": {"type": "integer", "minimum": 1},
    "committed_boundaries": {"type": "array", "items": {"type": "object", "additionalProperties": false, "required": ["boundary_id", "has_qa"], "properties": {"boundary_id": {"type": "string", "minLength": 1}, "has_qa": {"type": "boolean"}}}},
    "override_markers": {"type": "array", "items": {"type": "object", "additionalProperties": false, "required": ["id", "summary"], "properties": {"id": {"type": "string", "minLength": 1}, "summary": {"type": "string", "minLength": 1}}}},
    "pending_degradations": {"type": "array", "items": {"type": "object", "additionalProperties": false, "required": ["ticket_id", "assumption", "reopens_if", "review_flag", "failure_reason", "boundary_id"], "properties": {"ticket_id": {"type": "string", "minLength": 1}, "assumption": {"type": "string", "minLength": 1}, "reopens_if": {"type": "string", "minLength": 1}, "review_flag": {"type": "object", "additionalProperties": false, "required": ["severity", "type", "description"], "properties": {"severity": {"enum": ["high"]}, "type": {"enum": ["[ASSUMPTION]", "[MANUAL-PREREQ]"]}, "description": {"type": "string", "minLength": 1}}}, "failure_reason": {"type": "string", "minLength": 1}, "boundary_id": {"type": "string", "minLength": 1}}}}
  }
}
```

## handoff-plan.json

`external_ref` and `bead_id` MUST be recorded when known, and MUST be `null` before assignment. `labelled` and `wired` record completed operations, not intended operations. Each ticket's `epic_plan_key` MUST resolve to a planned epic. A handoff MUST preserve all filing fields from the ticket plan.

```json
{
  "$schema": "http://json-schema.org/draft-07/schema#",
  "type": "object",
  "additionalProperties": false,
  "required": ["effort", "primary_repo_root", "delivery_posture", "draft", "epics", "tickets", "dependencies", "review_flags"],
  "properties": {
    "effort": {"type": "string", "minLength": 1},
    "primary_repo_root": {"type": "string", "minLength": 1},
    "delivery_posture": {"enum": ["product-production", "local-production", "poc"]},
    "draft": {"type": "boolean"},
    "epics": {"type": "array", "minItems": 1, "items": {"$ref": "#/definitions/epic"}},
    "tickets": {"type": "array", "minItems": 1, "items": {"$ref": "#/definitions/ticket"}},
    "dependencies": {"type": "array", "items": {"$ref": "#/definitions/dependency"}},
    "review_flags": {"type": "array", "items": {"$ref": "#/definitions/review_flag"}}
  },
  "definitions": {
    "epic": {"type": "object", "additionalProperties": false, "required": ["plan_key", "external_ref", "bead_id", "labelled", "title", "description", "design", "acceptance", "priority"], "properties": {"plan_key": {"type": "string", "minLength": 1}, "external_ref": {"type": ["string", "null"], "minLength": 1}, "bead_id": {"type": ["string", "null"], "minLength": 1}, "labelled": {"type": "boolean"}, "title": {"type": "string", "minLength": 1, "maxLength": 60}, "description": {"type": "string", "minLength": 1}, "design": {"type": "string", "minLength": 1}, "acceptance": {"type": "string", "minLength": 1}, "priority": {"type": "integer", "minimum": 0, "maximum": 4}}},
    "ticket": {"type": "object", "additionalProperties": false, "required": ["plan_key", "epic_plan_key", "external_ref", "bead_id", "title", "description", "acceptance", "priority"], "properties": {"plan_key": {"type": "string", "minLength": 1}, "epic_plan_key": {"type": "string", "minLength": 1}, "external_ref": {"type": ["string", "null"], "minLength": 1}, "bead_id": {"type": ["string", "null"], "minLength": 1}, "title": {"type": "string", "minLength": 1}, "description": {"type": "string", "minLength": 1}, "acceptance": {"type": "string", "minLength": 1}, "priority": {"type": "integer", "minimum": 0, "maximum": 4}}},
    "dependency": {"type": "object", "additionalProperties": false, "required": ["blocked_plan_key", "blocker_plan_key", "wired"], "properties": {"blocked_plan_key": {"type": "string", "minLength": 1}, "blocker_plan_key": {"type": "string", "minLength": 1}, "wired": {"type": "boolean"}}},
    "review_flag": {"type": "object", "additionalProperties": false, "required": ["severity", "type", "description"], "properties": {"severity": {"enum": ["high", "medium"]}, "type": {"enum": ["[TRAP-DOOR]", "[ASSUMPTION]", "[MANUAL-PREREQ]", "[POLICY-TENSION]"]}, "description": {"type": "string", "minLength": 1}}}
  }
}
```
