import { afterEach, beforeEach, describe, expect, test } from "bun:test";
import * as fs from "node:fs";
import * as os from "node:os";
import * as path from "node:path";
import pythonSkillsExtension, {
	classifyRelativePath,
	classifyTarget,
	detectHarness,
	type ExtensionAPILike,
	type ExtensionContextLike,
	extractBashReadTargets,
	extractBashReadTargetsWithCwd,
	getSelfBundleRoot,
	isPythonWorkspace,
	resolveBundleRoot,
	stripReadSelectors,
	toolCallTouchesPython,
} from "../extensions/python-skills.ts";

interface MockHost {
	api: ExtensionAPILike;
	handlers: Map<string, Array<(event: unknown, ctx: ExtensionContextLike) => unknown>>;
	labelsCalled: unknown[][];
	sentMessages: Array<{ message: unknown; options: unknown }>;
	emit: (eventName: string, event: unknown, ctx: ExtensionContextLike) => Promise<unknown[]>;
}

function createMockHost(kind: "omp" | "pi"): MockHost {
	const handlers = new Map<string, Array<(event: unknown, ctx: ExtensionContextLike) => unknown>>();
	const labelsCalled: unknown[][] = [];
	const sentMessages: Array<{ message: unknown; options: unknown }> = [];

	const api: ExtensionAPILike = {
		...(kind === "omp"
			? {
					zod: {},
					setLabel: (label: unknown) => {
						labelsCalled.push([label]);
					},
				}
			: {
					setLabel: (entryId: unknown, label: unknown) => {
						labelsCalled.push([entryId, label]);
					},
				}),
		sendMessage: (message, options) => {
			sentMessages.push({ message, options });
		},
		on: ((event: string, handler: (event: unknown, ctx: ExtensionContextLike) => unknown) => {
			const list = handlers.get(event) ?? [];
			list.push(handler);
			handlers.set(event, list);
		}) as ExtensionAPILike["on"],
	};

	return {
		api,
		handlers,
		labelsCalled,
		sentMessages,
		async emit(eventName: string, event: unknown, ctx: ExtensionContextLike): Promise<unknown[]> {
			const list = handlers.get(eventName) ?? [];
			const results: unknown[] = [];
			for (const fn of list) {
				results.push(await fn(event, ctx));
			}
			return results;
		},
	};
}

