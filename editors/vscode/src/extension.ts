import * as vscode from "vscode";
import { execFile } from "child_process";
import { createHash, randomUUID } from "crypto";
import * as fs from "fs";
import * as os from "os";
import * as path from "path";
import * as https from "https";
import { pipeline } from "stream";

// Canonical ctx skills, bundled as text at build time (esbuild's
// `--loader:.md=text`; vitest.config.mts mirrors it). Bundling pins each
// skill body to the ctx commit the extension is built from, and a renamed
// or deleted skill fails the build instead of shipping a dead command.
import blogSkill from "../../../internal/assets/claude/skills/ctx-blog/SKILL.md";
import brainstormSkill from "../../../internal/assets/claude/skills/ctx-brainstorm/SKILL.md";
import consolidateSkill from "../../../internal/assets/claude/skills/ctx-consolidate/SKILL.md";
import implementSkill from "../../../internal/assets/claude/skills/ctx-implement/SKILL.md";
import nextSkill from "../../../internal/assets/claude/skills/ctx-next/SKILL.md";
import reflectSkill from "../../../internal/assets/claude/skills/ctx-reflect/SKILL.md";
import rememberSkill from "../../../internal/assets/claude/skills/ctx-remember/SKILL.md";
import specSkill from "../../../internal/assets/claude/skills/ctx-spec/SKILL.md";
import wrapUpSkill from "../../../internal/assets/claude/skills/ctx-wrap-up/SKILL.md";
// hack/release.sh stamps VERSION into package.json and the CLI release
// alike, so this is both the CLI release the extension downloads and the
// oldest CLI release it runs: an older CLI rejects commands and flags the
// extension sends.
import { version as EXTENSION_VERSION } from "../package.json";

const PARTICIPANT_ID = "ctx.participant";
const GITHUB_REPO = "ActiveMemory/ctx";
// How to install the ctx this extension needs by hand: its own release,
// never @latest, which can be older (and a `go install` build of it
// reports dev, so it would run and reject the flags @ctx sends). Until
// that release is published, only a source build works.
const INSTALL_HINT =
  `@ctx needs ctx ${EXTENSION_VERSION} or later, or a dev build: ` +
  `download [release v${EXTENSION_VERSION}](https://github.com/` +
  `${GITHUB_REPO}/releases/tag/v${EXTENSION_VERSION}), run ` +
  `\`go install github.com/${GITHUB_REPO}/cmd/ctx@v${EXTENSION_VERSION}\`, ` +
  `or build it from a ctx checkout with \`make build\` (or ` +
  `\`go install github.com/${GITHUB_REPO}/cmd/ctx@main\`, a dev build).`;
// What `ctx --version` reports for a build without a release version
// (internal/config/bootstrap.DefaultVersion); it runs at any version.
const DEV_VERSION = "dev";
// A release version as `ctx --version` reports it.
const RELEASE_VERSION = /^\d+\.\d+\.\d+$/;
// File names produced by auto-install in global storage: legacy fixed
// names (`ctx`, `ctx.exe`) and versioned copies (`ctx-<major.minor.patch>`
// with optional `.exe`).
const CACHED_CTX_BINARY = /^ctx(?:-\d+\.\d+\.\d+)?(?:\.exe)?$/;
// Global-state key prefix recording the warning about a too-old ctx,
// followed by `<binary path>@<version>`.
const OLD_CTX_WARNED_KEY = "ctx.oldCtxWarned:";
// GitHub's answer for a release file that is not published.
const HTTP_NOT_FOUND = 404;
// Each release binary ships with `<binary>.sha256` (hack/build-all.sh).
const CHECKSUM_ALGORITHM = "sha256";
const CHECKSUM_SUFFIX = `.${CHECKSUM_ALGORITHM}`;
// A download lands here until its checksum matches.
const PARTIAL_SUFFIX = ".download";
/**
 * How long a release request may receive nothing before it fails. It
 * bounds socket idle time, not the whole download, so a slow download that
 * keeps receiving data is never cut off.
 */
const NETWORK_IDLE_TIMEOUT_MS = 30_000;
// Redirects a release request follows before it fails.
const MAX_REDIRECTS = 5;
// Options for every release request.
const REQUEST_OPTIONS = {
  headers: { "User-Agent": "ctx-vscode" },
  timeout: NETWORK_IDLE_TIMEOUT_MS,
};

interface CtxResult extends vscode.ChatResult {
  metadata: {
    command: string;
  };
}

/** A CLI-backed slash command. `prompt` is the text after the command. */
type Handler = (
  stream: vscode.ChatResponseStream,
  prompt: string,
  cwd: string,
  token: vscode.CancellationToken
) => Promise<CtxResult>;

/** ctx's file name in a PATH directory. */
const CTX_BINARY = process.platform === "win32" ? "ctx.exe" : "ctx";

/** git's file name in a PATH directory. */
const GIT_BINARY = process.platform === "win32" ? "git.exe" : "git";

// Absolute path to the ctx binary, set during bootstrap. Never a bare
// name: see findOnPath.
let resolvedCtxPath: string | undefined;

// Extension context — set during activation
let extensionCtx: vscode.ExtensionContext | undefined;

// Status bar item for context reminders
let reminderStatusBar: vscode.StatusBarItem | undefined;

// Diagnostic output channel ("ctx") — set during activation
let outputChannel: vscode.OutputChannel | undefined;

/** The absolute ctx path bootstrap resolved; undefined until it has. */
function getCtxPath(): string | undefined {
  return resolvedCtxPath;
}

/**
 * First executable `binary` in the absolute PATH entries, or undefined.
 * ctx and git are never run by bare name: on Windows the child's cwd (the
 * workspace) is searched before PATH, so a repo's own ctx.exe or git.exe
 * would run; relative and empty entries resolve against that cwd on every
 * platform. Same lookup as the Pi and OpenCode integrations
 * (specs/opencode-v2-ctx-binary.md).
 */
async function findOnPath(binary: string): Promise<string | undefined> {
  for (let entry of (process.env.PATH ?? "").split(path.delimiter)) {
    if (
      process.platform === "win32" &&
      entry.length >= 2 &&
      entry.startsWith('"') &&
      entry.endsWith('"')
    ) {
      entry = entry.slice(1, -1);
    }
    if (!path.isAbsolute(entry)) {
      continue;
    }
    const candidate = path.join(entry, binary);
    try {
      if ((await fs.promises.stat(candidate)).isFile()) {
        await fs.promises.access(candidate, fs.constants.X_OK);
        return candidate;
      }
    } catch {
      // Missing or not executable: try the next entry.
    }
  }
  return undefined;
}

/**
 * The project root ctx runs in: the workspace folder of the active editor,
 * so a multi-root window targets the project being worked on, falling back
 * to the first folder.
 */
function getWorkspaceRoot(): string | undefined {
  const active = vscode.window.activeTextEditor?.document.uri;
  const folder =
    (active && vscode.workspace.getWorkspaceFolder(active)) ||
    vscode.workspace.workspaceFolders?.[0];
  return folder?.uri.fsPath;
}

/**
 * Map Node.js os values to Go GOOS/GOARCH used in release binary names.
 */
function getPlatformInfo(): { goos: string; goarch: string; ext: string } {
  const platform = os.platform();
  const arch = os.arch();

  let goos: string;
  switch (platform) {
    case "darwin":
      goos = "darwin";
      break;
    case "win32":
      goos = "windows";
      break;
    default:
      goos = "linux";
      break;
  }

  let goarch: string;
  switch (arch) {
    case "arm64":
    case "aarch64":
      goarch = "arm64";
      break;
    default:
      goarch = "amd64";
      break;
  }

  const ext = goos === "windows" ? ".exe" : "";
  return { goos, goarch, ext };
}

/** The error a request fails with after NETWORK_IDLE_TIMEOUT_MS idle. */
function idleTimeoutError(url: string): Error {
  return new Error(`No data from ${url} for ${NETWORK_IDLE_TIMEOUT_MS} ms`);
}

/**
 * Fetch a URL's body as text (follows redirects). Fails if the connection
 * is idle for NETWORK_IDLE_TIMEOUT_MS, or with an error carrying the
 * response's `statusCode` if that is not 200.
 */
