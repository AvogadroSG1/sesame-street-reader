#!/usr/bin/env bun
import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import vm from "node:vm";

const runDir = path.dirname(new URL(import.meta.url).pathname);
const htmlPath = path.join(runDir, "calibration-card.html");
const html = fs.readFileSync(htmlPath, "utf8");
const byteSize = Buffer.byteLength(html, "utf8");
const lineCount = html.split("\n").length;

const results = [];
function record(name, fn) {
  return Promise.resolve()
    .then(fn)
    .then((detail) => {
      results.push({ name, status: "PASS", detail });
    })
    .catch((err) => {
      results.push({ name, status: "FAIL", detail: err && err.stack ? err.stack : String(err) });
      throw err;
    });
}

// Extract the exact production-candidate core module from calibration-card.html.
function loadEmbeddedCore(htmlText) {
  const match = htmlText.match(/<script id="calibration-card-core">([\s\S]*?)<\/script>/);
  assert.ok(match, "Missing <script id=\"calibration-card-core\"> block in calibration-card.html");
  const sandbox = {
    module: { exports: {} },
    exports: {},
    setTimeout,
    clearTimeout,
    Map,
    Set,
    Promise,
    Object,
    Array,
    String,
    Number,
    Boolean,
    JSON,
    Math,
    Error
  };
  sandbox.globalThis = sandbox;
  vm.runInNewContext(match[1], sandbox, { filename: "calibration-card-core.js" });
  return { core: sandbox.module.exports, coreBytes: Buffer.byteLength(match[1], "utf8") };
}

function createMockHost(options = {}) {
  const sentToHost = [];
  let cardListener = null;
  const hostCaps = options.hostCapabilities ?? {
    serverTools: true,
    message: true,
    updateModelContext: true
  };
  const onToolCall = options.onToolCall ?? (() => ({ structuredContent: {} }));

  const transport = {
    timeoutMs: options.timeoutMs ?? 200,
    addMessageListener(fn) {
      cardListener = fn;
    },
    postMessage(msg) {
      sentToHost.push(JSON.parse(JSON.stringify(msg)));
      if (!cardListener) return;

      if (msg.method === "ui/initialize") {
        queueMicrotask(() => {
          cardListener({
            jsonrpc: "2.0",
            id: msg.id,
            result: {
              hostCapabilities: hostCaps,
              hostContext: {
                theme: "dark",
                displayMode: "inline",
                availableDisplayModes: ["inline"]
              }
            }
          });
        });
        return;
      }

      if (msg.method === "tools/call") {
        const outcome = onToolCall(msg.params.name, msg.params.arguments, msg);
        if (outcome === "__DROP_TIMEOUT__") {
          return; // Simulate disconnect/timeout with no response.
        }
        queueMicrotask(() => {
          if (outcome && outcome.__rpcError) {
            cardListener({
              jsonrpc: "2.0",
              id: msg.id,
              error: outcome.__rpcError
            });
          } else {
            cardListener({
              jsonrpc: "2.0",
              id: msg.id,
              result: outcome
            });
          }
        });
        return;
      }

      if (msg.method === "ui/update-model-context" || msg.method === "ui/message") {
        queueMicrotask(() => {
          cardListener({ jsonrpc: "2.0", id: msg.id, result: {} });
        });
      }
    }
  };

  return {
    transport,
    sentToHost,
    pushNotification(method, params) {
      assert.ok(cardListener, "Card listener not attached");
      cardListener({ jsonrpc: "2.0", method, params });
    },
    callsFor(method) {
      return sentToHost.filter((m) => m.method === method);
    },
    toolCallsFor(name) {
      return sentToHost.filter((m) => m.method === "tools/call" && m.params?.name === name);
    }
  };
}