describe("python-skills extension helpers", () => {
	test("detectHarness distinguishes OMP from Pi", () => {
		expect(detectHarness(createMockHost("omp").api)).toBe("omp");
		expect(detectHarness(createMockHost("pi").api)).toBe("pi");
	});

	test("getSelfBundleRoot resolves repository root", () => {
		const prevRoot = process.env.PYTHON_SKILLS_ROOT;
		delete process.env.PYTHON_SKILLS_ROOT;
		try {
			const expectedRoot = path.resolve(import.meta.dir, "..");
			expect(getSelfBundleRoot()).toBe(expectedRoot);
			expect(resolveBundleRoot(os.tmpdir())).toBe(expectedRoot);
		} finally {
			if (prevRoot === undefined) delete process.env.PYTHON_SKILLS_ROOT;
			else process.env.PYTHON_SKILLS_ROOT = prevRoot;
		}
	});

	test("stripReadSelectors preserves skill:// scheme and removes line/raw selectors", () => {
		expect(stripReadSelectors("skill://python-skills/index.md:1-50")).toBe("skill://python-skills/index.md");
		expect(stripReadSelectors("skill://python-skills/python.md:1-50:raw")).toBe("skill://python-skills/python.md");
		expect(stripReadSelectors("app.py:-20")).toBe("app.py");
		expect(stripReadSelectors("app.py:10+30")).toBe("app.py");
	});

	test("classifyRelativePath maps bundle tiers", () => {
		expect(classifyRelativePath("SKILL.md")).toEqual(["router_loaded", "SKILL.md"]);
		expect(classifyRelativePath("python.md")).toEqual(["baseline_read", "python.md"]);
		expect(classifyRelativePath("index.md")).toEqual(["index_read", "index.md"]);
		expect(classifyRelativePath("core-language/index.md")).toEqual(["index_read", "core-language/index.md"]);
		expect(classifyRelativePath("core-language/python-error-handling/guide.md")).toEqual([
			"guide_read",
			"core-language/python-error-handling/guide.md",
		]);
		expect(classifyRelativePath("testing-performance/python-testing-patterns/references/advanced-patterns.md")).toEqual([
			"reference_read",
			"testing-performance/python-testing-patterns/references/advanced-patterns.md",
		]);
		expect(classifyRelativePath("hooks/README.md")).toBeNull();
	});

	test("classifyTarget handles skill:// URIs and filesystem paths", () => {
		const root = path.resolve(import.meta.dir, "..");
		expect(classifyTarget("skill://python-skills", root, root)).toEqual(["router_loaded", "SKILL.md"]);
		expect(classifyTarget("skill://python-skills/core-language/index.md:1-40", root, root)).toEqual([
			"index_read",
			"core-language/index.md",
		]);
		expect(classifyTarget("skill://python-skills/python.md:1-50:raw", root, root)).toEqual([
			"baseline_read",
			"python.md",
		]);
		expect(classifyTarget(`${path.join(root, "python.md")}:raw`, root, root)).toEqual([
			"baseline_read",
			"python.md",
		]);
	});

	test("toolCallTouchesPython detects Python files, hashline edits, and bash commands", () => {
		expect(toolCallTouchesPython("read", { path: "src/app.py:1-50" })).toBe(true);
		expect(toolCallTouchesPython("write", { path: "pyproject.toml" })).toBe(true);
		expect(toolCallTouchesPython("read", { path: "requirements-dev.txt" })).toBe(true);
		expect(toolCallTouchesPython("edit", { input: "[app.py#A1B2]\nPUT 1.=1:\n+import sys" })).toBe(true);
		expect(toolCallTouchesPython("bash", { command: "pytest tests/test_app.py" })).toBe(true);
		expect(toolCallTouchesPython("bash", { command: "ruff check ." })).toBe(true);
		expect(toolCallTouchesPython("read", { path: "README.md" })).toBe(false);
		expect(toolCallTouchesPython("bash", { command: "git status" })).toBe(false);
		expect(toolCallTouchesPython("bash", { command: "pkg-config --modversion libuv" })).toBe(false);
		expect(toolCallTouchesPython("bash", { command: "cat requirements-dev.txt" })).toBe(true);
		expect(toolCallTouchesPython("bash", { command: "cat .ruff.toml" })).toBe(true);
	});

	test("extractBashReadTargets captures explicit reads and ignores search/listing commands", () => {
		expect(extractBashReadTargets("cat -n python.md && head -n 20 index.md")).toEqual(["python.md", "index.md"]);
		expect(extractBashReadTargets("rg python.md . && grep -rn foo . && find . -name '*.md' && ls -la")).toEqual([]);
		expect(extractBashReadTargets("sed -n '1,30p' core-language/index.md")).toEqual(["core-language/index.md"]);
		expect(
			extractBashReadTargetsWithCwd("cd /tmp/py && cat core-language/python-error-handling/guide.md", "/other"),
		).toEqual([{ target: "core-language/python-error-handling/guide.md", cwd: "/tmp/py" }]);
	});
});

