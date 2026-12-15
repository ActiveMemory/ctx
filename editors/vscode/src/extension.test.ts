import { describe, it, expect, vi, beforeEach, beforeAll, afterAll, afterEach } from "vitest";
import * as cp from "child_process";
import * as fs from "fs";
import * as os from "os";
import * as path from "path";
import * as vscode from "vscode";

vi.mock("vscode", async () => (await import("./vscodeMock")).createVscodeMock());
vi.mock("child_process");

import { FAKE_CTX, type createVscodeMock } from "./vscodeMock";
// The mocked module's classes, with constructors the real typings hide.
const vs = vscode as unknown as ReturnType<typeof createVscodeMock>;

import {
  runCtx,
  getCtxPath,
  findOnPath,
  ensureCtxAvailable,
  CTX_BINARY,
  GIT_BINARY,
  getWorkspaceRoot,
  getPlatformInfo,
  handler,
  tokenize,
  CLI_COMMANDS,
  SKILLS,
  ATTACHMENT_BUDGET_BYTES,
  activate,
  deactivate,
} from "./extension";

type ExecCallback = (e: unknown, out: string, err: string) => void;

// git runs only by an absolute path from PATH's absolute directories, so
// every test gets a stand-in git on a PATH of its own.
let binDir: string;
let fakeGit: string;
beforeAll(() => {
  binDir = fs.mkdtempSync(path.join(os.tmpdir(), "ctx-vscode-bin-"));
  fakeGit = path.join(binDir, GIT_BINARY);
  fs.writeFileSync(fakeGit, "", { mode: 0o755 });
});
afterAll(() => fs.rmSync(binDir, { recursive: true, force: true }));
beforeEach(() => vi.stubEnv("PATH", binDir));
afterEach(() => vi.unstubAllEnvs());

// Helper: create a fake CancellationToken
function fakeToken(cancelled = false) {
  type Listener = (e: unknown) => unknown;
  const listeners: Listener[] = [];
  return {
    isCancellationRequested: cancelled,
    onCancellationRequested: vi.fn((cb: Listener) => {
      listeners.push(cb);
      return { dispose: vi.fn() };
    }),
    _fire: () => listeners.forEach((cb) => cb(undefined)),
  };
}

function fakeStream() {
  return {
    markdown: vi.fn(),
    progress: vi.fn(),
  };
}

/** execFile error for a process that exited with `code`. */
function exitError(code: number) {
  return Object.assign(new Error(`exit ${code}`), { code });
}

/**
 * Every ctx call exits with `code` and prints `stdout`; git answers
 * rev-parse, and the bootstrap probe (`ctx --version`) a dev build.
 */
function mockExec(stdout: string, code = 0, stderr = "") {
  vi.mocked(cp.execFile).mockImplementation(((
    cmd: string,
    args: string[],
    _opts: unknown,
    cb: ExecCallback
  ) => {
    if (cmd === fakeGit) {
      cb(null, args.includes("--abbrev-ref") ? "main\n" : "abc1234\n", "");
    } else if (args[0] === "--version") {
      cb(null, "ctx version dev\n", "");
    } else {
      cb(code === 0 ? null : exitError(code), stdout, stderr);
    }
    return { kill: vi.fn() };
  }) as never);
}

/** argv of every ctx (non-git) call so far. */
function ctxCalls(): string[][] {
  return vi
    .mocked(cp.execFile)
    .mock.calls.filter((c) => c[0] !== fakeGit)
    .map((c) => c[1] as unknown as string[]);
}

function markdownOf(stream: ReturnType<typeof fakeStream>): string {
  return stream.markdown.mock.calls.map((c) => c[0]).join("\n");
}

async function run(command: string, prompt: string) {
  const stream = fakeStream();
  const res = await CLI_COMMANDS[command](stream as never, prompt, "/test", fakeToken() as never);
  return { stream, res };
}