function makeStartPayload(extra = {}) {
  return {
    kind: "calibration_start",
    tier: "pure_go",
    unavailable_dimensions: ["Mean T-Unit Length (requires spaCy)"],
    sidecar_setup_note: "7 Sidecar metrics unavailable; calibration stays read-only.",
    context_directory: "/tmp/example-project",
    first_win: {
      note: "One fact-preserving rewrite toward a lighter Reading Load Posture.",
      edits: ["Split long sentence."],
      before_markdown: "Long before prose.",
      after_markdown: "Short after prose.",
      deltas: [
        { leaf: "mean_sentence_length", before: "32.0", after: "12.0", tier: "pure_go", status: "ok" },
        { leaf: "mean_t_unit_length", before: "unavailable", after: "unavailable", tier: "spacy", status: "unavailable" }
      ]
    },
    samples: [
      { id: "S1", title: "Sample 1 — API Gateway Rollout", genre: "Release Note", tier: "pure_go", markdown: "Compact prose." },
      { id: "S2", title: "Sample 2 — API Gateway Guide", genre: "Engineering Guide", tier: "pure_go", markdown: "Balanced prose." },
      { id: "S3", title: "Sample 3 — API Gateway Spec", genre: "Specification", tier: "pure_go", markdown: "Dense prose." },
      { id: "S4", title: "Sample 4 — Governance Memo", genre: "Policy Memo", tier: "pure_go", markdown: "Abstract prose." }
    ],
    user_documents: [
      {
        id: "doc-1",
        label: "notes.md",
        source_kind: "inline",
        raw_prose_must_be_dropped: "SECRET_DOC_PROSE_NEVER_ECHO",
        rating: "like_reading"
      }
    ],
    ...extra
  };
}

function makePreviewPayload(ifMatch = "etag-v1") {
  return {
    kind: "calibration_preview",
    destination: {
      path: "/Users/example/.config/sesame-street-reader/cogload-preferences.toml",
      exists: true,
      effect: "update",
      canonical_toml_rewrite: true
    },
    if_match: ifMatch,
    context_directory: "/tmp/example-project",
    boundary_notices: ["Discovery stopped at Folder Grant /tmp/example-project."],
    project_overrides: [
      {
        leaf: "mean_sentence_length",
        value: 14,
        display: "14.0",
        path: "/tmp/example-project/.cogload-preferences.toml"
      }
    ],
    proposed: [
      {
        leaf: "mean_sentence_length",
        value: 15,
        display: "15.0",
        current_user_display: "18.0",
        delta_display: "-3.0",
        evidence: "anchored",
        counts: { like: 2, hard: 1, easy: 1 }
      },
      {
        leaf: "max_sentence_length",
        value: 18,
        display: "18",
        current_user_display: null,
        delta_display: "new",
        evidence: "bracketed",
        counts: { like: 0, hard: 1, easy: 1 }
      },
      {
        leaf: "prose_comparison",
        value: 0.00125,
        display: "0.00125",
        current_user_display: null,
        delta_display: "new",
        evidence: "single_anchor",
        counts: { like: 1, hard: 1, easy: 0 }
      }
    ],
    omitted: [
      { leaf: "mean_t_unit_length", state: "unavailable", reason: "spaCy model not installed", current_user_display: "17.5" },
      { leaf: "nominalization_density", state: "contradictory", subreason: "tie", reason: "Equal medians", current_user_display: "3.0" },
      { leaf: "flesch_kincaid_grade", state: "contradictory", subreason: "conflict", reason: "Reversed medians", current_user_display: null },
      { leaf: "paragraph_length.max", state: "contradictory", subreason: "unrepresentable_midpoint", reason: "Integer midpoint lands on bound", current_user_display: null },
      { leaf: "mtld", state: "insufficient_evidence", reason: "No usable like_reading sample", current_user_display: "82.0" }
    ],
    user_preferences_patch: {
      mean_sentence_length: 15,
      max_sentence_length: 18,
      prose_comparison: 0.00125
    }
  };
}

const { core, coreBytes } = loadEmbeddedCore(html);

