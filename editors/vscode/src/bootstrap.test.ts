// ensureCtxAvailable and bootstrap: the minimum ctx version, the copy in
// global storage, the download of the extension's own release with its
// .sha256 check and its network failures (an unpublished release, error
// responses, dropped and stalled downloads), two windows downloading at
// once, and bootstrap's retry. A file
// of its own, so the module starts with no extension context and no
// bootstrap run. execFile (the --version probe) and https.get are mocked;
// downloads go to a temp directory.
import { describe, it, expect, vi, beforeAll, beforeEach, afterAll } from "vitest";
import * as cp from "child_process";
import { createHash } from "crypto";
import { EventEmitter } from "events";
import * as fs from "fs";
import * as https from "https";
import * as os from "os";
import * as path from "path";
import { Readable } from "stream";
import * as vscode from "vscode";

vi.mock("vscode", async () => (await import("./vscodeMock")).createVscodeMock());
vi.mock("child_process");
vi.mock("https");

import { version as VERSION } from "../package.json";
import {
  activate,
  bootstrap,
  downloadFile,
  CTX_BINARY,
  ensureCtxAvailable,
  getCtxPath,
  getPlatformInfo,
  handler,
  NETWORK_IDLE_TIMEOUT_MS,
} from "./extension";
import { FAKE_CTX } from "./vscodeMock";

// The release of the extension's own version.
const DOWNLOAD = `https://github.com/ActiveMemory/ctx/releases/download/v${VERSION}`;
// GitHub answers a release download with a redirect to its asset host.
const ASSET_HOST = "https://assets.example/ctx";

// Files the --version probe ran: those that existed when it was called.
const executed: string[] = [];

/**
 * The --version probe: `runs` says whether a binary runs, and a string is
 * the version it reports (true: the extension's own version).
 */
function probe(runs: (bin: string) => boolean | string) {
  vi.mocked(cp.execFile).mockImplementation(((
    bin: string,
    _args: unknown,
    _opts: unknown,
    cb: (e: Error | null, out?: string) => void
  ) => {
    if (fs.existsSync(bin)) {
      executed.push(bin);
    }
    const version = runs(bin);
    if (version === false) {
      cb(new Error("probe failed"));
    } else {
      cb(null, `ctx version ${version === true ? VERSION : version}\n`);
    }
    return {};
  }) as never);
}

// A route that never answers, like a connection that went quiet.
const STALL = Symbol("stall");

/** A mock https request: destroy(err) fails it, as https does. */
class MockRequest extends EventEmitter {
  destroy(err: Error) {
    this.emit("error", err);
  }
}

/**
 * https.get answers a routed URL with its body (200), a redirect, or the
 * status code given; others with 404; a STALL route never answers.
 * Returns the responses handed out and the requests made, by URL.
 */
function serve(
  routes: Record<string, string | Readable | { location: string } | number | typeof STALL>
) {
  const responses: Record<string, { resume: () => unknown }> = {};
  const requests: Record<string, MockRequest> = {};
  vi.mocked(https.get).mockImplementation(((
    url: string,
    _opts: unknown,
    cb: (res: unknown) => void
  ) => {
    const req = (requests[url] = new MockRequest());
    const route = routes[url];
    if (route === STALL) {
      return req;
    }
    const res =
      typeof route === "string" || route instanceof Readable
        ? Object.assign(typeof route === "string" ? Readable.from([Buffer.from(route)]) : route, {
            statusCode: 200,
            headers: {},
          })
        : typeof route === "number"
          ? { statusCode: route, headers: {}, resume: vi.fn() }
          : { statusCode: route ? 302 : 404, headers: route ?? {}, resume: vi.fn() };
    responses[url] = res;
    cb(res);
    return req;
  }) as never);
  return { responses, requests };
}

/** This platform's release asset of the extension's version. */
function asset(): string {
  const { goos, goarch, ext } = getPlatformInfo();
  return `ctx-${VERSION}-${goos}-${goarch}${ext}`;
}