// First describe: runCtx's guard needs the module before bootstrap.
describe("ctx binary resolution", () => {
  // root/workspace holds a decoy ctx (the cwd), root/bin the real one,
  // root/noexec one without the execute bit, root/dir a directory named
  // like the binary.
  let root: string;
  let real: string;
  beforeAll(() => {
    root = fs.mkdtempSync(path.join(os.tmpdir(), "ctx-path-test-"));
    real = path.join(root, "bin");
    for (const d of ["workspace", "bin", "dir", "noexec"]) {
      fs.mkdirSync(path.join(root, d));
    }
    fs.writeFileSync(path.join(root, "workspace", CTX_BINARY), "", { mode: 0o755 });
    fs.writeFileSync(path.join(real, CTX_BINARY), "", { mode: 0o755 });
    fs.writeFileSync(path.join(root, "noexec", CTX_BINARY), "", { mode: 0o644 });
    fs.mkdirSync(path.join(root, "dir", CTX_BINARY));
  });
  afterAll(() => fs.rmSync(root, { recursive: true, force: true }));
  beforeEach(() => vi.clearAllMocks());

  it("runCtx refuses to run before bootstrap resolves a path", async () => {
    await expect(runCtx(["status"])).rejects.toThrow("not resolved");
    expect(cp.execFile).not.toHaveBeenCalled();
  });

  it("findOnPath skips relative, empty, directory and non-executable entries", async () => {
    const cwd = process.cwd();
    process.chdir(path.join(root, "workspace"));
    try {
      const noexec = process.platform === "win32" ? [] : [path.join(root, "noexec")];
      vi.stubEnv("PATH", [".", "", path.join(root, "dir"), ...noexec, real].join(path.delimiter));
      expect(await findOnPath(CTX_BINARY)).toBe(path.join(real, CTX_BINARY));
      vi.stubEnv("PATH", ["."].join(path.delimiter));
      expect(await findOnPath(CTX_BINARY)).toBeUndefined();
      vi.stubEnv("PATH", "");
      expect(await findOnPath(CTX_BINARY)).toBeUndefined();
      if (process.platform === "win32") {
        vi.stubEnv("PATH", [`"."`, `"${real}"`].join(path.delimiter));
        expect(await findOnPath(CTX_BINARY)).toBe(path.join(real, CTX_BINARY));
      }
    } finally {
      process.chdir(cwd);
    }
  });

  it("ignores a bare ctx.executablePath and stores the absolute PATH copy", async () => {
    mockExec("");
    vi.stubEnv("PATH", real);
    vi.mocked(vscode.workspace.getConfiguration).mockReturnValueOnce({
      get: vi.fn(() => "ctx"),
    } as never);
    await ensureCtxAvailable();
    expect(getCtxPath()).toBe(path.join(real, CTX_BINARY));
  });

  it("uses an absolute ctx.executablePath and runs it", async () => {
    mockExec("");
    await ensureCtxAvailable();
    expect(getCtxPath()).toBe(FAKE_CTX);
    await runCtx(["status"], "/test");
    expect(vi.mocked(cp.execFile).mock.calls.at(-1)?.[0]).toBe(FAKE_CTX);
  });
});

describe("getWorkspaceRoot", () => {
  it("returns first workspace folder path", () => {
    expect(getWorkspaceRoot()).toBe("/test/workspace");
  });

  it("prefers the folder of the active editor in a multi-root window", () => {
    const win = vscode.window as { activeTextEditor: unknown };
    win.activeTextEditor = { document: { uri: { fsPath: "/other/file.ts" } } };
    vi.mocked(vscode.workspace.getWorkspaceFolder).mockReturnValueOnce({
      uri: { fsPath: "/other" },
    } as never);
    expect(getWorkspaceRoot()).toBe("/other");
    win.activeTextEditor = undefined;
  });

  it("returns undefined when no workspace is open", () => {
    const ws = vscode.workspace as { workspaceFolders: unknown };
    const original = ws.workspaceFolders;
    ws.workspaceFolders = undefined;
    expect(getWorkspaceRoot()).toBeUndefined();
    ws.workspaceFolders = original;
  });
});

