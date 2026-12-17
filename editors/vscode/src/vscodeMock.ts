// Test double for the `vscode` module (provided by the extension host at
// runtime, so it is not installed). Test files use it via:
//   vi.mock("vscode", async () => (await import("./vscodeMock")).createVscodeMock());
import { vi } from "vitest";
import * as fs from "fs";
import * as path from "path";

/**
 * `ctx.executablePath` in tests: absolute, so bootstrap resolves it without
 * searching the host PATH (execFile is mocked; the file need not exist).
 */
export const FAKE_CTX = path.resolve("fake-bin", process.platform === "win32" ? "ctx.exe" : "ctx");

export function createVscodeMock() {
  class Uri {
    constructor(
      public fsPath: string,
      public scheme = "file"
    ) {}
    static joinPath = vi.fn();
  }
  class RelativePattern {
    constructor(
      public base: string,
      public pattern: string
    ) {}
  }
  class ChatRequestTurn {
    constructor(
      public prompt: string,
      public command?: string
    ) {}
  }
  class ChatResponseMarkdownPart {
    value: { value: string };
    constructor(value: string) {
      this.value = { value };
    }
  }
  class ChatResponseTurn {
    constructor(
      public response: ChatResponseMarkdownPart[],
      public result: { metadata?: { command: string } },
      public command?: string
    ) {}
  }
  const outputChannel = { appendLine: vi.fn(), dispose: vi.fn() };
  return {
    workspace: {
      getConfiguration: vi.fn(() => ({
        get: vi.fn((key: string) => (key === "executablePath" ? FAKE_CTX : undefined)),
      })),
      workspaceFolders: [{ uri: { fsPath: "/test/workspace" } }] as
        | Array<{ uri: { fsPath: string } }>
        | undefined,
      getWorkspaceFolder: vi.fn(() => undefined),
      asRelativePath: vi.fn((uri: Uri) => uri.fsPath),
      fs: {
        readFile: vi.fn(async () => new TextEncoder().encode("attached text")),
        // A file: URI's real size, as VS Code reports it.
        stat: vi.fn(async (uri: Uri) => ({ size: (await fs.promises.stat(uri.fsPath)).size })),
      },
      createFileSystemWatcher: vi.fn(() => ({
        onDidChange: vi.fn(),
        onDidCreate: vi.fn(),
        onDidDelete: vi.fn(),
        dispose: vi.fn(),
      })),
    },
    window: {
      activeTextEditor: undefined as unknown,
      createOutputChannel: vi.fn(() => outputChannel),
      createStatusBarItem: vi.fn(() => ({ show: vi.fn(), hide: vi.fn(), dispose: vi.fn() })),
      showWarningMessage: vi.fn(),
    },
    StatusBarAlignment: { Left: 1, Right: 2 },
    env: { sessionId: "0123456789abcdef" },
    lm: { selectChatModels: vi.fn(async () => []) },
    chat: { createChatParticipant: vi.fn(() => ({})) },
    LanguageModelChatMessage: {
      User: (content: string) => ({ role: "user", content }),
      Assistant: (content: string) => ({ role: "assistant", content }),
    },
    Uri,
    RelativePattern,
    ChatRequestTurn,
    ChatResponseTurn,
    ChatResponseMarkdownPart,
  };
}