function fetchText(url: string): Promise<string> {
  return new Promise((resolve, reject) => {
    const get = (reqUrl: string, redirectCount: number) => {
      if (redirectCount > MAX_REDIRECTS) {
        reject(new Error("Too many redirects"));
        return;
      }
      const req = https.get(reqUrl, REQUEST_OPTIONS, (res) => {
        if (
          res.statusCode &&
          res.statusCode >= 300 &&
          res.statusCode < 400 &&
          res.headers.location
        ) {
          // Drained, so this request ends and its idle timer stops.
          res.resume();
          get(res.headers.location, redirectCount + 1);
          return;
        }
        if (res.statusCode !== 200) {
          res.resume();
          reject(
            Object.assign(new Error(`HTTP ${res.statusCode} fetching ${reqUrl}`), {
              statusCode: res.statusCode,
            })
          );
          return;
        }
        const chunks: Buffer[] = [];
        res.on("data", (chunk: Buffer) => chunks.push(chunk));
        res.on("end", () => resolve(Buffer.concat(chunks).toString()));
        res.on("error", reject);
      });
      // 'timeout' only notifies; destroy turns it into 'error'.
      req.on("timeout", () => req.destroy(idleTimeoutError(reqUrl)));
      req.on("error", reject);
    };
    get(url, 0);
  });
}

/**
 * Download a URL to a local path (follows redirects). Resolves once the
 * file is closed. On an error response, a dropped body, or a connection
 * idle for NETWORK_IDLE_TIMEOUT_MS, it rejects and removes the file.
 */
function downloadFile(url: string, destPath: string): Promise<void> {
  return new Promise((resolve, reject) => {
    const get = (reqUrl: string, redirectCount: number) => {
      if (redirectCount > MAX_REDIRECTS) {
        reject(new Error("Too many redirects"));
        return;
      }
      const req = https.get(reqUrl, REQUEST_OPTIONS, (res) => {
        if (
          res.statusCode &&
          res.statusCode >= 300 &&
          res.statusCode < 400 &&
          res.headers.location
        ) {
          // Drained, so this request ends and its idle timer stops.
          res.resume();
          get(res.headers.location, redirectCount + 1);
          return;
        }
        if (res.statusCode !== 200) {
          res.resume();
          reject(new Error(`HTTP ${res.statusCode} downloading ${reqUrl}`));
          return;
        }
        // Calls back after the file is closed, or on an error in either
        // stream. Only this callback unlinks: a failed request earlier in
        // the redirect chain must not delete the active download.
        pipeline(res, fs.createWriteStream(destPath), (err) => {
          if (err) {
            fs.unlink(destPath, () => reject(err));
            return;
          }
          resolve();
        });
      });
      // 'timeout' only notifies; destroy turns it into 'error'.
      req.on("timeout", () => req.destroy(idleTimeoutError(reqUrl)));
      req.on("error", reject);
    };
    get(url, 0);
  });
}

/**
 * Whether a ctx that reports `version` may run: a dev build, or a release
 * no older than EXTENSION_VERSION, compared number by number.
 */
function meetsMinimumVersion(version: string): boolean {
  if (version === DEV_VERSION) {
    return true;
  }
  if (!RELEASE_VERSION.test(version)) {
    return false;
  }
  const have = version.split(".").map(Number);
  const need = EXTENSION_VERSION.split(".").map(Number);
  const i = have.findIndex((n, k) => n !== need[k]);
  return i < 0 || have[i] > need[i];
}

/**
 * Whether the ctx at `binPath` runs and is recent enough: its
 * `--version` ("ctx version 0.8.1") must meet meetsMinimumVersion. One
 * that runs but is older is skipped with a warning that names its version
 * and the one required, once per binary and version: every window probes
 * it at startup, and each @ctx request again while bootstrap fails. The
 * record is in the global state, which VS Code shares across windows and
 * keeps across restarts. Every skipped candidate is also logged to the
 * "ctx" output channel so diagnostics remain available after the toast is
 * dismissed.
 */
function isCtxUsable(binPath: string): Promise<boolean> {
  return new Promise((resolve) => {
    execFile(binPath, ["--version"], { timeout: 5000 }, (error, stdout) => {
      if (error) {
        outputChannel?.appendLine(
          `@ctx is not using ${binPath}: --version failed (${error.message}).`
        );
        resolve(false);
        return;
      }
      const version = stdout.trim().split(/\s+/).pop() ?? "";
      const usable = meetsMinimumVersion(version);
      if (!usable) {
        const message =
          `@ctx is not using ${binPath}: it reports ctx version ` +
          `"${version}", and @ctx needs ctx ${EXTENSION_VERSION} or later ` +
          `(or a dev build).`;
        outputChannel?.appendLine(message);
        const warned = `${OLD_CTX_WARNED_KEY}${binPath}@${version}`;
        if (!extensionCtx?.globalState.get(warned)) {
          void extensionCtx?.globalState.update(warned, true);
          void vscode.window.showWarningMessage(message);
        }
      }
      resolve(usable);
    });
  });
}

/**
 * Normalize a filesystem path for equality checks, folding case on
 * platforms whose default filesystems are case-insensitive (Windows and
 * macOS, where e.g. VS Code's `Uri.fsPath` lowercases `c:\` while user
 * settings commonly use `C:\`).
 */
function normalizeComparablePath(p: string): string {
  const resolved = path.resolve(p);
  return process.platform === "win32" || process.platform === "darwin"
    ? resolved.toLowerCase()
    : resolved;
}

/** Canonical realpath normalized for comparison, or undefined on error. */
function tryComparableRealpath(p: string): string | undefined {
  try {
    return normalizeComparablePath(fs.realpathSync(p));
  } catch {
    return undefined;
  }
}

/**
 * Remove stale cached ctx binaries (legacy `ctx`/`ctx.exe` and other
 * `ctx-<version>` release copies) from global storage once a usable ctx
 * has been resolved. Keeps `keepName`, `resolvedPath`, directories and
 * symlinks, in-progress `.download` files, and unrelated files. Errors
 * are ignored so cleanup never breaks activation.
 */
function pruneStaleCachedBinaries(keepName: string, resolvedPath: string): void {
  const storagePath = extensionCtx?.globalStorageUri?.fsPath;
  if (!storagePath) {
    return;
  }
  const caseInsensitive = process.platform === "win32" || process.platform === "darwin";
  const normalizedKeep = caseInsensitive ? keepName.toLowerCase() : keepName;
  const normalizedResolved = normalizeComparablePath(resolvedPath);
  const realResolved = tryComparableRealpath(resolvedPath);
  let entries: string[];
  try {
    entries = fs.readdirSync(storagePath);
  } catch {
    return;
  }
  for (const name of entries) {
    if (
      (caseInsensitive ? name.toLowerCase() : name) === normalizedKeep ||
      name.endsWith(PARTIAL_SUFFIX) ||
      !CACHED_CTX_BINARY.test(name)
    ) {
      continue;
    }
    const fullPath = path.join(storagePath, name);
    if (
      normalizeComparablePath(fullPath) === normalizedResolved ||
      (realResolved !== undefined && tryComparableRealpath(fullPath) === realResolved)
    ) {
      continue;
    }
    try {
      if (fs.lstatSync(fullPath).isFile()) {
        fs.unlinkSync(fullPath);
      }
    } catch {
      // Best-effort cleanup (e.g. a binary still open in another window).
    }
  }
}

/**
 * Ensure the ctx CLI binary is available and store its absolute path.
 * The first that runs and reports a dev build or at least
 * EXTENSION_VERSION wins: an absolute `ctx.executablePath` (else ctx in
 * PATH's absolute directories), the copy of this version in the
 * extension's global storage, then this platform's binary of release
 * v<EXTENSION_VERSION>, downloaded into that storage after checking it
 * against the `.sha256` file published with it.
 */