describe("runCtx", () => {
  beforeEach(() => vi.clearAllMocks());

  it("resolves with output and exit code 0 on success", async () => {
    mockExec("output", 0, "errors");
    const result = await runCtx(["status"]);
    expect(result).toEqual({ stdout: "output", stderr: "errors", code: 0 });
  });

  it("resolves with the real exit code on a non-zero exit", async () => {
    mockExec("drift report", 1);
    const result = await runCtx(["drift"]);
    expect(result.code).toBe(1);
    expect(result.stdout).toBe("drift report");
  });

  it("resolves a non-zero exit even without output", async () => {
    mockExec("", 2);
    expect((await runCtx(["status"])).code).toBe(2);
  });

  it("rejects when the binary cannot start", async () => {
    vi.mocked(cp.execFile).mockImplementation(((_c: unknown, _a: unknown, _o: unknown, cb: ExecCallback) => {
      cb(Object.assign(new Error("spawn ctx ENOENT"), { code: "ENOENT" }), "", "");
      return { kill: vi.fn() };
    }) as never);
    await expect(runCtx(["status"])).rejects.toThrow("ENOENT");
  });

  it("rejects on timeout instead of showing partial output", async () => {
    vi.mocked(cp.execFile).mockImplementation(((_c: unknown, _a: unknown, _o: unknown, cb: ExecCallback) => {
      cb(Object.assign(new Error("timeout"), { killed: true, signal: "SIGTERM" }), "partial", "");
      return { kill: vi.fn() };
    }) as never);
    await expect(runCtx(["agent"])).rejects.toThrow("cancelled or timed out");
  });

  it("rejects immediately when token is already cancelled", async () => {
    await expect(runCtx(["status"], "/test", fakeToken(true) as never)).rejects.toThrow("Cancelled");
    expect(cp.execFile).not.toHaveBeenCalled();
  });

  it("kills the child and rejects when the token fires", async () => {
    const killFn = vi.fn();
    let finish: ExecCallback = () => {};
    vi.mocked(cp.execFile).mockImplementation(((_c: unknown, _a: unknown, _o: unknown, cb: ExecCallback) => {
      finish = cb;
      return { kill: killFn };
    }) as never);

    const token = fakeToken();
    const promise = runCtx(["agent"], "/test", token as never);
    token._fire();
    expect(killFn).toHaveBeenCalled();

    finish(Object.assign(new Error("killed"), { killed: true, signal: "SIGTERM" }), "half", "");
    await expect(promise).rejects.toThrow("cancelled or timed out");
  });

  it("passes cwd and never runs through a shell", async () => {
    mockExec("");
    await runCtx(["status"], "/my/project");
    const opts = vi.mocked(cp.execFile).mock.calls[0][2] as { cwd: string; shell?: unknown };
    expect(opts.cwd).toBe("/my/project");
    expect(opts.shell).toBeUndefined();
  });

  it("closes stdin so a prompting command cannot wait for input", async () => {
    const end = vi.fn();
    vi.mocked(cp.execFile).mockImplementation(((_c: unknown, _a: unknown, _o: unknown, cb: ExecCallback) => {
      process.nextTick(() => cb(null, "", ""));
      return { kill: vi.fn(), stdin: { end } };
    }) as never);
    await runCtx(["why"]);
    expect(end).toHaveBeenCalled();
  });

  it("disposes cancellation listener when process completes", async () => {
    const disposeFn = vi.fn();
    const token = {
      isCancellationRequested: false,
      onCancellationRequested: vi.fn(() => ({ dispose: disposeFn })),
    };
    vi.mocked(cp.execFile).mockImplementation(((_c: unknown, _a: unknown, _o: unknown, cb: ExecCallback) => {
      process.nextTick(() => cb(null, "done", ""));
      return { kill: vi.fn() };
    }) as never);

    await runCtx(["status"], "/test", token as never);
    expect(disposeFn).toHaveBeenCalled();
  });
});

describe("getPlatformInfo", () => {
  it("returns valid goos, goarch, and extension", () => {
    const info = getPlatformInfo();
    expect(["darwin", "linux", "windows"]).toContain(info.goos);
    expect(["amd64", "arm64"]).toContain(info.goarch);
    expect(info.ext).toBe(info.goos === "windows" ? ".exe" : "");
  });
});

describe("tokenize", () => {
  it("keeps double-quoted phrases together", () => {
    expect(tokenize('decision Use Postgres --context "need a db" --x y')).toEqual([
      "decision",
      "Use",
      "Postgres",
      "--context",
      "need a db",
      "--x",
      "y",
    ]);
  });
});

describe("result rendering", () => {
  beforeEach(() => vi.clearAllMocks());

  it("fences successful output", async () => {
    mockExec("3 tasks archived");
    const { stream } = await run("task", "archive");
    expect(markdownOf(stream)).toBe("```\n3 tasks archived\n```");
  });

  it("reports a non-zero exit as such, never as a result", async () => {
    mockExec("Error: unknown flag: --no-color", 1);
    const { stream } = await run("status", "");
    const md = markdownOf(stream);
    expect(md).toContain("`ctx status` exited with code 1.");
    expect(md).toContain("unknown flag");
  });

  it("points at /init when the folder has no .context/", async () => {
    mockExec("Error: no .context here", 1);
    const { stream } = await run("status", "");
    expect(markdownOf(stream)).toContain("@ctx /init");
  });

  it("shows a failed /init without pointing back at /init", async () => {
    mockExec("Error: unknown flag: --caller", 1);
    const { stream } = await run("init", "");
    const md = markdownOf(stream);
    expect(md).toContain("`ctx init --caller vscode` exited with code 1.");
    expect(md).toContain("unknown flag: --caller");
    expect(md).not.toContain("@ctx /init");
    expect(ctxCalls()).toEqual([["init", "--caller", "vscode"]]);
  });

  it("renders spawn failures as errors", async () => {
    vi.mocked(cp.execFile).mockImplementation(((_c: unknown, _a: unknown, _o: unknown, cb: ExecCallback) => {
      cb(Object.assign(new Error("spawn ctx ENOENT"), { code: "ENOENT" }), "", "");
      return { kill: vi.fn() };
    }) as never);
    const { stream } = await run("drift", "");
    expect(markdownOf(stream)).toContain("**Error:**");
  });
});