/** This platform's `.sha256` file, in sha256sum's format, for `content`. */
function sumFile(content: string): string {
  return `${createHash("sha256").update(content).digest("hex")}  ${asset()}\n`;
}

beforeEach(() => {
  vi.clearAllMocks();
  executed.length = 0;
});

// Runs before activate, so bootstrap fails. @latest can be an older
// release, and its `go install` build reports dev, so it would run and
// reject the flags @ctx sends.
it("answers a failed bootstrap with the extension's own release, never @latest", async () => {
  probe(() => false);
  const stream = { markdown: vi.fn(), progress: vi.fn() };
  await handler(
    { command: "status", prompt: "" } as never,
    { history: [] } as never,
    stream as never,
    { isCancellationRequested: false, onCancellationRequested: vi.fn() } as never
  );
  const reply = stream.markdown.mock.calls.map((c) => c[0]).join("\n");
  expect(reply).toContain("No usable ctx CLI");
  expect(reply).toContain(`${VERSION} or later`);
  expect(reply).toContain(`/releases/tag/v${VERSION})`);
  expect(reply).toContain(`/cmd/ctx@v${VERSION}`);
  // Until that release is published, only a source build works.
  expect(reply).toContain("`make build`");
  expect(reply).toContain("/cmd/ctx@main`");
  expect(reply).not.toContain("@latest");
  expect(https.get).not.toHaveBeenCalled();
});

// Runs before activate: without an extension context there is nowhere to
// install to.
it("bootstrap fails without downloading, then retries and runs once", async () => {
  probe(() => false);
  await expect(bootstrap()).rejects.toThrow("extension context unavailable");
  expect(https.get).not.toHaveBeenCalled();

  probe(() => true);
  vi.mocked(cp.execFile).mockClear();
  await Promise.all([bootstrap(), bootstrap()]);
  await bootstrap();
  expect(cp.execFile).toHaveBeenCalledTimes(1);
});