async function ensureCtxAvailable(): Promise<void> {
  const { goos, goarch, ext } = getPlatformInfo();
  const localName = `ctx-${EXTENSION_VERSION}${ext}`;

  // 1. An absolute ctx.executablePath, else ctx in the absolute PATH
  //    entries; a bare or relative name is never run (see findOnPath).
  //    The setting is machine-scoped, so VS Code reads it from user or
  //    remote settings only: a workspace's settings cannot choose it.
  const configured = vscode.workspace
    .getConfiguration("ctx")
    .get<string>("executablePath");
  const candidate =
    configured && path.isAbsolute(configured)
      ? configured
      : await findOnPath(CTX_BINARY);
  if (candidate && (await isCtxUsable(candidate))) {
    resolvedCtxPath = candidate;
    pruneStaleCachedBinaries(localName, candidate);
    return;
  }

  // 2. Check if we already downloaded this version to global storage. The
  //    name carries the version, so an extension update never runs an
  //    older download, nor one cached under the old fixed name.
  if (extensionCtx) {
    const storagePath = extensionCtx.globalStorageUri.fsPath;
    const localBin = path.join(storagePath, localName);
    if (fs.existsSync(localBin) && (await isCtxUsable(localBin))) {
      resolvedCtxPath = localBin;
      pruneStaleCachedBinaries(localName, localBin);
      return;
    }
  }

  // 3. Download this version's release from GitHub, never the latest:
  //    the latest can be older than the CLI the extension needs.
  if (!extensionCtx) {
    throw new Error(
      "ctx binary not found and extension context unavailable for auto-install."
    );
  }

  const storagePath = extensionCtx.globalStorageUri.fsPath;
  fs.mkdirSync(storagePath, { recursive: true });

  const expectedName = `ctx-${EXTENSION_VERSION}-${goos}-${goarch}${ext}`;
  const assetUrl =
    `https://github.com/${GITHUB_REPO}/releases/download/` +
    `v${EXTENSION_VERSION}/${expectedName}`;
  // sha256sum format: "<hex digest>  <file name>". Every release
  // publishes one per binary, so a missing one means the release, or its
  // binary for this platform, is not published.
  const sumFile = await fetchText(assetUrl + CHECKSUM_SUFFIX).catch((err) => {
    throw err.statusCode === HTTP_NOT_FOUND
      ? new Error(
          `Release v${EXTENSION_VERSION} has no ${expectedName}` +
            `${CHECKSUM_SUFFIX}: it is not published yet, or has no ` +
            `binary for ${goos}/${goarch}.`
        )
      : err;
  });
  const [expectedSum] = sumFile.trim().split(/\s+/);

  // The download moves into place only once its checksum matches, so
  // neither this run nor step 2 of a later session runs unverified bytes.
  // Every window's extension host bootstraps against this same storage,
  // so each download writes a file of its own.
  const localBin = path.join(storagePath, localName);
  const partialBin = path.join(
    storagePath,
    `${localName}.${randomUUID()}${PARTIAL_SUFFIX}`
  );
  await downloadFile(assetUrl, partialBin);
  const actualSum = createHash(CHECKSUM_ALGORITHM)
    .update(fs.readFileSync(partialBin))
    .digest("hex");
  if (actualSum !== expectedSum.toLowerCase()) {
    fs.unlinkSync(partialBin);
    throw new Error(`Checksum mismatch for ${expectedName}.`);
  }

  // Make executable on Unix, before it appears at localBin
  if (goos !== "windows") {
    fs.chmodSync(partialBin, 0o755);
  }
  try {
    fs.renameSync(partialBin, localBin);
  } catch (err) {
    fs.unlinkSync(partialBin);
    // Windows will not replace a copy another window is running.
    if (!(await isCtxUsable(localBin))) {
      throw err;
    }
  }

  // Verify the downloaded binary works
  if (!(await isCtxUsable(localBin))) {
    fs.unlinkSync(localBin);
    throw new Error("Downloaded ctx binary failed verification.");
  }

  resolvedCtxPath = localBin;
  pruneStaleCachedBinaries(localName, localBin);
}

// Bootstrap state — ensures we only download once per session
let bootstrapPromise: Promise<void> | undefined;
let bootstrapDone = false;

async function bootstrap(): Promise<void> {
  if (bootstrapDone) {
    return;
  }
  if (!bootstrapPromise) {
    bootstrapPromise = ensureCtxAvailable().then(
      () => {
        bootstrapDone = true;
      },
      (err) => {
        // Reset so next attempt can retry
        bootstrapPromise = undefined;
        throw err;
      }
    );
  }
  return bootstrapPromise;
}

/**
 * Merge stdout and stderr without duplicating lines that appear in both.
 * Cobra prints errors to both streams — naive concatenation doubles them.
 */
function mergeOutput(stdout: string, stderr: string): string {
  const out = stdout.trim();
  const err = stderr.trim();
  if (!out) return err;
  if (!err) return out;
  // If stderr content already appears in stdout, skip it
  if (out.includes(err)) return out;
  if (err.includes(out)) return err;
  return out + "\n" + err;
}

/**
 * Result of a completed `ctx` process. `code` is the exit code: callers
 * must check it, because a failing command still prints output (an unknown
 * flag prints usage and exits 1).
 */
interface CtxRun {
  stdout: string;
  stderr: string;
  code: number;
}

/**
 * Run ctx without a shell: arguments reach the binary verbatim, so free
 * text from the chat prompt can neither split into extra arguments nor
 * inject shell syntax. The binary is the absolute path bootstrap
 * resolved, never a bare name, so the workspace cwd cannot supply its
 * own ctx (see findOnPath); before bootstrap it rejects. stdin is closed
 * at once, so a command that would prompt (`ctx why` with no document,
 * an add with no content) fails fast with its own message instead of
 * waiting for the timeout.
 *
 * Resolves for any exit code; rejects only when there is no complete
 * result to show: the process could not start, its output overflowed the
 * buffer, or it was cancelled, timed out, or killed.
 */
function runCtx(
  args: string[],
  cwd?: string,
  token?: vscode.CancellationToken
): Promise<CtxRun> {
  const ctxPath = getCtxPath();
  return new Promise((resolve, reject) => {
    if (!ctxPath) {
      reject(new Error("ctx binary not resolved yet"));
      return;
    }
    if (token?.isCancellationRequested) {
      reject(new Error("Cancelled"));
      return;
    }
    let disposed = false;
    // `disposable` is declared, not const-initialized: the cancellation
    // listener can only register after `child` exists, and mocked
    // execFile (vitest) fires the callback synchronously, so a
    // const-declared-later pattern would TDZ-trap.
    // eslint-disable-next-line prefer-const
    let disposable: { dispose(): void } | undefined;
    const child = execFile(
      ctxPath,
      args,
      { cwd, maxBuffer: 1024 * 1024, timeout: 30000 },
      (error, stdout, stderr) => {
        if (!disposed) {
          disposed = true;
          disposable?.dispose();
        }
        if (!error) {
          resolve({ stdout, stderr, code: 0 });
          return;
        }
        const err = error as NodeJS.ErrnoException & {
          killed?: boolean;
          signal?: NodeJS.Signals | null;
          code?: number | string;
        };
        // Killed by cancellation, the 30s timeout, or a signal: the
        // output is partial and must not be presented as a result.
        if (err.killed || err.signal || token?.isCancellationRequested) {
          reject(
            new Error(
              `\`ctx ${args.join(" ")}\` was cancelled or timed out` +
                (err.signal ? ` (${err.signal})` : "")
            )
          );
          return;
        }
        // A string code is a spawn or buffer failure (ENOENT,
        // ERR_CHILD_PROCESS_STDIO_MAXBUFFER), not an exit status.
        if (typeof err.code !== "number") {
          reject(error);
          return;
        }
        resolve({ stdout, stderr, code: err.code });
      }
    );
    child.stdin?.end();
    disposable = token?.onCancellationRequested(() => {
      child.kill();
    });
  });
}

/**
 * Run `git` with a timeout and cancellation, mirroring runCtx. git runs
 * by the absolute path findOnPath returns, never by bare name, so a git
 * in the workspace cannot run in its place. Resolves with stdout; rejects
 * when PATH's absolute directories hold no git (provenance then falls
 * back to `unknown`), on non-zero exit, timeout, or cancel.
 */
async function execGit(
  args: string[],
  cwd: string,
  token?: vscode.CancellationToken
): Promise<string> {
  const git = await findOnPath(GIT_BINARY);
  if (!git) {
    throw new Error("git not found on PATH");
  }
  return new Promise((resolve, reject) => {
    if (token?.isCancellationRequested) {
      reject(new Error("Cancelled"));
      return;
    }
    let disposed = false;
    // eslint-disable-next-line prefer-const
    let disposable: { dispose(): void } | undefined;
    const child = execFile(
      git,
      args,
      { cwd, timeout: 30000, maxBuffer: 1024 * 1024 },
      (error, stdout) => {
        if (!disposed) {
          disposed = true;
          disposable?.dispose();
        }
        if (error) {
          reject(error);
          return;
        }
        resolve(stdout);
      }
    );
    disposable = token?.onCancellationRequested(() => child.kill());
  });
}