describe("/task", () => {
  beforeEach(() => vi.clearAllMocks());

  it("shows usage when no subcommand given", async () => {
    mockExec("");
    const { stream, res } = await run("task", "");
    expect(res.metadata.command).toBe("task");
    expect(markdownOf(stream)).toContain("Usage");
    expect(cp.execFile).not.toHaveBeenCalled();
  });

  it("shows usage for complete without a reference", async () => {
    const { stream } = await run("task", "complete");
    expect(markdownOf(stream)).toContain("Usage");
  });

  it.each([
    ["complete Fix login bug", ["task", "complete", "--", "Fix login bug"]],
    ["archive", ["task", "archive"]],
    ["snapshot pre-refactor", ["task", "snapshot", "pre-refactor"]],
    ["snapshot", ["task", "snapshot"]],
  ])("%s", async (prompt, argv) => {
    mockExec("ok");
    await run("task", prompt);
    expect(ctxCalls()).toEqual([argv]);
  });
});

describe("/remind", () => {
  beforeEach(() => vi.clearAllMocks());

  it.each([
    ["", ["remind", "list"]],
    ["list", ["remind", "list"]],
    ["add Check CI status", ["remind", "add", "--", "Check CI status"]],
    ["Check CI status", ["remind", "add", "--", "Check CI status"]],
    ["dismiss 2", ["remind", "dismiss", "2"]],
    ["dismiss", ["remind", "dismiss", "--all"]],
  ])("'%s'", async (prompt, argv) => {
    mockExec("ok");
    await run("remind", prompt);
    expect(ctxCalls()).toEqual([argv]);
  });

  it("shows 'No reminders.' when output is empty", async () => {
    mockExec("");
    const { stream } = await run("remind", "list");
    expect(markdownOf(stream)).toBe("No reminders.");
  });
});

describe("/pad", () => {
  beforeEach(() => vi.clearAllMocks());

  it.each([
    ["", ["pad"]],
    ["add my secret note", ["pad", "add", "--", "my secret note"]],
    // Free text goes after `--`, so a leading "-" is not read as a flag
    ["add - buy milk", ["pad", "add", "--", "- buy milk"]],
    ["show 1", ["pad", "show", "1"]],
    ["rm 2 3", ["pad", "rm", "2", "3"]],
    // `ctx pad edit N [TEXT]`: the text must stay one argument
    ["edit 1 new text", ["pad", "edit", "1", "--", "new text"]],
    ['edit 1 --append "more text" --tag done', ["pad", "edit", "1", "--append", "more text", "--tag", "done"]],
    // The text is kept as typed, up to the first flag of ctx pad edit
    ['edit 1 Run "make lint" first', ["pad", "edit", "1", "--", 'Run "make lint" first']],
    ["edit 3 push with --force-with-lease", ["pad", "edit", "3", "--", "push with --force-with-lease"]],
    ["edit 1 new text --tag=done", ["pad", "edit", "1", "--tag=done", "--", "new text"]],
    // Every ctx pad edit flag passes through, so none replaces the entry
    ["edit 1 -t urgent", ["pad", "edit", "1", "-t", "urgent"]],
    // A short form starts the flags only right after the number: `ls -t`
    // in the text stays text, while one after a long form is a flag
    ["edit 1 new text -t urgent", ["pad", "edit", "1", "--", "new text -t urgent"]],
    ["edit 2 tail -f app.log", ["pad", "edit", "2", "--", "tail -f app.log"]],
    ["edit 2 check disk usage with df -h", ["pad", "edit", "2", "--", "check disk usage with df -h"]],
    ['edit 1 --append " more" -t later', ["pad", "edit", "1", "--append", " more", "-t", "later"]],
    ['edit 2 --label "new name"', ["pad", "edit", "2", "--label", "new name"]],
    ["edit 2 --file ./v2.md", ["pad", "edit", "2", "--file", "./v2.md"]],
    ["edit 2 -f ./v2.md", ["pad", "edit", "2", "-f", "./v2.md"]],
    ["edit 1 --help", ["pad", "edit", "1", "--help"]],
    // A flag left without its value stays last, where ctx reports it
    ["edit 2 new text --tag", ["pad", "edit", "2", "new text", "--tag"]],
    ["mv 1 3", ["pad", "mv", "1", "3"]],
  ])("'%s'", async (prompt, argv) => {
    mockExec("ok");
    await run("pad", prompt);
    expect(ctxCalls()).toEqual([argv]);
  });

  it.each(["add", "rm", "edit", "import"])("shows usage for '%s' without arguments", async (sub) => {
    const { stream } = await run("pad", sub);
    expect(markdownOf(stream)).toContain("Usage");
    expect(cp.execFile).not.toHaveBeenCalled();
  });

  it("shows 'Scratchpad is empty.' when output is empty", async () => {
    mockExec("");
    const { stream } = await run("pad", "");
    expect(markdownOf(stream)).toBe("Scratchpad is empty.");
  });
});