describe("ensureCtxAvailable after activation", () => {
  let root: string;
  const storage = { fsPath: "" };
  const ext = getPlatformInfo().ext;
  // The cached copy's name carries the version it was downloaded for.
  const bin = () => path.join(storage.fsPath, `ctx-${VERSION}${ext}`);
  // Downloads left in global storage, short of their checksum.
  const partials = () =>
    fs.existsSync(storage.fsPath)
      ? fs.readdirSync(storage.fsPath).filter((f) => f.endsWith(".download"))
      : [];
  // Only the copy in global storage runs, once it exists: step 1 fails.
  const storedRuns = (p: string) => p === bin() && fs.existsSync(p);
  // The extension's global state, which VS Code shares across windows.
  const globalState = new Map<string, unknown>();

  /** Activates the extension with `state` as its global state. */
  function activateWith(state: Map<string, unknown>) {
    activate({
      subscriptions: [],
      extensionUri: {},
      globalStorageUri: storage,
      globalState: {
        get: (key: string) => state.get(key),
        update: async (key: string, value: unknown) => void state.set(key, value),
      },
    } as never);
  }

  beforeAll(() => {
    root = fs.mkdtempSync(path.join(os.tmpdir(), "ctx-storage-test-"));
    storage.fsPath = path.join(root, "globalStorage");
    // No workspace folder: activate records the context and starts a
    // background bootstrap, a no-op here because the test above already
    // completed one.
    (vscode.workspace as { workspaceFolders: unknown }).workspaceFolders = undefined;
    activateWith(globalState);
  });
  afterAll(() => fs.rmSync(root, { recursive: true, force: true }));
  // VS Code leaves creating the global storage directory to the extension.
  beforeEach(() => fs.rmSync(storage.fsPath, { recursive: true, force: true }));

  /** Routes this platform's binary of the release and its .sha256. */
  function published(body = "binary") {
    return serve({
      [`${DOWNLOAD}/${asset()}.sha256`]: sumFile(body),
      [`${DOWNLOAD}/${asset()}`]: body,
    });
  }

  it("reuses the copy in global storage without downloading", async () => {
    fs.mkdirSync(storage.fsPath);
    fs.writeFileSync(bin(), "");
    probe(storedRuns);
    await ensureCtxAvailable();
    expect(getCtxPath()).toBe(bin());
    expect(https.get).not.toHaveBeenCalled();
  });

  // Copies cached for another version, or under the fixed name used
  // before names carried the version, are never run.
  it("ignores a copy cached for another version and downloads its own", async () => {
    fs.mkdirSync(storage.fsPath);
    for (const name of [`ctx${ext}`, `ctx-0.0.1${ext}`]) {
      fs.writeFileSync(path.join(storage.fsPath, name), "");
    }
    published();
    probe((p) => p.startsWith(storage.fsPath) && fs.existsSync(p));
    await ensureCtxAvailable();
    expect(getCtxPath()).toBe(bin());
    expect(executed).toEqual([bin()]);
  });

  function seedStaleStorage() {
    fs.mkdirSync(storage.fsPath, { recursive: true });
    for (const name of ["ctx", "ctx.exe", "ctx-0.8.0", "ctx-0.8.0.exe"]) {
      fs.writeFileSync(path.join(storage.fsPath, name), "stale");
    }
    fs.writeFileSync(path.join(storage.fsPath, `ctx-${VERSION}${ext}.abc.download`), "part");
    fs.writeFileSync(path.join(storage.fsPath, "notes.txt"), "keep");
    fs.mkdirSync(path.join(storage.fsPath, "ctx-0.7.0"));
    try {
      fs.symlinkSync("notes.txt", path.join(storage.fsPath, "ctx-0.6.0"));
    } catch {
      // Symlinks may require elevation on Windows.
    }
  }

  function expectOnlyPreserved(extra: string[] = []) {
    const kept = fs.readdirSync(storage.fsPath).sort();
    const expected = [
      "ctx-0.7.0",
      `ctx-${VERSION}${ext}.abc.download`,
      "notes.txt",
      ...extra,
    ];
    if (fs.existsSync(path.join(storage.fsPath, "ctx-0.6.0"))) {
      expected.push("ctx-0.6.0");
    }
    expect(kept).toEqual(expected.sort());
  }

  it.each(["configured/PATH", "cached", "downloaded"] as const)(
    "prunes stale cached ctx binaries on the %s resolution path",
    async (mode) => {
      seedStaleStorage();
      if (mode === "configured/PATH") {
        fs.writeFileSync(bin(), "current");
        probe((p) => p === FAKE_CTX && true);
      } else if (mode === "cached") {
        fs.writeFileSync(bin(), "current");
        probe(storedRuns);
      } else {
        published();
        probe(storedRuns);
      }
      await ensureCtxAvailable();
      expectOnlyPreserved([`ctx-${VERSION}${ext}`]);
    }
  );

  it("keeps a stale-named cached binary when explicitly configured as resolvedCtxPath", async () => {
    seedStaleStorage();
    const explicit = path.join(storage.fsPath, "ctx-0.8.0");
    vi.mocked(vscode.workspace.getConfiguration).mockReturnValueOnce({
      get: () => explicit,
    } as never);
    probe((p) => p === explicit && "dev");
    await ensureCtxAvailable();
    expect(getCtxPath()).toBe(explicit);
    expectOnlyPreserved(["ctx-0.8.0"]);
  });

  it("keeps a stale-named cached binary on case-insensitive platforms when configured with different casing", async () => {
    seedStaleStorage();
    const onDisk = path.join(storage.fsPath, "ctx-0.8.0.exe");
    const explicit = path.join(storage.fsPath, "CTX-0.8.0.EXE");
    const originalPlatform = Object.getOwnPropertyDescriptor(process, "platform");
    Object.defineProperty(process, "platform", { value: "win32", configurable: true });
    try {
      vi.mocked(vscode.workspace.getConfiguration).mockReturnValueOnce({
        get: () => explicit,
      } as never);
      probe((p) => p === explicit && "dev");
      await ensureCtxAvailable();
      expect(getCtxPath()).toBe(explicit);
      expectOnlyPreserved(["ctx-0.8.0.exe"]);
      expect(fs.existsSync(onDisk)).toBe(true);
    } finally {
      if (originalPlatform) {
        Object.defineProperty(process, "platform", originalPlatform);
      }
    }
  });

  it("keeps a stale-named cached binary when resolvedCtxPath is a symlink pointing to it", async () => {
    seedStaleStorage();
    const target = path.join(storage.fsPath, "ctx-0.8.0");
    const linkDir = fs.mkdtempSync(path.join(root, "bin-"));
    const linkPath = path.join(linkDir, "ctx");
    try {
      fs.symlinkSync(target, linkPath);
    } catch {
      // Symlinks may require elevation on Windows.
      return;
    }
    vi.mocked(vscode.workspace.getConfiguration).mockReturnValueOnce({
      get: () => linkPath,
    } as never);
    probe((p) => p === linkPath && "dev");
    await ensureCtxAvailable();
    expect(getCtxPath()).toBe(linkPath);
    expectOnlyPreserved(["ctx-0.8.0"]);
  });

  const [major, minor] = VERSION.split(".").map(Number);
  // A later minor whose number sorts before VERSION's as text.
  const laterMinor = `${major}.${minor + 10}.0`;

  it.each(["dev", VERSION, laterMinor, `${major + 1}.0.0`])(
    "runs a ctx that reports version %s, without downloading",
    async (version) => {
      probe((p) => p === FAKE_CTX && version);
      await ensureCtxAvailable();
      expect(getCtxPath()).toBe(FAKE_CTX);
      expect(https.get).not.toHaveBeenCalled();
      expect(vscode.window.showWarningMessage).not.toHaveBeenCalled();
    }
  );

  // An older CLI rejects commands and flags the extension sends.
  it.each(["0.0.0", `${VERSION}-rc.1`, "unknown"])(
    "skips a ctx that reports version %s, names both versions, and installs its own release",
    async (version) => {
      published();
      probe((p) => (p === FAKE_CTX ? version : storedRuns(p)));
      await ensureCtxAvailable();
      expect(getCtxPath()).toBe(bin());
      expect(vscode.window.showWarningMessage).toHaveBeenCalledTimes(1);
      const [warning] = vi.mocked(vscode.window.showWarningMessage).mock.calls[0];
      expect(warning).toContain(FAKE_CTX);
      expect(warning).toContain(`"${version}"`);
      expect(warning).toContain(`${VERSION} or later`);
    }
  );

  // Every window probes it at startup, and each @ctx request probes it
  // again while bootstrap fails.
  it("warns about a too-old ctx once per binary and version, in the global state", async () => {
    published();
    probe((p) => (p === FAKE_CTX ? "0.0.1" : storedRuns(p)));
    await ensureCtxAvailable();
    await ensureCtxAvailable();
    expect(vscode.window.showWarningMessage).toHaveBeenCalledTimes(1);
    const channel = vscode.window.createOutputChannel("ctx");
    expect(channel.appendLine).toHaveBeenCalledTimes(2);
    expect(vi.mocked(channel.appendLine).mock.calls[0][0]).toContain(FAKE_CTX);
    expect(vi.mocked(channel.appendLine).mock.calls[0][0]).toContain('"0.0.1"');
    // A profile whose global state has no record of it is warned.
    activateWith(new Map());
    try {
      await ensureCtxAvailable();
      expect(vscode.window.showWarningMessage).toHaveBeenCalledTimes(2);
    } finally {
      activateWith(globalState);
    }
  });

  it("logs a skipped candidate to the ctx output channel when --version fails", async () => {
    published();
    probe((p) => (p === FAKE_CTX ? false : storedRuns(p)));
    await ensureCtxAvailable();
    expect(getCtxPath()).toBe(bin());
    const channel = vscode.window.createOutputChannel("ctx");
    expect(channel.appendLine).toHaveBeenCalledWith(
      expect.stringContaining(`${FAKE_CTX}: --version failed`)
    );
  });

  it("skips a too-old ctx found on PATH and installs its own release", async () => {
    const dir = fs.mkdtempSync(path.join(os.tmpdir(), "ctx-old-path-"));
    const old = path.join(dir, CTX_BINARY);
    fs.writeFileSync(old, "", { mode: 0o755 });
    vi.stubEnv("PATH", dir);
    vi.mocked(vscode.workspace.getConfiguration).mockReturnValueOnce({ get: () => undefined } as never);
    try {
      published();
      probe((p) => (p === old ? "0.0.0" : storedRuns(p)));
      await ensureCtxAvailable();
      expect(executed[0]).toBe(old);
      expect(getCtxPath()).toBe(bin());
      expect(vscode.window.showWarningMessage).toHaveBeenCalledTimes(1);
      const [warning] = vi.mocked(vscode.window.showWarningMessage).mock.calls[0];
      expect(warning).toContain(old);
      expect(warning).toContain('"0.0.0"');
      expect(warning).toContain(`${VERSION} or later`);
    } finally {
      vi.unstubAllEnvs();
      fs.rmSync(dir, { recursive: true, force: true });
    }
  });

  it("downloads this platform's binary of its own version's release and installs it once its .sha256 matches", async () => {
    const { responses } = serve({
      [`${DOWNLOAD}/${asset()}.sha256`]: sumFile("binary"),
      [`${DOWNLOAD}/${asset()}`]: { location: ASSET_HOST },
      [ASSET_HOST]: "binary",
    });
    probe(storedRuns);
    await ensureCtxAvailable();
    expect(vi.mocked(https.get).mock.calls.map((c) => c[0])).toEqual([
      `${DOWNLOAD}/${asset()}.sha256`,
      `${DOWNLOAD}/${asset()}`,
      ASSET_HOST,
    ]);
    for (const [, options] of vi.mocked(https.get).mock.calls) {
      expect(options).toEqual(expect.objectContaining({ timeout: NETWORK_IDLE_TIMEOUT_MS }));
    }
    // Drained: an unread redirect keeps its request, and its idle timer, alive.
    expect(responses[`${DOWNLOAD}/${asset()}`].resume).toHaveBeenCalled();
    expect(fs.readFileSync(bin(), "utf8")).toBe("binary");
    expect(partials()).toEqual([]);
    if (process.platform !== "win32") {
      expect(fs.statSync(bin()).mode & 0o777).toBe(0o755);
    }
    expect(executed).toEqual([bin()]);
    expect(getCtxPath()).toBe(bin());
  });

  // Every window's extension host bootstraps against the same global
  // storage, so two windows can download at once, as two calls do here.
  it("lets two windows download at once without spoiling each other's file", async () => {
    published();
    probe(storedRuns);
    await Promise.all([ensureCtxAvailable(), ensureCtxAvailable()]);
    expect(fs.readFileSync(bin(), "utf8")).toBe("binary");
    expect(partials()).toEqual([]);
  });

  // Windows will not replace a copy another window is running. A directory
  // put there during the download fails the rename the same way on any OS.
  function installedDuringDownload() {
    serve({
      [`${DOWNLOAD}/${asset()}.sha256`]: sumFile("binary"),
      [`${DOWNLOAD}/${asset()}`]: Readable.from(
        (async function* () {
          fs.mkdirSync(bin());
          yield Buffer.from("binary");
        })()
      ),
    });
  }

  it("uses the copy another window installed when it cannot replace it", async () => {
    installedDuringDownload();
    probe(storedRuns);
    await ensureCtxAvailable();
    expect(getCtxPath()).toBe(bin());
    expect(partials()).toEqual([]);
  });

  it("fails with the rename's error when the copy it cannot replace does not run", async () => {
    installedDuringDownload();
    probe(() => false);
    await expect(ensureCtxAvailable()).rejects.toMatchObject({ syscall: "rename" });
    expect(partials()).toEqual([]);
  });

  it("refuses a download that does not match its .sha256, without running it", async () => {
    serve({
      [`${DOWNLOAD}/${asset()}.sha256`]: sumFile("the published binary"),
      [`${DOWNLOAD}/${asset()}`]: "binary",
    });
    probe(storedRuns);
    await expect(ensureCtxAvailable()).rejects.toThrow(`Checksum mismatch for ${asset()}`);
    expect(fs.existsSync(bin())).toBe(false);
    expect(partials()).toEqual([]);
    expect(executed).toEqual([]);
  });

  // Covers a release with no .sha256 for the binary too: it is never
  // downloaded unchecked.
  it("names the version, the platform and the file when the release is not published", async () => {
    const url = `${DOWNLOAD}/${asset()}.sha256`;
    const { responses } = serve({ [`${DOWNLOAD}/${asset()}`]: "binary" });
    probe(storedRuns);
    const install = ensureCtxAvailable();
    await expect(install).rejects.toThrow(`Release v${VERSION} has no ${asset()}.sha256`);
    const { goos, goarch } = getPlatformInfo();
    await expect(install).rejects.toThrow(`binary for ${goos}/${goarch}`);
    expect(vi.mocked(https.get).mock.calls.map((c) => c[0])).toEqual([url]);
    expect(responses[url].resume).toHaveBeenCalled();
    expect(fs.existsSync(bin())).toBe(false);
  });

  it("deletes a download that matches its .sha256 but fails the --version probe", async () => {
    published("not ctx");
    probe(() => false);
    await expect(ensureCtxAvailable()).rejects.toThrow("failed verification");
    expect(executed).toEqual([bin()]);
    expect(fs.existsSync(bin())).toBe(false);
  });

  it("drains an error response for the binary and writes nothing", async () => {
    const url = `${DOWNLOAD}/${asset()}`;
    const { responses } = serve({ [`${url}.sha256`]: sumFile("binary") });
    probe(storedRuns);
    await expect(ensureCtxAvailable()).rejects.toThrow(`HTTP 404 downloading ${url}`);
    expect(responses[url].resume).toHaveBeenCalled();
    expect(partials()).toEqual([]);
    expect(fs.existsSync(bin())).toBe(false);
  });

  it("drains an error response for the .sha256", async () => {
    const url = `${DOWNLOAD}/${asset()}.sha256`;
    const { responses } = serve({ [url]: 500 });
    probe(storedRuns);
    await expect(ensureCtxAvailable()).rejects.toThrow(`HTTP 500 fetching ${url}`);
    expect(responses[url].resume).toHaveBeenCalled();
  });

  it("deletes a download that drops mid-stream, without running it", async () => {
    const url = `${DOWNLOAD}/${asset()}`;
    serve({
      [`${url}.sha256`]: sumFile("binary"),
      [url]: Readable.from(
        (async function* () {
          yield Buffer.from("bin");
          throw new Error("connection reset");
        })()
      ),
    });
    probe(storedRuns);
    await expect(ensureCtxAvailable()).rejects.toThrow("connection reset");
    expect(partials()).toEqual([]);
    expect(executed).toEqual([]);
  });

  it("fails a download that stalls, naming its URL, without writing anything", async () => {
    const url = `${DOWNLOAD}/${asset()}`;
    const { requests } = serve({
      [`${url}.sha256`]: sumFile("binary"),
      [url]: STALL,
    });
    probe(storedRuns);
    const install = ensureCtxAvailable();
    await vi.waitFor(() => expect(requests[url]).toBeDefined());
    // https emits 'timeout' after NETWORK_IDLE_TIMEOUT_MS without data.
    expect(requests[url].emit("timeout")).toBe(true);
    await expect(install).rejects.toThrow(url);
    expect(partials()).toEqual([]);
    expect(fs.existsSync(bin())).toBe(false);
  });

  // The download is hashed, renamed and run as soon as this resolves; on
  // Linux, running a file still open for writing fails with ETXTBSY.
  it("downloadFile resolves only after closing the file", async () => {
    const body = Readable.from([Buffer.from("binary")]);
    const pipe = vi.spyOn(body, "pipe");
    serve({ [ASSET_HOST]: body });
    await downloadFile(ASSET_HOST, path.join(root, "closed"));
    expect((pipe.mock.calls[0][0] as fs.WriteStream).closed).toBe(true);
  });
});