/**
 * Check if .context/ directory exists in the workspace root.
 */
function hasContextDir(cwd: string): boolean {
  return fs.existsSync(path.join(cwd, ".context"));
}

function fence(text: string): string {
  return "```\n" + text + "\n```";
}

function errorMarkdown(title: string, err: unknown): string {
  return `**Error:** ${title}.\n\n` + fence(err instanceof Error ? err.message : String(err));
}

function result(command: string): CtxResult {
  return { metadata: { command } };
}

/**
 * Run ctx and render the outcome. A non-zero exit is shown as such, with
 * the CLI's own output, never as a normal result; when the folder has no
 * .context/ yet, it also points at /init, unless /init is what failed.
 * Returns whether ctx exited 0.
 */
async function runAndRender(
  stream: vscode.ChatResponseStream,
  cwd: string,
  token: vscode.CancellationToken,
  args: string[],
  progress: string,
  emptyMessage: string,
  fenced = true
): Promise<boolean> {
  stream.progress(progress);
  let run: CtxRun;
  try {
    run = await runCtx(args, cwd, token);
  } catch (err: unknown) {
    stream.markdown(errorMarkdown(`\`ctx ${args.join(" ")}\` did not complete`, err));
    return false;
  }
  const output = mergeOutput(run.stdout, run.stderr);
  if (run.code !== 0) {
    stream.markdown(
      `**\`ctx ${args.join(" ")}\` exited with code ${run.code}.**\n\n` +
        fence(output || "(no output)") +
        (args[0] === "init" || hasContextDir(cwd)
          ? ""
          : "\n\nThis folder has no `.context/` yet. Run `@ctx /init` to set it up.")
    );
    return false;
  }
  stream.markdown(!output ? emptyMessage : fenced ? fence(output) : output);
  return true;
}

/** A command that runs one fixed ctx invocation and ignores its prompt. */
function simple(
  command: string,
  args: string[],
  progress: string,
  emptyMessage: string,
  fenced = true
): Handler {
  return async (stream, _prompt, cwd, token) => {
    await runAndRender(stream, cwd, token, args, progress, emptyMessage, fenced);
    return result(command);
  };
}

/** A command whose first word selects one of `allowed` ctx subcommands. */
function subcommands(
  command: string,
  allowed: string[],
  usage: string
): Handler {
  return async (stream, prompt, cwd, token) => {
    const sub = prompt.trim().split(/\s+/)[0]?.toLowerCase();
    if (!sub || !allowed.includes(sub)) {
      stream.markdown(usage);
      return result(command);
    }
    const args = [command, sub];
    await runAndRender(stream, cwd, token, args, `Running ctx ${args.join(" ")}...`, `\`ctx ${args.join(" ")}\` completed.`);
    return result(command);
  };
}

/** A "double-quoted phrase" (group 1, without the quotes) or a bare word. */
const WORD = /"([^"]*)"|(\S+)/g;

/**
 * Split a prompt into words, keeping "double-quoted phrases" together so
 * flag values like `--context "why we chose it"` survive as one argument.
 */
function tokenize(prompt: string): string[] {
  return [...prompt.matchAll(WORD)].map((m) => m[1] ?? m[2]);
}

/** Leading words joined as free text, then everything from the first `--flag` on. */
function splitFlags(words: string[]): { text: string; flags: string[] } {
  const at = words.findIndex((w) => w.startsWith("--"));
  return at < 0
    ? { text: words.join(" "), flags: [] }
    : { text: words.slice(0, at).join(" "), flags: words.slice(at) };
}

/**
 * Flags, then the text after `--`, so text starting with "-" is not read as
 * a flag. A last flag that may still wait for its value would take the `--`
 * as that value, so then the text goes first and ctx reports the flag.
 */
function flagsThenText(flags: string[], text: string): string[] {
  if (!text) return flags;
  const last = flags.at(-1) ?? "";
  return last.startsWith("-") && !last.includes("=") ? [text, ...flags] : [...flags, "--", text];
}

const SESSION_START = ["system", "session-event", "--type", "start", "--caller", "vscode"];
const SESSION_END = ["system", "session-event", "--type", "end", "--caller", "vscode"];
const REMINDER_CHECK = ["remind", "list"];

/** ctx invocations the extension makes outside chat requests. */
const BACKGROUND_INVOCATIONS = [SESSION_START, SESSION_END, REMINDER_CHECK];

// Folders that got a session start; deactivate ends the session in each.
const sessionFolders = new Set<string>();

/** Start a session in `cwd`, and record it for deactivate. */
function startSession(cwd: string): void {
  sessionFolders.add(cwd);
  runCtx(SESSION_START, cwd).catch(() => {});
}

async function handleInit(
  stream: vscode.ChatResponseStream,
  _prompt: string,
  cwd: string,
  token: vscode.CancellationToken
): Promise<CtxResult> {
  const ok = await runAndRender(
    stream,
    cwd,
    token,
    ["init", "--caller", "vscode"],
    "Initializing .context/ directory...",
    "`.context/` initialized. Run `@ctx /status` to see your project context."
  );
  if (ok) {
    // Copilot reads .github/copilot-instructions.md natively, so plain
    // Copilot Chat picks up the project context too.
    await runAndRender(
      stream,
      cwd,
      token,
      ["setup", "copilot", "--write"],
      "Generating Copilot instructions...",
      "`.github/copilot-instructions.md` generated for Copilot context loading."
    );
    // activate() skipped session-start: .context/ did not exist yet.
    startSession(cwd);
  }
  return result("init");
}

async function handleAgent(
  stream: vscode.ChatResponseStream,
  prompt: string,
  cwd: string,
  token: vscode.CancellationToken
): Promise<CtxResult> {
  const args = ["agent"];
  const budget = prompt.match(/(?:--budget\s+|budget\s+)(\d+)/);
  if (budget) {
    args.push("--budget", budget[1]);
  }
  await runAndRender(stream, cwd, token, args, "Generating AI-ready context packet...", "Empty context packet.", false);
  return result("agent");
}

async function handleRecall(
  stream: vscode.ChatResponseStream,
  prompt: string,
  cwd: string,
  token: vscode.CancellationToken
): Promise<CtxResult> {
  const words = prompt.trim().split(/\s+/).filter(Boolean);
  let args: string[];
  if (words[0]?.toLowerCase() === "show") {
    const id = words.slice(1).join(" ");
    if (!id) {
      stream.markdown("**Usage:** `@ctx /recall show <session-id>`");
      return result("recall");
    }
    args = ["journal", "source", "--show", id];
  } else {
    args = ["journal", "source"];
    const limit = prompt.match(/(?:--limit\s+|limit\s+)(\d+)/);
    if (limit) {
      args.push("--limit", limit[1]);
    }
  }
  await runAndRender(stream, cwd, token, args, "Loading session history...", "No session history found.");
  return result("recall");
}

async function handleSetup(
  stream: vscode.ChatResponseStream,
  prompt: string,
  cwd: string,
  token: vscode.CancellationToken
): Promise<CtxResult> {
  const words = prompt.trim().split(/\s+/).filter(Boolean);
  const preview = words.includes("preview") || words.includes("--preview");
  const tool = words.find((w) => w !== "preview" && w !== "--preview") || "copilot";
  const args = ["setup", tool];
  if (!preview) {
    args.push("--write");
  }
  await runAndRender(
    stream,
    cwd,
    token,
    args,
    preview ? `Previewing ${tool} integration config...` : `Generating ${tool} integration config...`,
    preview ? `No output for **${tool}** preview.` : `Integration config for **${tool}** generated.`
  );
  return result("setup");
}

const ENTRY_TYPES = ["task", "decision", "learning", "convention"];

/**
 * Provenance flags for `ctx task|decision|learning add`, which the CLI
 * requires. VS Code exposes no AI session ID, so the window session ID
 * stands in for it.
 */