describe("/notify", () => {
  beforeEach(() => vi.clearAllMocks());

  it("shows usage when no message given", async () => {
    const { stream } = await run("notify", "");
    expect(markdownOf(stream)).toContain("Usage");
  });

  it("sends setup to the terminal, so the webhook URL never enters the chat", async () => {
    const { stream } = await run("notify", "setup");
    expect(markdownOf(stream)).toContain("ctx hook notify setup");
    expect(cp.execFile).not.toHaveBeenCalled();
  });

  it.each([
    ["test", ["hook", "notify", "test"]],
    // `ctx hook notify [message]`: the message must stay one argument
    ["build done --event build", ["hook", "notify", "--event", "build", "--", "build done"]],
    // A flag left without its value stays last, where ctx reports it
    ["build done --event", ["hook", "notify", "build done", "--event"]],
  ])("'%s'", async (prompt, argv) => {
    mockExec("ok");
    await run("notify", prompt);
    expect(ctxCalls()).toEqual([argv]);
  });
});

describe("/system", () => {
  beforeEach(() => vi.clearAllMocks());

  it("shows usage when no subcommand given", async () => {
    const { stream } = await run("system", "");
    expect(markdownOf(stream)).toContain("Usage");
  });

  it.each([
    ["resources", ["sysinfo"]],
    ["bootstrap", ["system", "bootstrap"]],
    ["stats", ["usage"]],
    ["message", ["hook", "message", "list"]],
    ["message show check-freshness stale", ["hook", "message", "show", "check-freshness", "stale"]],
  ])("'%s'", async (prompt, argv) => {
    mockExec("ok");
    await run("system", prompt);
    expect(ctxCalls()).toEqual([argv]);
  });
});

describe("/why", () => {
  beforeEach(() => vi.clearAllMocks());

  it("defaults to the manifesto instead of the interactive menu", async () => {
    mockExec("# The ctx Manifesto");
    await run("why", "");
    expect(ctxCalls()).toEqual([["why", "manifesto"]]);
  });
});

describe("/add", () => {
  beforeEach(() => vi.clearAllMocks());

  it("shows usage for an unknown type", async () => {
    const { stream } = await run("add", "idea something");
    expect(markdownOf(stream)).toContain("Usage");
    expect(cp.execFile).not.toHaveBeenCalled();
  });

  it("adds a task with provenance", async () => {
    mockExec("✓ Added to TASKS.md");
    await run("add", 'task Fix login bug --section "Phase 1"');
    expect(ctxCalls()).toEqual([
      [
        "task", "add",
        "--session-id", "01234567", "--branch", "main", "--commit", "abc1234",
        "--section", "Phase 1",
        "--", "Fix login bug",
      ],
    ]);
  });

  it("passes quoted flag values as single arguments and keeps user provenance", async () => {
    mockExec("✓ Added to DECISIONS.md");
    await run(
      "add",
      'decision Use PostgreSQL --context "Need a reliable DB" --rationale ACID --consequence "Ops training" --branch release'
    );
    expect(ctxCalls()).toEqual([
      [
        "decision", "add",
        "--session-id", "01234567", "--commit", "abc1234",
        "--context", "Need a reliable DB", "--rationale", "ACID",
        "--consequence", "Ops training", "--branch", "release",
        "--", "Use PostgreSQL",
      ],
    ]);
  });

  it("never runs git by bare name when PATH has none", async () => {
    mockExec("✓ Added to TASKS.md");
    vi.stubEnv("PATH", "");
    await run("add", 'task Fix login bug --section "Phase 1"');
    const spawned = vi.mocked(cp.execFile).mock.calls.map((c) => c[0]);
    expect(spawned).not.toContain("git");
    expect(spawned).not.toContain(GIT_BINARY);
    expect(ctxCalls()).toEqual([
      [
        "task", "add",
        "--session-id", "01234567", "--branch", "unknown", "--commit", "unknown",
        "--section", "Phase 1",
        "--", "Fix login bug",
      ],
    ]);
  });

  it("adds a convention without provenance", async () => {
    mockExec("✓ Added to CONVENTIONS.md");
    await run("add", "convention Use camelCase --section Naming");
    expect(ctxCalls()).toEqual([["convention", "add", "--section", "Naming", "--", "Use camelCase"]]);
  });

  it.each([
    ["convention Use tabs --section", ["convention", "add", "Use tabs", "--section"]],
    // Provenance goes first, so it never becomes the bare flag's value
    [
      "task Fix login bug --section",
      [
        "task", "add", "Fix login bug",
        "--session-id", "01234567", "--branch", "main", "--commit", "abc1234",
        "--section",
      ],
    ],
  ])("keeps a flag left without its value last, where ctx reports it: '%s'", async (prompt, argv) => {
    mockExec("Error: flag needs an argument: --section", 1);
    await run("add", prompt);
    expect(ctxCalls()).toEqual([argv]);
  });

  it("surfaces the CLI's missing-field error", async () => {
    mockExec("Error: decision requires --context, --rationale, --consequence", 1);
    const { stream } = await run("add", "decision Use PostgreSQL");
    expect(markdownOf(stream)).toContain("exited with code 1");
  });
});