describe("python-skills extension lifecycle (OMP & Pi)", () => {
	let tmpDir: string;
	let logDir: string;
	let pyWorkspace: string;
	let pySubdirWorkspace: string;
	let nonPyWorkspace: string;
	let prevLogDir: string | undefined;
	let prevRoot: string | undefined;

	beforeEach(() => {
		tmpDir = fs.mkdtempSync(path.join(os.tmpdir(), "python-skills-ext-test-"));
		logDir = path.join(tmpDir, "logs");
		pyWorkspace = path.join(tmpDir, "py-repo");
		pySubdirWorkspace = path.join(tmpDir, "py-subdir-repo");
		nonPyWorkspace = path.join(tmpDir, "polyglot-repo");
		fs.mkdirSync(pyWorkspace, { recursive: true });
		fs.mkdirSync(path.join(pySubdirWorkspace, "pkg"), { recursive: true });
		fs.mkdirSync(nonPyWorkspace, { recursive: true });
		fs.writeFileSync(path.join(pyWorkspace, "pyproject.toml"), "[project]\nname = \"demo\"\n", "utf8");
		fs.writeFileSync(path.join(pySubdirWorkspace, "pkg", "main.py"), "print('hi')\n", "utf8");

		prevLogDir = process.env.PYTHON_SKILLS_LOG_DIR;
		prevRoot = process.env.PYTHON_SKILLS_ROOT;
		process.env.PYTHON_SKILLS_LOG_DIR = logDir;
		delete process.env.PYTHON_SKILLS_ROOT;
	});

	afterEach(() => {
		if (prevLogDir === undefined) delete process.env.PYTHON_SKILLS_LOG_DIR;
		else process.env.PYTHON_SKILLS_LOG_DIR = prevLogDir;

		if (prevRoot === undefined) delete process.env.PYTHON_SKILLS_ROOT;
		else process.env.PYTHON_SKILLS_ROOT = prevRoot;

		fs.rmSync(tmpDir, { recursive: true, force: true });
	});

	test("isPythonWorkspace detects pyproject.toml and *.py one level down", () => {
		expect(isPythonWorkspace(pyWorkspace)).toBe(true);
		expect(isPythonWorkspace(pySubdirWorkspace)).toBe(true);
		expect(isPythonWorkspace(nonPyWorkspace)).toBe(false);
	});

	test("OMP host sets label, nudges once per context, resets on compact/clear, and logs omp harness", async () => {
		const host = createMockHost("omp");
		pythonSkillsExtension(host.api);

		expect(host.labelsCalled).toEqual([["python-skills"]]);

		const ctx: ExtensionContextLike = {
			cwd: pyWorkspace,
			sessionManager: { getSessionId: () => "omp-sess-1" },
		};

		// First before_agent_start injects nudge with attribution: "agent"
		const first = await host.emit("before_agent_start", {}, ctx);
		expect(first).toHaveLength(1);
		const firstObj = first[0] as { message?: { customType: string; display: boolean; attribution?: string; content: string } };
		expect(firstObj.message?.customType).toBe("python-skills-nudge");
		expect(firstObj.message?.display).toBe(false);
		expect(firstObj.message?.attribution).toBe("agent");
		expect(firstObj.message?.content).toContain("index.md");
		expect(firstObj.message?.content).toContain("python.md");
		// Commit the turn via agent_start before testing deduplication
		await host.emit("agent_start", {}, ctx);

		// Second call in same context is deduplicated
		const second = await host.emit("before_agent_start", {}, ctx);
		expect(second).toEqual([undefined]);

		// Compaction resets context nudge without double-logging hook_nudged
		await host.emit("session_compact", {}, ctx);
		const afterCompact = await host.emit("before_agent_start", {}, ctx);
		expect(afterCompact[0]).toMatchObject({ message: { customType: "python-skills-nudge" } });
		await host.emit("agent_start", {}, ctx);

		// session_clear also resets context nudge without double-logging hook_nudged
		await host.emit("session_clear", {}, ctx);
		const afterClear = await host.emit("before_agent_start", {}, ctx);
		expect(afterClear[0]).toMatchObject({ message: { customType: "python-skills-nudge" } });
		await host.emit("agent_start", {}, ctx);

		// tool_result logs skill:// read
		await host.emit(
			"tool_result",
			{ toolName: "read", input: { path: "skill://python-skills/core-language/python-error-handling/guide.md:1-40" } },
			ctx,
		);

		const lines = fs
			.readFileSync(path.join(logDir, "usage.jsonl"), "utf8")
			.trim()
			.split("\n")
			.map((l) => JSON.parse(l) as Record<string, unknown>);

		// hook_nudged logged only once per session even after compaction & clear
		expect(lines).toHaveLength(2);
		expect(lines[0]).toMatchObject({ harness: "omp", session_id: "omp-sess-1", event: "hook_nudged", target: "index.md" });
		expect(lines[1]).toMatchObject({
			harness: "omp",
			session_id: "omp-sess-1",
			event: "guide_read",
			target: "core-language/python-error-handling/guide.md",
		});
	});

	test("OMP host fallback nudge on tool_call returns additionalContext in polyglot repo", async () => {
		const host = createMockHost("omp");
		pythonSkillsExtension(host.api);

		const ctx: ExtensionContextLike = {
			cwd: nonPyWorkspace,
			sessionManager: { getSessionId: () => "omp-sess-2" },
		};

		const beforeRes = await host.emit("before_agent_start", {}, ctx);
		expect(beforeRes).toEqual([undefined]);

		const callRes = await host.emit("tool_call", { toolName: "read", input: { path: "services/api/app.py" } }, ctx);
		expect(callRes[0]).toMatchObject({ additionalContext: expect.stringContaining("Python workspace/file detected.") });
	});

	test("suppresses nudges and telemetry for advisor agent, revive reason, and isError tool results", async () => {
		const host = createMockHost("omp");
		pythonSkillsExtension(host.api);

		const advisorCtx: ExtensionContextLike = {
			cwd: pyWorkspace,
			agent: { name: "advisor" },
			sessionManager: { getSessionId: () => "adv-sess" },
		};
		expect(await host.emit("before_agent_start", {}, advisorCtx)).toEqual([undefined]);
		expect(await host.emit("tool_call", { toolName: "read", input: { path: "app.py" } }, advisorCtx)).toEqual([undefined]);
		await host.emit(
			"tool_result",
			{ toolName: "read", input: { path: "skill://python-skills/index.md" } },
			advisorCtx,
		);

		const normalCtx: ExtensionContextLike = {
			cwd: pyWorkspace,
			sessionManager: { getSessionId: () => "norm-sess" },
		};
		expect(await host.emit("before_agent_start", { reason: "revive" }, normalCtx)).toEqual([undefined]);
		await host.emit(
			"tool_result",
			{ toolName: "read", input: { path: "skill://python-skills/index.md" }, isError: true },
			normalCtx,
		);

		expect(fs.existsSync(path.join(logDir, "usage.jsonl"))).toBe(false);
	});

	test("Pi host never calls 2-arg setLabel, omits attribution, uses sendMessage on tool_call, and logs pi harness", async () => {
		const host = createMockHost("pi");
		pythonSkillsExtension(host.api);

		expect(host.labelsCalled).toEqual([]);

		// Workspace nudge omits OMP-only attribution
		const pyCtx: ExtensionContextLike = {
			cwd: pyWorkspace,
			sessionManager: { getSessionId: () => "pi-sess-1" },
		};
		const wsRes = await host.emit("before_agent_start", {}, pyCtx);
		expect(wsRes[0]).toMatchObject({ message: { customType: "python-skills-nudge", display: false } });
		const wsEntry = wsRes[0];
		const wsMsg = wsEntry && typeof wsEntry === "object" && "message" in wsEntry ? wsEntry.message : null;
		expect(wsMsg && typeof wsMsg === "object" && "attribution" in wsMsg).toBe(false);
		await host.emit("agent_start", {}, pyCtx);

		// Reset via session_tree, then test polyglot fallback via tool_call -> sendMessage
		await host.emit("session_tree", {}, pyCtx);
		const polyCtx: ExtensionContextLike = {
			cwd: nonPyWorkspace,
			sessionManager: { getSessionId: () => "pi-sess-2" },
		};
		const callRes = await host.emit("tool_call", { toolName: "read", input: { path: "scripts/tool.py" } }, polyCtx);
		expect(callRes).toEqual([undefined]);
		expect(host.sentMessages).toHaveLength(1);
		expect(host.sentMessages[0]).toMatchObject({
			message: { customType: "python-skills-nudge", display: false },
			options: { deliverAs: "steer", triggerTurn: true },
		});

		// Telemetry uses harness: "pi"
		const root = path.resolve(import.meta.dir, "..");
		await host.emit(
			"tool_result",
			{ toolName: "bash", input: { command: `cat ${path.join(root, "python.md")}` } },
			polyCtx,
		);

		const lines = fs
			.readFileSync(path.join(logDir, "usage.jsonl"), "utf8")
			.trim()
			.split("\n")
			.map((l) => JSON.parse(l) as Record<string, unknown>);

		expect(lines.some((r) => r.harness === "pi" && r.session_id === "pi-sess-1" && r.event === "hook_nudged")).toBe(true);
		expect(lines.some((r) => r.harness === "pi" && r.session_id === "pi-sess-2" && r.event === "baseline_read")).toBe(true);
	});

	test("OMP before_agent_start retry re-injects nudge without double-logging until agent_start commits", async () => {
		const host = createMockHost("omp");
		pythonSkillsExtension(host.api);

		const ctx: ExtensionContextLike = {
			cwd: pyWorkspace,
			sessionManager: { getSessionId: () => "omp-retry-sess" },
		};

		// Two consecutive before_agent_start emits without agent_start both return { message } and do not log yet
		const attempt1 = await host.emit("before_agent_start", {}, ctx);
		expect(attempt1[0]).toMatchObject({ message: { customType: "python-skills-nudge" } });
		expect(fs.existsSync(path.join(logDir, "usage.jsonl"))).toBe(false);

		const attempt2 = await host.emit("before_agent_start", {}, ctx);
		expect(attempt2[0]).toMatchObject({ message: { customType: "python-skills-nudge" } });
		expect(fs.existsSync(path.join(logDir, "usage.jsonl"))).toBe(false);

		// agent_start commits deduplication and logs hook_nudged once
		await host.emit("agent_start", {}, ctx);
		const attempt3 = await host.emit("before_agent_start", {}, ctx);
		expect(attempt3).toEqual([undefined]);

		const lines = fs
			.readFileSync(path.join(logDir, "usage.jsonl"), "utf8")
			.trim()
			.split("\n")
			.map((l) => JSON.parse(l) as Record<string, unknown>);
		expect(lines).toHaveLength(1);
		expect(lines[0]).toMatchObject({
			harness: "omp",
			session_id: "omp-retry-sess",
			event: "hook_nudged",
			target: "index.md",
		});
	});

	test("OMP multi-path read logs all targets from displayReadTargets and semicolon-delimited input.path", async () => {
		const host = createMockHost("omp");
		pythonSkillsExtension(host.api);

		const ctx: ExtensionContextLike = {
			cwd: nonPyWorkspace,
			sessionManager: { getSessionId: () => "omp-multi-read" },
		};

		await host.emit(
			"tool_result",
			{
				toolName: "read",
				input: { path: "skill://python-skills/python.md;skill://python-skills/core-language/python-error-handling/guide.md" },
				details: {
					displayReadTargets: [
						"skill://python-skills/python.md:1-50",
						"skill://python-skills/core-language/python-error-handling/guide.md:1-40",
					],
				},
			},
			ctx,
		);

		await host.emit(
			"tool_result",
			{
				toolName: "read",
				input: {
					path: "skill://python-skills/python.md:1-20; skill://python-skills/core-language/python-type-safety/guide.md:1-30",
				},
			},
			ctx,
		);

		const lines = fs
			.readFileSync(path.join(logDir, "usage.jsonl"), "utf8")
			.trim()
			.split("\n")
			.map((l) => JSON.parse(l) as Record<string, unknown>);

		expect(lines).toHaveLength(4);
		expect(lines[0]).toMatchObject({ event: "baseline_read", target: "python.md" });
		expect(lines[1]).toMatchObject({ event: "guide_read", target: "core-language/python-error-handling/guide.md" });
		expect(lines[2]).toMatchObject({ event: "baseline_read", target: "python.md" });
		expect(lines[3]).toMatchObject({ event: "guide_read", target: "core-language/python-type-safety/guide.md" });
	});

	test("bash telemetry resolves details.cwd (OMP) and inline cd (Pi) against bundle root", async () => {
		const root = path.resolve(import.meta.dir, "..");

		const ompHost = createMockHost("omp");
		pythonSkillsExtension(ompHost.api);
		const ompCtx: ExtensionContextLike = {
			cwd: nonPyWorkspace,
			sessionManager: { getSessionId: () => "omp-bash-cwd" },
		};
		await ompHost.emit(
			"tool_result",
			{
				toolName: "bash",
				input: { command: "cat core-language/python-error-handling/guide.md" },
				details: { cwd: root },
			},
			ompCtx,
		);

		const piHost = createMockHost("pi");
		pythonSkillsExtension(piHost.api);
		const piCtx: ExtensionContextLike = {
			cwd: nonPyWorkspace,
			sessionManager: { getSessionId: () => "pi-bash-cd" },
		};
		await piHost.emit(
			"tool_result",
			{
				toolName: "bash",
				input: { command: `cd ${JSON.stringify(root)} && cat core-language/python-error-handling/guide.md` },
			},
			piCtx,
		);

		const lines = fs
			.readFileSync(path.join(logDir, "usage.jsonl"), "utf8")
			.trim()
			.split("\n")
			.map((l) => JSON.parse(l) as Record<string, unknown>);

		expect(lines).toHaveLength(2);
		expect(lines[0]).toMatchObject({
			harness: "omp",
			session_id: "omp-bash-cwd",
			project: nonPyWorkspace,
			event: "guide_read",
			target: "core-language/python-error-handling/guide.md",
		});
		expect(lines[1]).toMatchObject({
			harness: "pi",
			session_id: "pi-bash-cd",
			project: nonPyWorkspace,
			event: "guide_read",
			target: "core-language/python-error-handling/guide.md",
		});
	});
});