async function provenanceFlags(
  cwd: string,
  token: vscode.CancellationToken
): Promise<string[]> {
  const git = (...args: string[]) =>
    execGit(args, cwd, token).then(
      (out) => out.trim() || "unknown",
      () => "unknown"
    );
  const [branch, commit] = await Promise.all([
    git("rev-parse", "--abbrev-ref", "HEAD"),
    git("rev-parse", "--short", "HEAD"),
  ]);
  return [
    "--session-id",
    vscode.env.sessionId.slice(0, 8),
    "--branch",
    branch,
    "--commit",
    commit,
  ];
}

async function handleAdd(
  stream: vscode.ChatResponseStream,
  prompt: string,
  cwd: string,
  token: vscode.CancellationToken
): Promise<CtxResult> {
  const [first, ...words] = tokenize(prompt);
  const type = first?.toLowerCase();
  if (!type || !ENTRY_TYPES.includes(type)) {
    stream.markdown(
      "**Usage:** `@ctx /add <type> <text> [flags]`\n\n" +
        "| Type | Required flags |\n" +
        "|------|----------------|\n" +
        '| `task` | `--section "<phase>"` |\n' +
        '| `decision` | `--context "..." --rationale "..." --consequence "..."` |\n' +
        '| `learning` | `--context "..." --lesson "..." --application "..."` |\n' +
        '| `convention` | `--section "<section>"` |\n\n' +
        "Quote multi-word values. Provenance (`--session-id`, `--branch`, " +
        "`--commit`) is filled in automatically.\n\n" +
        'Example: `@ctx /add task Fix the login redirect loop --section "Phase 1"`'
    );
    return result("add");
  }
  const { text, flags } = splitFlags(words);
  if (type !== "convention") {
    // Provenance goes first (in its own order: the loop runs backwards), so
    // the user's last flag stays last, where flagsThenText checks it.
    const provenance = await provenanceFlags(cwd, token);
    for (let i = provenance.length - 2; i >= 0; i -= 2) {
      if (!flags.includes(provenance[i])) {
        flags.unshift(provenance[i], provenance[i + 1]);
      }
    }
  }
  // No --section default: the CLI makes the caller choose the section,
  // so a catch-all never quietly collects every entry.
  const args = [type, "add", ...flagsThenText(flags, text)];
  await runAndRender(stream, cwd, token, args, `Adding ${type}...`, `Added **${type}**.`);
  return result("add");
}

async function handleTask(
  stream: vscode.ChatResponseStream,
  prompt: string,
  cwd: string,
  token: vscode.CancellationToken
): Promise<CtxResult> {
  const parts = prompt.trim().split(/\s+/);
  const subcmd = parts[0]?.toLowerCase();
  const rest = parts.slice(1).join(" ");

  let args: string[];
  switch (subcmd) {
    case "complete":
      if (!rest) {
        stream.markdown(
          "**Usage:** `@ctx /task complete <task-id-or-text>`\n\n" +
            "Example: `@ctx /task complete 3` or `@ctx /task complete Fix login bug`"
        );
        return result("task");
      }
      args = ["task", "complete", "--", rest];
      break;
    case "archive":
      args = ["task", "archive"];
      break;
    case "snapshot":
      args = rest ? ["task", "snapshot", rest] : ["task", "snapshot"];
      break;
    default:
      stream.markdown(
        "**Usage:** `@ctx /task <subcommand>`\n\n" +
          "| Subcommand | Description |\n" +
          "|------------|-------------|\n" +
          "| `complete <ref>` | Mark a task as completed |\n" +
          "| `archive` | Move completed tasks to archive |\n" +
          "| `snapshot [name]` | Create point-in-time snapshot |\n\n" +
          "Add tasks with `@ctx /add task ...`."
      );
      return result("task");
  }
  await runAndRender(stream, cwd, token, args, `Running ctx ${args.join(" ")}...`, `\`ctx ${args.join(" ")}\` completed.`);
  return result("task");
}

async function handleRemind(
  stream: vscode.ChatResponseStream,
  prompt: string,
  cwd: string,
  token: vscode.CancellationToken
): Promise<CtxResult> {
  const parts = prompt.trim().split(/\s+/);
  const subcmd = parts[0]?.toLowerCase();
  const rest = parts.slice(1).join(" ");

  let args: string[];
  switch (subcmd) {
    case "dismiss":
    case "rm":
      args = rest ? ["remind", "dismiss", ...rest.split(/\s+/)] : ["remind", "dismiss", "--all"];
      break;
    case "list":
    case "ls":
      args = ["remind", "list"];
      break;
    case "add":
      args = rest ? ["remind", "add", "--", rest] : ["remind", "list"];
      break;
    default:
      // Text without a subcommand is a new reminder.
      args = subcmd ? ["remind", "add", "--", prompt.trim()] : ["remind", "list"];
      break;
  }
  await runAndRender(stream, cwd, token, args, "Managing reminders...", "No reminders.");
  return result("remind");
}

/**
 * All of `ctx pad edit`'s own flags (help included), so that none of them
 * becomes replacement text that overwrites the entry. A long form starts
 * the flags wherever it appears; a short form only as the first word after
 * the entry number, so text such as `ls -t` or `tail -f` stays text.
 */
const PAD_EDIT_FLAGS = ["--append", "--prepend", "--tag", "-t", "--file", "-f", "--label", "--help", "-h"];

async function handlePad(
  stream: vscode.ChatResponseStream,
  prompt: string,
  cwd: string,
  token: vscode.CancellationToken
): Promise<CtxResult> {
  const parts = prompt.trim().split(/\s+/);
  const subcmd = parts[0]?.toLowerCase();
  const rest = parts.slice(1).join(" ");
  const usage: Record<string, string> = {
    add: "`@ctx /pad add <text>`",
    rm: "`@ctx /pad rm <number> [number...]`",
    edit:
      '`@ctx /pad edit <number> [text] [--append "text"] [--prepend "text"] [--tag <tag>] ' +
      '[--file <path>] [--label "label"]`',
    mv: "`@ctx /pad mv <from> <to>`",
    import: "`@ctx /pad import <file>`",
    merge: "`@ctx /pad merge <file> [file...]`",
  };

  let args: string[];
  switch (subcmd) {
    case "add":
      args = ["pad", "add", "--", rest];
      break;
    case "show":
      args = rest ? ["pad", "show", rest] : ["pad"];
      break;
    case "rm":
    case "mv":
    case "merge":
      args = ["pad", subcmd, ...parts.slice(1)];
      break;
    case "edit": {
      // `ctx pad edit N [TEXT]`: the text is kept as typed, as for `pad add`,
      // up to the first flag PAD_EDIT_FLAGS admits; the flags from there
      // pass through.
      const tail = parts.slice(2).join(" ");
      const flag = [...tail.matchAll(WORD)].find((m) => {
        const name = m[0].split("=")[0];
        return PAD_EDIT_FLAGS.includes(name) && (name.startsWith("--") || m.index === 0);
      });
      const at = flag?.index ?? tail.length;
      args = ["pad", "edit", parts[1], ...flagsThenText(tokenize(tail.slice(at)), tail.slice(0, at).trim())];
      break;
    }
    case "import":
      args = ["pad", "import", rest];
      break;
    case "export":
      args = rest ? ["pad", "export", rest] : ["pad", "export"];
      break;
    case "resolve":
      args = ["pad", "resolve"];
      break;
    default:
      // No subcommand or unknown — list all entries
      args = ["pad"];
      break;
  }
  if (subcmd && Object.hasOwn(usage, subcmd) && !rest) {
    stream.markdown(`**Usage:** ${usage[subcmd]}`);
    return result("pad");
  }
  await runAndRender(stream, cwd, token, args, "Accessing scratchpad...", "Scratchpad is empty.");
  return result("pad");
}