describe("skill-backed commands", () => {
  beforeEach(() => vi.clearAllMocks());

  function fakeModel(fragments: string[]) {
    return {
      sendRequest: vi.fn(async () => ({
        text: (async function* () {
          yield* fragments;
        })(),
      })),
    };
  }

  function request(command: string | undefined, prompt: string, model: unknown, references: unknown[] = []) {
    return { command, prompt, model, references } as never;
  }

  it("grounds the canonical skill in live ctx output and streams the answer", async () => {
    mockExec("# Context Packet");
    const model = fakeModel(["Recommended ", "next"]);
    const stream = fakeStream();
    const res = await handler(request("next", "", model), { history: [] } as never, stream as never, fakeToken() as never);

    expect(res).toEqual({ metadata: { command: "next" } });
    expect(ctxCalls()).toContainEqual(["agent"]);
    expect(ctxCalls()).toContainEqual(["journal", "source", "--limit", "3"]);
    const [messages] = model.sendRequest.mock.calls[0] as unknown as [Array<{ content: string }>];
    expect(messages[0].content).toContain(SKILLS.next.text);
    expect(messages[1].content).toContain("# Context Packet");
    expect(stream.markdown.mock.calls.map((c) => c[0])).toEqual(["Recommended ", "next"]);
  });

  // #file attachments on disk, as file: URIs.
  let files: string;
  beforeAll(() => {
    files = fs.mkdtempSync(path.join(os.tmpdir(), "ctx-attach-"));
  });
  afterAll(() => fs.rmSync(files, { recursive: true, force: true }));

  /** A reference to a new file `name` holding `content`. */
  function attach(name: string, content: string | Buffer) {
    const file = path.join(files, name);
    fs.writeFileSync(file, content);
    return { value: new vs.Uri(file) };
  }

  it("inlines #file attachments", async () => {
    mockExec("packet");
    const model = fakeModel(["ok"]);
    const ref = attach("m1.md", "attached from disk");
    await handler(request("implement", "", model, [ref]), { history: [] } as never, fakeStream() as never, fakeToken() as never);
    const [messages] = model.sendRequest.mock.calls[0] as unknown as [Array<{ content: string }>];
    expect(messages[1].content).toContain("attached from disk");
    expect(messages[1].content).not.toContain("Truncated");
  });

  it("caps #file attachments at one shared budget, reads no further, and says so", async () => {
    mockExec("packet");
    const model = fakeModel(["ok"]);
    const stream = fakeStream();
    const size = 4 * ATTACHMENT_BUDGET_BYTES;
    const big = attach("big.log", Buffer.alloc(size, 0x61));
    const notes = attach("notes.md", "second");
    // Every read from a file handle: none may ask for more than the
    // budget has left, so a huge attachment never lands in memory.
    const handle = await fs.promises.open(big.value.fsPath, "r");
    const read = vi.spyOn(Object.getPrototypeOf(handle), "read");
    await handle.close();
    let requested: number[];
    try {
      await handler(request("implement", "", model, [big, notes]), { history: [] } as never, stream as never, fakeToken() as never);
      requested = read.mock.calls.map((c) => (c[0] as Buffer).length);
    } finally {
      read.mockRestore();
    }
    expect(requested.length).toBeGreaterThan(0);
    expect(requested.reduce((sum, n) => sum + n, 0)).toBeLessThanOrEqual(ATTACHMENT_BUDGET_BYTES);
    expect(vscode.workspace.fs.readFile).not.toHaveBeenCalled();
    const [messages] = model.sendRequest.mock.calls[0] as unknown as [Array<{ content: string }>];
    const sent = messages[1].content;
    expect(sent).toContain("a".repeat(ATTACHMENT_BUDGET_BYTES));
    expect(sent).not.toContain("a".repeat(ATTACHMENT_BUDGET_BYTES + 1));
    expect(sent).not.toContain("second");
    expect(sent).toContain(`Truncated: \`${big.value.fsPath}\` is ${size} bytes; only the first ${ATTACHMENT_BUDGET_BYTES} are included`);
    expect(sent).toContain(`Omitted: \`${notes.value.fsPath}\` is 6 bytes and was not included`);
    expect(markdownOf(stream)).toContain(`\`${big.value.fsPath}\` is ${size} bytes`);
  });

  // Another scheme can only be read whole.
  it("leaves out, unread, an attachment of another scheme that would exceed the budget", async () => {
    mockExec("packet");
    const model = fakeModel(["ok"]);
    const stream = fakeStream();
    vi.mocked(vscode.workspace.fs.stat)
      .mockResolvedValueOnce({ size: ATTACHMENT_BUDGET_BYTES + 1 } as never)
      .mockResolvedValueOnce({ size: 6 } as never);
    vi.mocked(vscode.workspace.fs.readFile).mockResolvedValueOnce(new TextEncoder().encode("second"));
    const big = new vs.Uri("/user/big.json", "vscode-userdata");
    const small = new vs.Uri("/user/settings.json", "vscode-userdata");
    await handler(
      request("implement", "", model, [{ value: big }, { value: small }]),
      { history: [] } as never,
      stream as never,
      fakeToken() as never
    );
    expect(vi.mocked(vscode.workspace.fs.readFile).mock.calls).toEqual([[small]]);
    const [messages] = model.sendRequest.mock.calls[0] as unknown as [Array<{ content: string }>];
    const sent = messages[1].content;
    const note = `Omitted: \`/user/big.json\` is ${ATTACHMENT_BUDGET_BYTES + 1} bytes and was not included`;
    expect(sent).toContain(note);
    expect(sent).toContain("second");
    expect(markdownOf(stream)).toContain(note);
  });

  it("continues the previous skill when a reply has no slash command", async () => {
    mockExec("packet");
    const model = fakeModel(["next question"]);
    const history = [
      new vs.ChatRequestTurn("an auth idea", "brainstorm"),
      new vs.ChatResponseTurn(
        [new vs.ChatResponseMarkdownPart("What problem does it solve?")],
        { metadata: { command: "brainstorm" } }
      ),
    ];
    const res = await handler(
      request(undefined, "logins keep expiring, the status page is wrong", model),
      { history } as never,
      fakeStream() as never,
      fakeToken() as never
    );
    expect(res?.metadata?.command).toBe("brainstorm");
    const [messages] = model.sendRequest.mock.calls[0] as unknown as [Array<{ role: string; content: string }>];
    expect(messages[0].content).toContain(SKILLS.brainstorm.text);
    expect(messages).toContainEqual({ role: "user", content: "/brainstorm an auth idea" });
    expect(messages).toContainEqual({ role: "assistant", content: "What problem does it solve?" });
  });

  it("never sends CLI command turns (e.g. /pad) to the model", async () => {
    mockExec("packet");
    const model = fakeModel(["ok"]);
    const history = [
      new vs.ChatRequestTurn("add api-key=s3cret", "pad"),
      new vs.ChatResponseTurn([new vs.ChatResponseMarkdownPart("Added entry 1.")], {
        metadata: { command: "pad" },
      }),
    ];
    await handler(request("reflect", "", model), { history } as never, fakeStream() as never, fakeToken() as never);
    const [messages] = model.sendRequest.mock.calls[0] as unknown as [Array<{ content: string }>];
    expect(JSON.stringify(messages)).not.toContain("s3cret");
  });

  it("reports model failures instead of throwing", async () => {
    mockExec("packet");
    const model = { sendRequest: vi.fn(async () => Promise.reject(new Error("quota exceeded"))) };
    const stream = fakeStream();
    await handler(request("reflect", "", model), { history: [] } as never, stream as never, fakeToken() as never);
    expect(markdownOf(stream)).toContain("quota exceeded");
  });

  it("lists the @ctx commands and replaces skills @ctx lacks with the command that does the step", async () => {
    mockExec("packet");
    const model = fakeModel(["ok"]);
    await handler(request("wrap-up", "", model), { history: [] } as never, fakeStream() as never, fakeToken() as never);
    const [messages] = model.sendRequest.mock.calls[0] as unknown as [Array<{ content: string }>];
    const preamble = messages[0].content.slice(0, messages[0].content.indexOf(SKILLS["wrap-up"].text));
    for (const command of [...Object.keys(CLI_COMMANDS), ...Object.keys(SKILLS)]) {
      expect(preamble).toContain(`\`/${command}\``);
    }
    expect(preamble).toContain("`ctx handover write`");
    expect(preamble).toContain("`git commit`");
  });
});