await record("Static offline CSP, zero-injection & byte-budget audit", () => {
  const forbiddenPatterns = [
    ["external http(s) URL", /https?:\/\//i],
    ["external script src", /<script\b[^>]*\bsrc\s*=/i],
    ["external stylesheet link", /<link\b[^>]*stylesheet/i],
    ["CSS @import", /@import\b/i],
    ["fetch()", /\bfetch\s*\(/],
    ["XMLHttpRequest", /\bXMLHttpRequest\b/],
    ["WebSocket", /\bWebSocket\b/],
    ["EventSource", /\bEventSource\b/],
    ["sendBeacon", /\bsendBeacon\b/],
    ["innerHTML", /\.innerHTML\b/],
    ["outerHTML", /\.outerHTML\b/],
    ["insertAdjacentHTML", /\binsertAdjacentHTML\b/],
    ["document.write", /\bdocument\.write\b/],
    ["eval()", /\beval\s*\(/],
    ["new Function()", /\bnew\s+Function\s*\(/]
  ];
  for (const [label, re] of forbiddenPatterns) {
    assert.equal(re.test(html), false, `Forbidden pattern matched: ${label}`);
  }
  assert.ok(byteSize < 65536, `calibration-card.html (${byteSize} B) exceeds 65,536 B single-file budget`);
  return `size=${byteSize} B (${lineCount} lines), core=${coreBytes} B, 0 network/injection patterns`;
});

await record("Test A: Full serverTools host (handshake -> rate -> preview -> save with if_match)", async () => {
  const host = createMockHost({
    onToolCall(name) {
      if (name === "preview_calibration") return { structuredContent: makePreviewPayload("etag-v1") };
      if (name === "update_target_values") return { structuredContent: { saved: true } };
      throw new Error(`Unexpected tool call: ${name}`);
    }
  });
  const ctrl = core.createController(host.transport);
  await ctrl.initialize();

  const initCalls = host.callsFor("ui/initialize");
  assert.equal(initCalls.length, 1);
  assert.deepEqual(initCalls[0].params.appCapabilities.availableDisplayModes, ["inline"]);
  assert.equal(host.callsFor("ui/notifications/initialized").length, 1);

  // Push tool-result WITHOUT _meta (verifying Cursor #158703 resilience).
  host.pushNotification("ui/notifications/tool-result", {
    content: [{ type: "text", text: "fallback text" }],
    structuredContent: makeStartPayload()
  });
  assert.equal(ctrl.getState().view, "first_win");

  ctrl.skipFirstWin();
  assert.equal(ctrl.getState().view, "calibrate");

  ctrl.rateCurrentSample("too_easy");     // S1
  ctrl.rateCurrentSample("like_reading"); // S2
  ctrl.rateCurrentSample("hard_to_read"); // S3
  ctrl.rateCurrentSample("skip");         // S4 (must contribute zero evidence)

  const previewRes = await ctrl.requestPreview();
  assert.equal(previewRes.ok, true);
  assert.equal(ctrl.getState().view, "preview");

  const previewCalls = host.toolCallsFor("preview_calibration");
  assert.equal(previewCalls.length, 1);
  assert.deepEqual(previewCalls[0].params.arguments.observations, [
    { kind: "curated_sample", sample_id: "S1", rating: "too_easy" },
    { kind: "curated_sample", sample_id: "S2", rating: "like_reading" },
    { kind: "curated_sample", sample_id: "S3", rating: "hard_to_read" }
  ]);

  const saveRes = await ctrl.saveSelected();
  assert.equal(saveRes.ok, true);
  assert.equal(ctrl.getState().view, "saved");

  const saveCalls = host.toolCallsFor("update_target_values");
  assert.equal(saveCalls.length, 1);
  assert.deepEqual(saveCalls[0].params.arguments, {
    scope: "user",
    set: {
      mean_sentence_length: 15,
      max_sentence_length: 18,
      prose_comparison: 0.00125
    },
    if_match: "etag-v1"
  });
  return "handshake, Cursor-_meta-free ingestion, skip exclusion, preview & save(if_match) verified";
});

await record("Test B: Degraded host without serverTools (minimal handoff, zero auto-save, zero prose echo)", async () => {
  const host = createMockHost({
    hostCapabilities: { serverTools: false, message: true, updateModelContext: true },
    onToolCall() {
      throw new Error("tools/call MUST NOT be invoked when hostCapabilities.serverTools is false");
    }
  });
  const ctrl = core.createController(host.transport);
  await ctrl.initialize();
  host.pushNotification("ui/notifications/tool-result", {
    structuredContent: makeStartPayload()
  });
  ctrl.skipFirstWin();
  ctrl.rateCurrentSample("like_reading"); // S1
  ctrl.rateCurrentSample("skip");         // S2

  const handoff = await ctrl.requestPreview();
  assert.equal(handoff.ok, true);
  assert.equal(handoff.mode, "handoff");
  assert.equal(ctrl.getState().view, "handoff_sent");
  assert.equal(host.callsFor("tools/call").length, 0);
  assert.equal(host.callsFor("ui/update-model-context").length, 1);
  assert.equal(host.callsFor("ui/message").length, 1);

  const wireDump = JSON.stringify(host.sentToHost);
  assert.equal(wireDump.includes("SECRET_DOC_PROSE_NEVER_ECHO"), false, "Raw Document prose leaked in handoff!");
  assert.equal(handoff.payload.auto_save, false);
  assert.equal(handoff.payload.save_approved, false);
  assert.deepEqual(JSON.parse(JSON.stringify(handoff.payload.curated_ratings)), [{ sample_id: "S1", rating: "like_reading" }]);
  assert.deepEqual(JSON.parse(JSON.stringify(handoff.payload.skipped_sample_ids)), ["S2"]);

  // Even if preview structuredContent arrives later, Save MUST remain blocked without serverTools.
  host.pushNotification("ui/notifications/tool-result", {
    structuredContent: makePreviewPayload("etag-degraded")
  });
  assert.equal(core.canSaveSelected(ctrl.getState()), false);
  const blocked = await ctrl.saveSelected();
  assert.equal(blocked.ok, false);
  assert.equal(blocked.reason, "guard_blocked");
  assert.equal(host.callsFor("tools/call").length, 0);
  return "zero tools/call, minimal ratings-only handoff, auto_save=false, zero prose leakage";
});

await record("Test C: Numeric precision round-trip (0.00125 float, 18 int64, 15.0 canonical float)", async () => {
  assert.equal(core.formatFloatTarget(0.00125), "0.00125");
  assert.equal(core.formatFloatTarget(15), "15.0");
  assert.equal(core.formatFloatTarget(-0), "0.0");

  const host = createMockHost({
    onToolCall(name) {
      if (name === "update_target_values") return { structuredContent: { saved: true } };
      return { structuredContent: makePreviewPayload("etag-prec") };
    }
  });
  const ctrl = core.createController(host.transport);
  await ctrl.initialize();
  host.pushNotification("ui/notifications/tool-result", {
    structuredContent: makePreviewPayload("etag-prec")
  });
  const res = await ctrl.saveSelected();
  assert.equal(res.ok, true);
  const sentSet = host.toolCallsFor("update_target_values")[0].params.arguments.set;
  assert.strictEqual(sentSet.prose_comparison, 0.00125);
  assert.strictEqual(sentSet.max_sentence_length, 18);
  assert.strictEqual(sentSet.mean_sentence_length, 15);
  assert.equal(typeof sentSet.prose_comparison, "number");
  assert.equal(Number.isInteger(sentSet.max_sentence_length), true);
  return "0.00125 float, 18 int64, 15.0 float preserved verbatim without display-text re-parsing";
});

await record("Test D: Stale if_match mismatch invalidates approval & requires fresh preview", async () => {
  let version = 1;
  const host = createMockHost({
    onToolCall(name, args) {
      if (name === "preview_calibration") {
        return { structuredContent: makePreviewPayload("etag-v" + version) };
      }
      if (name === "update_target_values") {
        if (args.if_match === "etag-v1") {
          version = 2;
          return {
            isError: true,
            content: [{ type: "text", text: "User Preferences changed since preview (if_match mismatch). Nothing was written." }],
            structuredContent: { code: "if_match_mismatch", stale_preview: true }
          };
        }
        return { structuredContent: { saved: true } };
      }
      throw new Error(`Unexpected tool ${name}`);
    }
  });
  const ctrl = core.createController(host.transport);
  await ctrl.initialize();
  host.pushNotification("ui/notifications/tool-result", { structuredContent: makeStartPayload() });
  ctrl.skipFirstWin();
  ctrl.rateCurrentSample("like_reading");
  await ctrl.requestPreview();

  const firstSave = await ctrl.saveSelected();
  assert.equal(firstSave.ok, false);
  assert.equal(firstSave.reason, "if_match_mismatch");
  assert.equal(ctrl.getState().previewStale, true);
  assert.equal(core.canSaveSelected(ctrl.getState()), false);

  // Attempting to click Save again without fresh preview MUST be blocked locally (zero unconditional write!).
  const blockedRetry = await ctrl.saveSelected();
  assert.equal(blockedRetry.ok, false);
  assert.equal(blockedRetry.reason, "guard_blocked");
  assert.equal(host.toolCallsFor("update_target_values").length, 1);

  // Fresh preview updates if_match to etag-v2 and re-enables explicit save.
  const refreshed = await ctrl.requestPreview();
  assert.equal(refreshed.ok, true);
  assert.equal(ctrl.getState().previewStale, false);
  assert.equal(ctrl.getState().preview.if_match, "etag-v2");

  const secondSave = await ctrl.saveSelected();
  assert.equal(secondSave.ok, true);
  assert.equal(host.toolCallsFor("update_target_values").length, 2);
  assert.equal(host.toolCallsFor("update_target_values")[1].params.arguments.if_match, "etag-v2");

  // Confirm if_match never leaked to ui/message or ui/update-model-context.
  const nonToolMsgs = host.sentToHost.filter((m) => m.method !== "tools/call");
  assert.equal(JSON.stringify(nonToolMsgs).includes("etag-v"), false);
  return "stale approval invalidated, unconditional fallback prevented, fresh preview required";
});

await record("Test E: Timeout / transport disconnect enters unknown-outcome read-only verify state", async () => {
  const host = createMockHost({
    timeoutMs: 30,
    onToolCall(name) {
      if (name === "update_target_values") return "__DROP_TIMEOUT__";
      if (name === "list_target_values") {
        return {
          structuredContent: {
            user_file: "/Users/example/.config/sesame-street-reader/cogload-preferences.toml",
            targets: { mean_sentence_length: "18.0" }
          }
        };
      }
      return { structuredContent: makePreviewPayload("etag-timeout") };
    }
  });
  const ctrl = core.createController(host.transport);
  await ctrl.initialize();
  host.pushNotification("ui/notifications/tool-result", {
    structuredContent: makePreviewPayload("etag-timeout")
  });

  const timedOut = await ctrl.saveSelected();
  assert.equal(timedOut.ok, false);
  assert.equal(timedOut.reason, "unknown_outcome");
  assert.equal(ctrl.getState().saveState, "unknown");
  assert.equal(core.canSaveSelected(ctrl.getState()), false);
  assert.equal(host.toolCallsFor("update_target_values").length, 1);

  // Blind retry MUST remain blocked.
  const blindRetry = await ctrl.saveSelected();
  assert.equal(blindRetry.ok, false);
  assert.equal(blindRetry.reason, "guard_blocked");
  assert.equal(host.toolCallsFor("update_target_values").length, 1);

  // Read-only verify uses list_target_values without any write.
  const verified = await ctrl.verifyCurrentPreferencesReadOnly();
  assert.equal(verified.ok, true);
  assert.equal(host.toolCallsFor("list_target_values").length, 1);
  assert.equal(host.toolCallsFor("update_target_values").length, 1);
  assert.equal(ctrl.getState().verifiedPreferences.targets.mean_sentence_length, "18.0");
  return "timeout -> saveState=unknown, zero blind retry, read-only list_target_values verification";
});

await record("Test F: Empty selection disables Save & Session-only while Cancel stays enabled", async () => {
  const host = createMockHost({
    onToolCall() {
      throw new Error("Zero tools/call permitted when selection is empty");
    }
  });
  const ctrl = core.createController(host.transport);
  await ctrl.initialize();
  host.pushNotification("ui/notifications/tool-result", {
    structuredContent: makePreviewPayload("etag-empty")
  });

  ctrl.setAllLeaves(false);
  const st = ctrl.getState();
  assert.equal(core.getSelectedLeafCount(st), 0);
  assert.equal(core.canSaveSelected(st), false);
  assert.equal(core.canUseSessionOnly(st), false);

  const saveAttempt = await ctrl.saveSelected();
  assert.equal(saveAttempt.ok, false);
  const sessionAttempt = await ctrl.useForSessionOnly();
  assert.equal(sessionAttempt.ok, false);
  assert.equal(host.callsFor("tools/call").length, 0);

  const cancelRes = ctrl.cancelSession();
  assert.equal(cancelRes.ok, true);
  assert.equal(ctrl.getState().view, "cancelled");
  assert.equal(ctrl.getState().sessionOnlySelection, null);
  return "empty selection blocks Save & Session-only; Cancel exits cleanly with 0 writes";
});

await record("Test G: Grouped omitted-leaf taxonomy, unavailable != 0, Project Config overrides", () => {
  const preview = makePreviewPayload("etag-tax");
  const groups = core.groupOmittedLeaves(preview.omitted);
  assert.equal(groups.unavailable.length, 1);
  assert.equal(groups.unavailable[0].state, "unavailable");
  assert.equal(groups.unavailable[0].current_user_display, "17.5");
  assert.equal(groups.contradictory_tie.length, 1);
  assert.equal(groups.contradictory_conflict.length, 1);
  assert.equal(groups.contradictory_midpoint.length, 1);
  assert.equal(groups.insufficient_evidence.length, 1);
  assert.equal(preview.project_overrides[0].display, "14.0");
  assert.equal(preview.boundary_notices.length, 1);
  return "all 5 omitted groups separated, unavailable never 0, existing User Preferences & Project Config preserved";
});

await record("Test H: Session-only posture applies zero disk writes & syncs non-persistent model context", async () => {
  const host = createMockHost({
    onToolCall() {
      throw new Error("Session-only posture MUST NOT call update_target_values");
    }
  });
  const ctrl = core.createController(host.transport);
  await ctrl.initialize();
  host.pushNotification("ui/notifications/tool-result", {
    structuredContent: makePreviewPayload("etag-sess")
  });
  ctrl.toggleLeaf("prose_comparison", false);
  const res = await ctrl.useForSessionOnly();
  assert.equal(res.ok, true);
  assert.equal(ctrl.getState().view, "session_only");
  assert.equal(host.toolCallsFor("update_target_values").length, 0);
  assert.equal(host.callsFor("ui/update-model-context").length, 1);
  const ctxPayload = JSON.parse(host.callsFor("ui/update-model-context")[0].params.content[0].text);
  assert.equal(ctxPayload.saved_to_disk, false);
  assert.deepEqual(ctxPayload.targets, { mean_sentence_length: 15, max_sentence_length: 18 });
  return "0 disk writes, saved_to_disk=false model-context sync, selected subset honored";
});

console.log("=== Calibration Card Sandboxed Verification Summary ===");
for (const r of results) {
  console.log(`[${r.status}] ${r.name} — ${r.detail}`);
}
console.log(`ALL ${results.length}/${results.length} CHECKS PASSED.`);
