/**
 * OMP extension port of `.codex/hooks/go-skills/go_skills_hook.py`.
 *
 * Provides:
 * 1. Go workspace nudge on session start / post-compaction / post-clear via `before_agent_start`.
 * 2. Fallback Go file/command nudge via `tool_call` (at most once per context window, for polyglot repos).
 * 3. Silent usage telemetry on `tool_result` (`read` including `skill://go-skills/...`, and explicit `bash` reads)
 *    written to `~/.local/state/go-skills/usage.jsonl` (or `$GO_SKILLS_LOG_DIR/usage.jsonl`),
 *    compatible with `.agents/skills/go-skills/scripts/usage_report.py`.
 *
 * Environment overrides:
 *   GO_SKILLS_ROOT     Override resolved go-skills bundle root.
 *   GO_SKILLS_LOG_DIR  Override usage.jsonl directory (default: ~/.local/state/go-skills).
 */

import * as fs from "node:fs";
import * as os from "node:os";
import * as path from "node:path";
import type { ExtensionAPI } from "@oh-my-pi/pi-coding-agent";

const GO_FILE_NAMES: Record<string, true> = {
	"go.mod": true,
	"go.sum": true,
	"go.work": true,
	".golangci.yml": true,
	".golangci.yaml": true,
};
const READ_COMMANDS: Record<string, true> = {
	cat: true,
	sed: true,
	head: true,
	tail: true,
	nl: true,
	bat: true,
	less: true,
	more: true,
};
const EXCLUDED_COMMANDS: Record<string, true> = {
	rg: true,
	grep: true,
	egrep: true,
	fgrep: true,
	ag: true,
	ack: true,
	find: true,
	fd: true,
	ls: true,
	tree: true,
	wc: true,
};

// Flags that consume a following argument token, per command (so `cat -n file` still captures `file`).
const FLAGS_WITH_ARG: Record<string, Record<string, true>> = {
	head: { "-n": true, "-c": true, "--lines": true, "--bytes": true },
	tail: { "-n": true, "-c": true, "--lines": true, "--bytes": true },
	sed: { "-e": true, "-f": true },
	bat: { "-r": true, "-l": true, "--line-range": true, "--language": true, "--theme": true },
	nl: { "-b": true, "-d": true, "-f": true, "-h": true, "-i": true, "-l": true, "-n": true, "-s": true, "-v": true, "-w": true },
};