describe("natural-language routing", () => {
  beforeEach(() => vi.clearAllMocks());

  it("routes to read-only commands and passes them no arguments", async () => {
    mockExec("ok");
    const res = await handler(
      { command: undefined, prompt: "show me the status of the login task", references: [] } as never,
      { history: [] } as never,
      fakeStream() as never,
      fakeToken() as never
    );
    expect(res?.metadata?.command).toBe("status");
    expect(ctxCalls()).toContainEqual(["status"]);
  });

  it("never mutates context on a keyword match", async () => {
    mockExec("ok");
    await handler(
      { command: undefined, prompt: "is the login task done? remind me to archive it", references: [] } as never,
      { history: [] } as never,
      fakeStream() as never,
      fakeToken() as never
    );
    const mutating = ctxCalls().filter((argv) => ["task", "remind", "pad", "add"].includes(argv[0]));
    expect(mutating).toEqual([]);
  });

  it("falls back to help", async () => {
    mockExec("ok");
    const res = await handler(
      { command: undefined, prompt: "hello", references: [] } as never,
      { history: [] } as never,
      fakeStream() as never,
      fakeToken() as never
    );
    expect(res?.metadata?.command).toBe("help");
  });
});

// Last: activate records an extension context the tests above run without.
describe("session events in a multi-root window", () => {
  // Folders a and b of one window, both with a .context/.
  let root: string;
  let a: string;
  let b: string;
  const ws = vscode.workspace as { workspaceFolders: unknown };
  const win = vscode.window as { activeTextEditor: unknown };
  const folders = ws.workspaceFolders;
  const subscriptions: Array<{ dispose?: () => unknown }> = [];

  /** Puts the active editor in `folder`. */
  function focus(folder: string) {
    win.activeTextEditor = { document: { uri: { fsPath: path.join(folder, "main.go") } } };
    vi.mocked(vscode.workspace.getWorkspaceFolder).mockReturnValue({ uri: { fsPath: folder } } as never);
  }

  /** The folders `ctx system session-event --type <type>` ran in. */
  function eventFolders(type: string): string[] {
    return vi
      .mocked(cp.execFile)
      .mock.calls.filter((c) => (c[1] as unknown as string[]).join(" ").startsWith(`system session-event --type ${type}`))
      .map((c) => (c[2] as { cwd: string }).cwd);
  }

  beforeAll(async () => {
    root = fs.mkdtempSync(path.join(os.tmpdir(), "ctx-roots-"));
    a = path.join(root, "a");
    b = path.join(root, "b");
    for (const folder of [a, b]) {
      fs.mkdirSync(path.join(folder, ".context"), { recursive: true });
    }
    ws.workspaceFolders = [{ uri: { fsPath: a } }, { uri: { fsPath: b } }];
    vi.clearAllMocks();
    mockExec("");
    focus(a);
    activate({ subscriptions, extensionUri: {}, extension: { packageJSON: {} } } as never);
    await vi.waitFor(() => expect(eventFolders("start")).toEqual([a]));
  });
  afterAll(() => {
    subscriptions.forEach((s) => s.dispose?.());
    ws.workspaceFolders = folders;
    win.activeTextEditor = undefined;
    vi.mocked(vscode.workspace.getWorkspaceFolder).mockReset();
    fs.rmSync(root, { recursive: true, force: true });
  });
  beforeEach(() => {
    vi.clearAllMocks();
    mockExec("");
  });

  it("ends the session in the folder that got the start, not the active editor's", async () => {
    focus(b);
    await deactivate();
    expect(eventFolders("end")).toEqual([a]);
  });

  it("also ends the session /init started in another folder", async () => {
    focus(b);
    await CLI_COMMANDS.init(fakeStream() as never, "", b, fakeToken() as never);
    expect(eventFolders("start")).toEqual([b]);
    await deactivate();
    expect(eventFolders("end").sort()).toEqual([a, b].sort());
  });
});