async function handleNotify(
  stream: vscode.ChatResponseStream,
  prompt: string,
  cwd: string,
  token: vscode.CancellationToken
): Promise<CtxResult> {
  const words = tokenize(prompt);
  const subcmd = words[0]?.toLowerCase();

  if (subcmd === "setup") {
    // `ctx hook notify setup` prompts for the webhook URL. The URL is a
    // secret, so it is entered in a terminal, never in the chat history.
    stream.markdown(
      "Run `ctx hook notify setup` in a terminal. It prompts for the webhook " +
        "URL and stores it encrypted; then check it with `@ctx /notify test`."
    );
    return result("notify");
  }
  let args: string[];
  if (subcmd === "test") {
    args = ["hook", "notify", "test"];
  } else {
    const { text, flags } = splitFlags(words);
    if (!text) {
      stream.markdown(
        "**Usage:** `@ctx /notify <subcommand>`\n\n" +
          "| Subcommand | Description |\n" +
          "|------------|-------------|\n" +
          "| `setup` | How to configure the webhook URL |\n" +
          "| `test` | Send test notification |\n" +
          "| `<message> --event <name>` | Send notification |\n\n" +
          "Example: `@ctx /notify test` or `@ctx /notify build done --event build`"
      );
      return result("notify");
    }
    args = ["hook", "notify", ...flagsThenText(flags, text)];
  }
  await runAndRender(stream, cwd, token, args, "Sending notification...", "Notification sent.");
  return result("notify");
}

async function handleSystem(
  stream: vscode.ChatResponseStream,
  prompt: string,
  cwd: string,
  token: vscode.CancellationToken
): Promise<CtxResult> {
  const parts = prompt.trim().split(/\s+/);
  const subcmd = parts[0]?.toLowerCase();

  let args: string[];
  switch (subcmd) {
    case "resources":
      args = ["sysinfo"];
      break;
    case "bootstrap":
      args = ["system", "bootstrap"];
      break;
    case "stats":
      args = ["usage"];
      break;
    case "message": {
      const action = parts[1]?.toLowerCase();
      args = ["show", "edit", "reset"].includes(action ?? "")
        ? ["hook", "message", action as string, ...parts.slice(2)]
        : ["hook", "message", "list"];
      break;
    }
    default:
      stream.markdown(
        "**Usage:** `@ctx /system <subcommand>`\n\n" +
          "| Subcommand | Runs |\n" +
          "|------------|------|\n" +
          "| `resources` | `ctx sysinfo`: memory, swap, disk, load |\n" +
          "| `bootstrap` | `ctx system bootstrap`: context location for AI agents |\n" +
          "| `stats` | `ctx usage`: session token usage |\n" +
          "| `message [list]` | `ctx hook message list` |\n" +
          "| `message show\\|edit\\|reset <hook> <variant>` | `ctx hook message ...` |\n\n" +
          "Example: `@ctx /system resources`"
      );
      return result("system");
  }
  await runAndRender(stream, cwd, token, args, `Running ctx ${args.join(" ")}...`, "No output.");
  return result("system");
}

async function handleConfig(
  stream: vscode.ChatResponseStream,
  prompt: string,
  cwd: string,
  token: vscode.CancellationToken
): Promise<CtxResult> {
  const parts = prompt.trim().split(/\s+/);
  const subcmd = parts[0]?.toLowerCase();
  const profile = parts[1];

  let args: string[];
  if (subcmd === "switch" && profile) {
    args = ["config", "switch", profile];
  } else if (subcmd === "status" || subcmd === "schema") {
    args = ["config", subcmd];
  } else {
    stream.markdown(
      "**Usage:** `@ctx /config <subcommand>`\n\n" +
        "| Subcommand | Description |\n" +
        "|------------|-------------|\n" +
        "| `switch <dev\\|base>` | Switch the runtime config profile |\n" +
        "| `status` | Show the active profile |\n" +
        "| `schema` | Show the .ctxrc schema |\n\n" +
        "Example: `@ctx /config switch dev`"
    );
    return result("config");
  }
  await runAndRender(stream, cwd, token, args, `Running ctx ${args.join(" ")}...`, "No output.");
  return result("config");
}

async function handleWhy(
  stream: vscode.ChatResponseStream,
  prompt: string,
  cwd: string,
  token: vscode.CancellationToken
): Promise<CtxResult> {
  // Bare `ctx why` opens an interactive menu, so default to a document.
  const args = ["why", prompt.trim() || "manifesto"];
  await runAndRender(stream, cwd, token, args, "Loading philosophy...", "No philosophy content available.", false);
  return result("why");
}

async function handleChange(
  stream: vscode.ChatResponseStream,
  prompt: string,
  cwd: string,
  token: vscode.CancellationToken
): Promise<CtxResult> {
  const args = ["change"];
  const since = prompt.match(/--since\s+(\S+)/);
  if (since) {
    args.push("--since", since[1]);
  }
  await runAndRender(stream, cwd, token, args, "Checking what changed...", "No changes detected since last session.", false);
  return result("change");
}

async function handleGuide(
  stream: vscode.ChatResponseStream,
  prompt: string,
  cwd: string,
  token: vscode.CancellationToken
): Promise<CtxResult> {
  const args = ["guide"];
  if (prompt.includes("--skills")) {
    args.push("--skills");
  } else if (prompt.includes("--commands")) {
    args.push("--commands");
  }
  await runAndRender(stream, cwd, token, args, "Loading guide...", "No guide output.");
  return result("guide");
}

/** CLI-backed slash commands: each dispatches to real `ctx` subcommands. */
const CLI_COMMANDS: Record<string, Handler> = {
  init: handleInit,
  status: simple("status", ["status"], "Checking context status...", "No status output."),
  agent: handleAgent,
  drift: simple("drift", ["drift"], "Detecting context drift...", "No drift output."),
  recall: handleRecall,
  setup: handleSetup,
  add: handleAdd,
  // posix join: ctx accepts forward slashes on every OS, and the argv
  // stays identical across platforms (see ctx-cli-surface.json).
  decision: simple(
    "decision",
    ["index", path.posix.join(".context", "DECISIONS.md")],
    "Loading decisions...",
    "No decisions recorded yet. Add one with `@ctx /add decision ...`."
  ),
  learning: simple(
    "learning",
    ["index", path.posix.join(".context", "LEARNINGS.md")],
    "Loading learnings...",
    "No learnings recorded yet. Add one with `@ctx /add learning ...`."
  ),
  load: simple("load", ["load"], "Loading assembled context...", "No context loaded.", false),
  compact: simple("compact", ["compact"], "Compacting context...", "Context compacted."),
  sync: simple("sync", ["sync"], "Syncing context with codebase...", "Context synced with codebase."),
  task: handleTask,
  remind: handleRemind,
  pad: handlePad,
  notify: handleNotify,
  system: handleSystem,
  memory: subcommands(
    "memory",
    ["sync", "status", "diff", "import", "publish", "unpublish"],
    "**Usage:** `@ctx /memory <sync|status|diff|import|publish|unpublish>`\n\n" +
      "Bridges Claude Code auto memory into `.context/`. Example: `@ctx /memory status`"
  ),
  journal: subcommands(
    "journal",
    ["site", "obsidian"],
    "**Usage:** `@ctx /journal <site|obsidian>`\n\n" +
      "Exports the session journal. Browse sessions with `@ctx /recall`."
  ),
  doctor: simple("doctor", ["doctor"], "Running context health diagnostics...", "Context health check passed."),
  config: handleConfig,
  why: handleWhy,
  change: handleChange,
  guide: handleGuide,
  permission: subcommands(
    "permission",
    ["snapshot", "restore"],
    "**Usage:** `@ctx /permission <snapshot|restore>`\n\n" +
      "Saves or restores the Claude Code permission golden image."
  ),
};

interface SkillCommand {
  /** Skill directory under internal/assets/claude/skills. */
  skill: string;
  /** The skill's SKILL.md, bundled at build time. */
  text: string;
  /** Read-only ctx invocations the skill's process relies on; `ctx agent` always runs. */
  reads: string[][];
}

/**
 * Skill-backed slash commands: `/<name>` runs the canonical `ctx-<name>`
 * skill through the chat model, grounded in live ctx output. Only skills
 * that can work from that output, the @ctx conversation, and #file
 * attachments are exposed: the model here cannot run commands or read the
 * workspace on its own.
 */