const GO_COMMAND_RE = /(?:\.go\b|go\.mod\b|go\.work\b|\.golangci\.ya?ml\b)/;
const SKILL_NAME_RE = /^name:\s*['"]?go-skills['"]?\s*$/m;
const HASHLINE_HEADER_RE = /^\[([^\]]+?)#[0-9A-Fa-f]{4}\]\s*$/gm;
// Strips trailing OMP read selectors such as `:1-50`, `:-20`, `:10+30`, `:1-5,10-20`, `:raw`, `:1-50:raw`.
const READ_SELECTOR_RE = /(?:(?::raw)?(?::(?:(?:\d+(?:-\d*|\+\d+)?|-\d+)(?:,(?:\d+(?:-\d*|\+\d+)?|-\d+))*))?(?::raw)?)$/;

type FunnelEvent =
	| "hook_nudged"
	| "router_loaded"
	| "index_read"
	| "baseline_read"
	| "guide_read"
	| "reference_read";

function expandHome(p: string): string {
	if (p === "~") return os.homedir();
	if (p.startsWith("~/")) return path.join(os.homedir(), p.slice(2));
	return p;
}

export function stripReadSelectors(rawPath: string): string {
	// Keep scheme prefixes intact (e.g. `skill://go-skills/index.md:1-50`).
	const schemeEnd = rawPath.indexOf("://");
	const prefix = schemeEnd >= 0 ? rawPath.slice(0, schemeEnd + 3) : "";
	const rest = schemeEnd >= 0 ? rawPath.slice(schemeEnd + 3) : rawPath;
	return prefix + rest.replace(READ_SELECTOR_RE, "");
}

export function isGoSkillsRoot(dir: string): boolean {
	const skillMd = path.join(dir, "SKILL.md");
	try {
		const stat = fs.statSync(skillMd);
		if (!stat.isFile()) return false;
		const fd = fs.openSync(skillMd, "r");
		try {
			const buf = Buffer.alloc(512);
			const bytes = fs.readSync(fd, buf, 0, 512, 0);
			const head = buf.subarray(0, bytes).toString("utf8");
			return SKILL_NAME_RE.test(head);
		} finally {
			fs.closeSync(fd);
		}
	} catch {
		return false;
	}
}

export function resolveBundleRoot(cwd: string): string | null {
	const envRoot = process.env.GO_SKILLS_ROOT;
	if (envRoot) {
		return path.resolve(expandHome(envRoot));
	}

	const searchBases = [path.resolve(cwd), os.homedir()];
	const relativeCandidates = [
		path.join(".agents", "skills", "go-skills"),
		path.join(".claude", "skills", "go-skills"),
		path.join(".omp", "skills", "go-skills"),
		path.join(".omp", "agent", "skills", "go-skills"),
	];

	for (const base of searchBases) {
		for (const rel of relativeCandidates) {
			const candidate = path.resolve(base, rel);
			if (isGoSkillsRoot(candidate)) {
				return candidate;
			}
		}
	}

	return null;
}

export function getLogPath(): string {
	const envDir = process.env.GO_SKILLS_LOG_DIR;
	const logDir = envDir ? expandHome(envDir) : path.join(os.homedir(), ".local", "state", "go-skills");
	return path.join(logDir, "usage.jsonl");
}

function appendEvent(sessionId: string, project: string, event: FunnelEvent, target: string): void {
	try {
		const lp = getLogPath();
		fs.mkdirSync(path.dirname(lp), { recursive: true });
		const record = {
			ts: new Date().toISOString().replace(/\.\d{3}Z$/, "Z"),
			harness: "omp",
			session_id: sessionId || "unknown",
			project,
			event,
			target,
		};
		fs.appendFileSync(lp, `${JSON.stringify(record)}\n`, "utf8");
	} catch {
		// Telemetry must never break agent execution.
	}
}

export function isGoWorkspace(cwd: string): boolean {
	try {
		if (!fs.statSync(cwd).isDirectory()) return false;
	} catch {
		return false;
	}

	for (const marker of ["go.mod", "go.work"]) {
		try {
			if (fs.statSync(path.join(cwd, marker)).isFile()) return true;
		} catch {
			// continue
		}
	}

	try {
		for (const entry of fs.readdirSync(cwd, { withFileTypes: true })) {
			if (entry.isFile() && entry.name.endsWith(".go")) return true;
			if (entry.isDirectory() && !entry.name.startsWith(".")) {
				try {
					for (const sub of fs.readdirSync(path.join(cwd, entry.name), { withFileTypes: true })) {
						if (sub.isFile() && sub.name.endsWith(".go")) return true;
					}
				} catch {
					// ignore unreadable subdirectory
				}
			}
		}
	} catch {
		return false;
	}

	return false;
}

export function pathLooksLikeGo(candidate: string): boolean {
	if (!candidate) return false;
	const cleaned = stripReadSelectors(candidate.trim());
	const base = path.basename(cleaned);
	return base.endsWith(".go") || Object.hasOwn(GO_FILE_NAMES, base);
}

export function toolCallTouchesGo(toolName: string, input: Record<string, unknown>): boolean {
	if (!["read", "edit", "write", "bash", "ast_grep", "ast_edit"].includes(toolName)) {
		return false;
	}

	const candidates: string[] = [];
	for (const key of ["path", "file_path"]) {
		const val = input[key];
		if (typeof val === "string") candidates.push(val);
	}
	if (Array.isArray(input.paths)) {
		for (const val of input.paths) {
			if (typeof val === "string") candidates.push(val);
		}
	}
	if (toolName === "edit" && typeof input.input === "string") {
		for (const match of input.input.matchAll(HASHLINE_HEADER_RE)) {
			if (match[1]) candidates.push(match[1]);
		}
	}
	if (toolName === "bash" && typeof input.command === "string") {
		if (GO_COMMAND_RE.test(input.command)) return true;
	}

	return candidates.some(pathLooksLikeGo);
}

export function classifyRelativePath(relPosix: string): [FunnelEvent, string] | null {
	const rel = relPosix.replace(/^\/+|\/+$/g, "");
	if (!rel || rel === "SKILL.md") {
		return ["router_loaded", "SKILL.md"];
	}
	if (rel === "golang.md") {
		return ["baseline_read", rel];
	}
	const parts = rel.split("/");
	if (rel === "index.md" || (parts.length === 2 && parts[1] === "index.md")) {
		return ["index_read", rel];
	}
	if (parts.length === 3 && parts[2] === "guide.md") {
		return ["guide_read", rel];
	}
	if (parts.length >= 4 && parts[2] === "references" && rel.endsWith(".md")) {
		return ["reference_read", rel];
	}
	return null;
}

function safeRealpath(p: string): string {
	try {
		return fs.realpathSync(p);
	} catch {
		return path.resolve(p);
	}
}

function resolveBundleRelative(candidate: string, defaultRoot: string | null): string | null {
	const resolved = safeRealpath(candidate);

	if (defaultRoot) {
		const rootReal = safeRealpath(defaultRoot);
		const rel = path.relative(rootReal, resolved);
		if (rel && !rel.startsWith("..") && !path.isAbsolute(rel)) {
			return rel.split(path.sep).join("/");
		}
	}

	// Walk ancestors to catch reads from any installed go-skills bundle (e.g. .agents/skills/go-skills/).
	let dir = path.dirname(resolved);
	while (true) {
		if (isGoSkillsRoot(dir)) {
			const rel = path.relative(dir, resolved);
			if (rel && !rel.startsWith("..") && !path.isAbsolute(rel)) {
				return rel.split(path.sep).join("/");
			}
			return null;
		}
		const parent = path.dirname(dir);
		if (parent === dir) break;
		dir = parent;
	}

	return null;
}

export function classifyTarget(rawTarget: string, cwd: string, defaultRoot: string | null): [FunnelEvent, string] | null {
	const cleaned = stripReadSelectors(rawTarget.trim());
	if (!cleaned) return null;

	// Native OMP skill:// URI support (e.g. `skill://go-skills`, `skill://go-skills/index.md`).
	if (cleaned === "skill://go-skills" || cleaned === "skill://go-skills/") {
		return ["router_loaded", "SKILL.md"];
	}
	if (cleaned.startsWith("skill://go-skills/")) {
		const rel = cleaned.slice("skill://go-skills/".length);
		return classifyRelativePath(rel);
	}

	const expanded = expandHome(cleaned);
	const absPath = path.isAbsolute(expanded) ? expanded : path.resolve(cwd, expanded);
	const rel = resolveBundleRelative(absPath, defaultRoot);
	if (!rel) return null;
	return classifyRelativePath(rel);
}

function shellSplit(segment: string): string[] {
	const tokens: string[] = [];
	let current = "";
	let quote: "'" | '"' | null = null;
	let escape = false;

	for (let i = 0; i < segment.length; i++) {
		const ch = segment[i];
		if (escape) {
			current += ch;
			escape = false;
			continue;
		}
		if (ch === "\\" && quote !== "'") {
			escape = true;
			continue;
		}
		if (quote) {
			if (ch === quote) {
				quote = null;
			} else {
				current += ch;
			}
			continue;
		}
		if (ch === "'" || ch === '"') {
			quote = ch;
			continue;
		}
		if (/\s/.test(ch)) {
			if (current.length > 0) {
				tokens.push(current);
				current = "";
			}
			continue;
		}
		current += ch;
	}
	if (current.length > 0) tokens.push(current);
	return tokens;
}

export function extractBashReadTargets(command: string): string[] {
	const segments = command.split(/\s*(?:&&|\|\||;|\|)\s*/);
	const found: string[] = [];

	for (const rawSeg of segments) {
		const seg = rawSeg.trim();
		if (!seg) continue;
		const tokens = shellSplit(seg);
		if (tokens.length === 0) continue;

		let idx = 0;
		while (idx < tokens.length && /^[A-Za-z_][A-Za-z0-9_]*=/.test(tokens[idx])) {
			idx++;
		}
		if (idx >= tokens.length) continue;

		const cmd = path.basename(tokens[idx]);
		if (Object.hasOwn(EXCLUDED_COMMANDS, cmd) || !Object.hasOwn(READ_COMMANDS, cmd)) continue;

		const cmdArgFlags = Object.hasOwn(FLAGS_WITH_ARG, cmd) ? FLAGS_WITH_ARG[cmd] : undefined;
		let skipNext = false;
		for (const tok of tokens.slice(idx + 1)) {
			if (skipNext) {
				skipNext = false;
				continue;
			}
			if (cmdArgFlags && Object.hasOwn(cmdArgFlags, tok)) {
				skipNext = true;
				continue;
			}
			if (tok.startsWith("-") || tok === ">" || tok === ">>" || tok === "<" || tok === "2>&1") {
				continue;
			}
			if (cmd === "sed" && !tok.endsWith(".md")) {
				continue;
			}
			found.push(tok);
		}
	}

	return found;
}

export function nudgeMessage(root: string): string {
	return (
		`Go workspace/file detected. Consult the go-skills progressive-disclosure TOC at ` +
		`${path.join(root, "index.md")} (and personal defaults at ${path.join(root, "golang.md")}, precedence: ` +
		`project conventions > golang.md > Topic Guide) and open only the matching Category Index and Topic Guide.`
	);
}

export default function goSkillsExtension(pi: ExtensionAPI): void {
	pi.setLabel("go-skills");

	let injectedInCurrentContext = false;
	const loggedNudgeSessions = new Set<string>();

	const recordNudgeOnce = (sessionId: string, cwd: string): void => {
		if (loggedNudgeSessions.has(sessionId)) return;
		loggedNudgeSessions.add(sessionId);
		appendEvent(sessionId, cwd, "hook_nudged", "index.md");
	};

	const resetContextNudge = (): void => {
		injectedInCurrentContext = false;
	};

	pi.on("session_start", resetContextNudge);
	pi.on("session_switch", resetContextNudge);
	pi.on("session_compact", resetContextNudge);
	pi.on("session_clear", resetContextNudge);

	// Session-start / post-compaction nudge for Go workspaces (mirrors Codex SessionStart).
	pi.on("before_agent_start", async (event, ctx) => {
		if ("reason" in event && event.reason === "revive") return;
		if (ctx.agent?.name === "advisor") return;
		if (injectedInCurrentContext) return;
		if (!isGoWorkspace(ctx.cwd)) return;

		const root = resolveBundleRoot(ctx.cwd);
		if (!root) return;

		injectedInCurrentContext = true;
		recordNudgeOnce(ctx.sessionManager.getSessionId(), ctx.cwd);

		return {
			message: {
				customType: "go-skills-nudge",
				content: nudgeMessage(root),
				display: false,
				attribution: "agent",
			},
		};
	});

	// Fallback nudge when a Go file/command is touched in a non-Go-root workspace (mirrors Codex PreToolUse).
	// Wrapped in try/catch so a nudge error can never fail-closed and block tool execution.
	pi.on("tool_call", async (event, ctx) => {
		try {
			if (ctx.agent?.name === "advisor") return;
			if (injectedInCurrentContext) return;
			if (!toolCallTouchesGo(event.toolName, event.input ?? {})) return;

			const root = resolveBundleRoot(ctx.cwd);
			if (!root) return;

			injectedInCurrentContext = true;
			recordNudgeOnce(ctx.sessionManager.getSessionId(), ctx.cwd);

			return {
				additionalContext: nudgeMessage(root),
			};
		} catch {
			return;
		}
	});

	// Silent usage telemetry for go-skills bundle reads (mirrors Codex PostToolUse).
	pi.on("tool_result", async (event, ctx) => {
		try {
			if (event.isError || ctx.agent?.name === "advisor") return;

			const input = event.input ?? {};
			const targets: string[] = [];

			if (event.toolName === "read") {
				const fp = input.path ?? input.file_path;
				if (typeof fp === "string" && fp) {
					targets.push(fp);
				}
			} else if (event.toolName === "bash") {
				const cmd = input.command;
				if (typeof cmd === "string" && cmd) {
					targets.push(...extractBashReadTargets(cmd));
				}
			}

			if (targets.length === 0) return;

			const root = resolveBundleRoot(ctx.cwd);
			const sessionId = ctx.sessionManager.getSessionId();
			const seen = new Set<string>();

			for (const rawTarget of targets) {
				const classified = classifyTarget(rawTarget, ctx.cwd, root);
				if (!classified) continue;
				const key = `${classified[0]}:${classified[1]}`;
				if (seen.has(key)) continue;
				seen.add(key);
				appendEvent(sessionId, ctx.cwd, classified[0], classified[1]);
			}
		} catch {
			// Telemetry must never disrupt tool results.
		}
	});
}