const SKILLS: Record<string, SkillCommand> = {
  blog: { skill: "ctx-blog", text: blogSkill, reads: [["journal", "source", "--limit", "10"]] },
  brainstorm: { skill: "ctx-brainstorm", text: brainstormSkill, reads: [] },
  consolidate: { skill: "ctx-consolidate", text: consolidateSkill, reads: [["drift", "--json"]] },
  implement: { skill: "ctx-implement", text: implementSkill, reads: [] },
  next: { skill: "ctx-next", text: nextSkill, reads: [["journal", "source", "--limit", "3"]] },
  reflect: { skill: "ctx-reflect", text: reflectSkill, reads: [] },
  remember: { skill: "ctx-remember", text: rememberSkill, reads: [["journal", "source", "--limit", "3"]] },
  spec: { skill: "ctx-spec", text: specSkill, reads: [] },
  "wrap-up": { skill: "ctx-wrap-up", text: wrapUpSkill, reads: [] },
};

/**
 * Adapts a skill written for agents that run commands and invoke other
 * skills as `/ctx-<name>`: the model may only point at commands this
 * participant has, and gives anything else to the user to run.
 */
function skillPreamble(skill: string): string {
  // A command table's names as inline code, e.g. "`/init`, `/status`".
  const slashList = (table: object) =>
    Object.keys(table).map((name) => `\`/${name}\``).join(", ");
  return (
    `You are running the ctx skill \`${skill}\` for the user inside the VS Code \`@ctx\` chat participant. ` +
    "Follow the skill below within the limits of this environment:\n" +
    "- You cannot run commands or read or edit files. The ctx CLI output and any files the user attached " +
    "are included in the next message. If the skill needs something that is missing, ask the user to " +
    "attach the file with #file or to paste the command output.\n" +
    "- Where the skill says to run a command or change a file, give the exact command or change for the " +
    "user to apply. Never claim you ran or changed anything.\n" +
    `- \`@ctx\` has only these slash commands: ${slashList(CLI_COMMANDS)}, which run ctx ` +
    `(e.g. \`@ctx /add\`), and ${slashList(SKILLS)}, which run the ctx skill of that name. ` +
    "Give any other `ctx` command for the user to run in a terminal.\n" +
    "- The skill names ctx skills as `/ctx-<name>`. Write that as `@ctx /<name>` when `/<name>` is listed " +
    "above. For any other skill, give the command that does its step (`ctx handover write` with the same " +
    "arguments for `/ctx-handover`; for `/ctx-commit`, a `git commit` that follows the constitution's commit " +
    "rules); if no single command does, say the skill runs in an agent where ctx installs its skills, such " +
    "as Claude Code.\n\n"
  );
}

/**
 * Earlier skill exchanges in this @ctx conversation, so multi-turn skills
 * keep their thread. CLI command turns are left out: /pad, /notify, and
 * /add can carry secrets, and their output must not reach the model.
 */
function historyMessages(context: vscode.ChatContext): vscode.LanguageModelChatMessage[] {
  const messages: vscode.LanguageModelChatMessage[] = [];
  context.history.forEach((turn, i) => {
    if (!(turn instanceof vscode.ChatResponseTurn)) {
      return;
    }
    const command = (turn.result as CtxResult).metadata?.command;
    if (!command || !Object.hasOwn(SKILLS, command)) {
      return;
    }
    const asked = context.history[i - 1];
    if (asked instanceof vscode.ChatRequestTurn) {
      messages.push(
        vscode.LanguageModelChatMessage.User((asked.command ? `/${asked.command} ` : "") + asked.prompt)
      );
    }
    const answer = turn.response
      .map((part) => (part instanceof vscode.ChatResponseMarkdownPart ? part.value.value : ""))
      .join("");
    if (answer) {
      messages.push(vscode.LanguageModelChatMessage.Assistant(answer));
    }
  });
  return messages;
}

/**
 * Bytes of #file attachments one skill request inlines, shared by all of
 * them in the order VS Code lists them. 128 KiB is about 32k tokens at
 * ctx's 4 bytes per token, so with the skill and the 8k-token `ctx agent`
 * packet the request still fits a 64k-token model. Past the budget a file
 * is cut, and both the model and the user are told.
 */
const ATTACHMENT_BUDGET_BYTES = 128 * 1024;

/**
 * At most the first `limit` bytes of an attachment of `size` bytes, never
 * more than that in memory. A file: URI is read no further; another scheme
 * can only be read whole, so one larger than `limit` is left out.
 */
async function readAttachment(
  uri: vscode.Uri,
  size: number,
  limit: number
): Promise<Uint8Array> {
  if (uri.scheme !== "file") {
    return size > limit
      ? new Uint8Array()
      : (await vscode.workspace.fs.readFile(uri)).subarray(0, limit);
  }
  const file = await fs.promises.open(uri.fsPath, "r");
  try {
    const { buffer, bytesRead } = await file.read(Buffer.alloc(limit), 0, limit, 0);
    return buffer.subarray(0, bytesRead);
  } finally {
    await file.close();
  }
}

async function handleSkill(
  command: string,
  request: vscode.ChatRequest,
  context: vscode.ChatContext,
  stream: vscode.ChatResponseStream,
  cwd: string,
  token: vscode.CancellationToken
): Promise<CtxResult> {
  const { skill, text, reads } = SKILLS[command];
  stream.progress(`Loading project context for ${skill}...`);
  try {
    const sections: string[] = [];
    for (const args of [["agent"], ...reads]) {
      const run = await runCtx(args, cwd, token);
      sections.push(
        run.code === 0
          ? `### \`ctx ${args.join(" ")}\`\n\n${run.stdout.trim()}`
          : `### \`ctx ${args.join(" ")}\` (exited with code ${run.code})\n\n${mergeOutput(run.stdout, run.stderr)}`
      );
    }
    let budget = ATTACHMENT_BUDGET_BYTES;
    for (const ref of request.references) {
      if (ref.value instanceof vscode.Uri) {
        const name = vscode.workspace.asRelativePath(ref.value);
        // Sized first, so no attachment is read past the budget.
        const { size } = await vscode.workspace.fs.stat(ref.value);
        const shown = await readAttachment(ref.value, size, budget);
        budget -= shown.length;
        let section = `### Attached: ${name}\n\n`;
        if (shown.length < size) {
          const note =
            shown.length === 0
              ? `Omitted: \`${name}\` is ${size} bytes and was not included ` +
                `(#file attachments are limited to ${ATTACHMENT_BUDGET_BYTES} bytes per request).`
              : `Truncated: \`${name}\` is ${size} bytes; only the first ${shown.length} are included ` +
                `(#file attachments are limited to ${ATTACHMENT_BUDGET_BYTES} bytes per request).`;
          stream.markdown(`*${note}*\n\n`);
          section += `(${note})\n\n`;
        }
        sections.push(section + new TextDecoder().decode(shown));
      }
    }

    const model =
      request.model ?? (await vscode.lm.selectChatModels({ vendor: "copilot" }))[0];
    if (!model) {
      stream.markdown("**Error:** No chat model is available. Sign in to GitHub Copilot Chat and retry.");
      return result(command);
    }
    const messages = [
      vscode.LanguageModelChatMessage.User(skillPreamble(skill) + text),
      vscode.LanguageModelChatMessage.User("## Project context\n\n" + sections.join("\n\n")),
      ...historyMessages(context),
      vscode.LanguageModelChatMessage.User(request.prompt.trim() || `Run the ${skill} skill.`),
    ];
    stream.progress(`Running ${skill}...`);
    const response = await model.sendRequest(messages, {}, token);
    for await (const fragment of response.text) {
      stream.markdown(fragment);
    }
  } catch (err: unknown) {
    stream.markdown(errorMarkdown(`Failed to run ${skill}`, err));
  }
  return result(command);
}

/**
 * Natural-language routing for prompts without a slash command. Only
 * read-only targets: a keyword match must never mutate context. CLI
 * targets run with no arguments; skill targets get the prompt.
 */
const FREEFORM: Array<[string[], string]> = [
  [["remember", "last session", "what were we"], "remember"],
  [["what should i", "work on next", "next task"], "next"],
  [["wrap up", "wrap-up", "end of session"], "wrap-up"],
  [["reflect", "worth saving", "worth persisting"], "reflect"],
  [["brainstorm", "idea"], "brainstorm"],
  [["status"], "status"],
  [["drift"], "drift"],
  [["doctor", "health"], "doctor"],
  [["what changed", "since last session"], "change"],
  [["recall", "session history"], "recall"],
  [["guide", "cheat sheet", "getting started"], "guide"],
  [["philosophy", "manifesto"], "why"],
];

function helpMarkdown(): string {
  const commands: Array<{ name: string; description: string }> =
    extensionCtx?.extension.packageJSON?.contributes?.chatParticipants?.[0]?.commands ?? [];
  return (
    "## ctx: Persistent Context for AI\n\n" +
    "| Command | Description |\n" +
    "|---------|-------------|\n" +
    commands.map((c) => `| \`/${c.name}\` | ${c.description} |`).join("\n") +
    "\n\nExample: `@ctx /status` or `@ctx /add task Fix login bug`"
  );
}

async function dispatch(
  command: string,
  prompt: string,
  request: vscode.ChatRequest,
  context: vscode.ChatContext,
  stream: vscode.ChatResponseStream,
  cwd: string,
  token: vscode.CancellationToken
): Promise<CtxResult> {
  if (Object.hasOwn(SKILLS, command)) {
    return handleSkill(command, request, context, stream, cwd, token);
  }
  return CLI_COMMANDS[command](stream, prompt, cwd, token);
}

const handler: vscode.ChatRequestHandler = async (
  request: vscode.ChatRequest,
  context: vscode.ChatContext,
  stream: vscode.ChatResponseStream,
  token: vscode.CancellationToken
): Promise<CtxResult> => {
  const cwd = getWorkspaceRoot();
  if (!cwd) {
    stream.markdown(
      "**Error:** No workspace folder is open. Open a project folder first."
    );
    return result(request.command || "none");
  }

  // Auto-bootstrap: ensure ctx binary is available before any command
  try {
    stream.progress("Checking ctx installation...");
    await bootstrap();
  } catch (err: unknown) {
    stream.markdown(
      `**Error:** No usable ctx CLI, and auto-install failed.\n\n` +
        fence(err instanceof Error ? err.message : String(err)) +
        `\n\n${INSTALL_HINT}`
    );
    return result(request.command || "none");
  }

  // No init gate here: the CLI decides which commands need .context/
  // (AnnotationSkipInit), and runAndRender points at /init when one fails.
  const command = request.command;
  if (command && (Object.hasOwn(SKILLS, command) || Object.hasOwn(CLI_COMMANDS, command))) {
    return dispatch(command, request.prompt, request, context, stream, cwd, token);
  }

  // A plain reply right after a skill turn continues that skill, so
  // multi-turn workflows (e.g. /brainstorm) keep their thread.
  const last = context.history[context.history.length - 1];
  const previous =
    last instanceof vscode.ChatResponseTurn ? (last.result as CtxResult).metadata?.command : undefined;
  if (previous && Object.hasOwn(SKILLS, previous)) {
    return handleSkill(previous, request, context, stream, cwd, token);
  }

  const text = request.prompt.trim().toLowerCase();
  const hit = FREEFORM.find(([keywords]) => keywords.some((k) => text.includes(k)));
  if (hit) {
    return dispatch(hit[1], "", request, context, stream, cwd, token);
  }
  stream.markdown(helpMarkdown());
  return result("help");
};

/**
 * Follow-up suggestions per command. `prompt` is what the follow-up sends
 * as the command's arguments; `label` is what the user sees.
 */
const FOLLOWUPS: Record<string, vscode.ChatFollowup[]> = {
  init: [
    { label: "Show context status", prompt: "", command: "status" },
    { label: "What should I work on next?", prompt: "", command: "next" },
  ],
  status: [
    { label: "Detect context drift", prompt: "", command: "drift" },
    { label: "What should I work on next?", prompt: "", command: "next" },
  ],
  drift: [
    { label: "Sync context with codebase", prompt: "", command: "sync" },
    { label: "Run health check", prompt: "", command: "doctor" },
  ],
  doctor: [
    { label: "Show context status", prompt: "", command: "status" },
    { label: "Detect context drift", prompt: "", command: "drift" },
  ],
  task: [
    { label: "Show context status", prompt: "", command: "status" },
    { label: "Compact context", prompt: "", command: "compact" },
  ],
  remind: [{ label: "List reminders", prompt: "list", command: "remind" }],
  pad: [{ label: "List scratchpad", prompt: "", command: "pad" }],
  remember: [{ label: "What should I work on next?", prompt: "", command: "next" }],
  next: [{ label: "Show context status", prompt: "", command: "status" }],
  reflect: [{ label: "Wrap up the session", prompt: "", command: "wrap-up" }],
  "wrap-up": [{ label: "Record an entry", prompt: "", command: "add" }],
  brainstorm: [{ label: "Turn this into a spec", prompt: "Turn the design above into a spec.", command: "spec" }],
  spec: [{ label: "Plan the implementation", prompt: "Plan the implementation of the spec above.", command: "implement" }],
  help: [
    { label: "Initialize project context", prompt: "", command: "init" },
    { label: "Show context status", prompt: "", command: "status" },
    { label: "Quick-reference guide", prompt: "", command: "guide" },
  ],
};

/**
 * Show `$(bell) ctx` while `ctx remind list` has entries. `remind list`
 * is read-only, so the .context/** watcher that calls this cannot loop.
 */
function updateReminderStatus(cwd: string): void {
  if (!bootstrapDone || !reminderStatusBar) {
    return;
  }
  const bar = reminderStatusBar;
  runCtx(REMINDER_CHECK, cwd)
    .then(({ stdout, code }) => {
      const trimmed = stdout.trim();
      if (code === 0 && trimmed && !/no reminders/i.test(trimmed)) {
        bar.text = "$(bell) ctx";
        bar.tooltip = trimmed;
        bar.show();
      } else {
        bar.hide();
      }
    })
    .catch(() => bar.hide());
}

export function activate(extensionContext: vscode.ExtensionContext) {
  // Store extension context for auto-bootstrap binary downloads
  extensionCtx = extensionContext;

  outputChannel = vscode.window.createOutputChannel("ctx");
  extensionContext.subscriptions.push(outputChannel);

  const participant = vscode.chat.createChatParticipant(PARTICIPANT_ID, handler);
  participant.iconPath = vscode.Uri.joinPath(extensionContext.extensionUri, "icon.png");
  participant.followupProvider = {
    provideFollowups(result: CtxResult) {
      return FOLLOWUPS[result.metadata.command] ?? [];
    },
  };
  extensionContext.subscriptions.push(participant);

  reminderStatusBar = vscode.window.createStatusBarItem(vscode.StatusBarAlignment.Right, 50);
  reminderStatusBar.name = "ctx Reminders";
  extensionContext.subscriptions.push(reminderStatusBar);

  const cwd = getWorkspaceRoot();
  if (!cwd) {
    bootstrap().catch(() => {});
    return;
  }
  const refresh = () => updateReminderStatus(cwd);
  const watcher = vscode.workspace.createFileSystemWatcher(
    new vscode.RelativePattern(cwd, ".context/**")
  );
  watcher.onDidChange(refresh);
  watcher.onDidCreate(refresh);
  watcher.onDidDelete(refresh);
  const interval = setInterval(refresh, 5 * 60 * 1000);
  extensionContext.subscriptions.push(watcher, { dispose: () => clearInterval(interval) });

  // Background bootstrap; errors surface when the user invokes a command.
  // Reminder and session-start calls wait for it, so they use the resolved
  // (possibly auto-downloaded) binary.
  bootstrap().then(
    () => {
      if (hasContextDir(cwd)) {
        refresh();
        startSession(cwd);
      }
    },
    () => {}
  );
}

/**
 * End the session in every folder that got a session start. The folder is
 * not chosen again: in a multi-root window the active editor may be in
 * another folder by now.
 */
export function deactivate(): Thenable<void> | undefined {
  if (sessionFolders.size === 0) {
    return undefined;
  }
  return Promise.all(
    [...sessionFolders].map((cwd) => runCtx(SESSION_END, cwd).catch(() => undefined))
  ).then(() => undefined);
}

export {
  runCtx,
  getCtxPath,
  findOnPath,
  CTX_BINARY,
  GIT_BINARY,
  getWorkspaceRoot,
  downloadFile,
  NETWORK_IDLE_TIMEOUT_MS,
  ensureCtxAvailable,
  bootstrap,
  getPlatformInfo,
  handler,
  tokenize,
  CLI_COMMANDS,
  SKILLS,
  FREEFORM,
  FOLLOWUPS,
  BACKGROUND_INVOCATIONS,
  ATTACHMENT_BUDGET_BYTES,
};
