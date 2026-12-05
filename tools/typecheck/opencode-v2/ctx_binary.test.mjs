// Behavioral tests for ctx binary lookup (entryBinary and findOnPath)
// across the OpenCode 2 plugin, OpenCode 1 plugin, and Pi extension.
// Transpiles each plugin in memory with the installed TypeScript
// package so the deployed plugin files keep their exact export surface.

import assert from "node:assert/strict"
import {
  chmodSync,
  mkdirSync,
  mkdtempSync,
  readFileSync,
  rmSync,
  writeFileSync,
} from "node:fs"
import { tmpdir } from "node:os"
import { delimiter, dirname, join, resolve } from "node:path"
import test from "node:test"
import { fileURLToPath } from "node:url"
import ts from "typescript"

const here = dirname(fileURLToPath(import.meta.url))
const repoRoot = resolve(here, "../../..")
const ctxBinaryName = process.platform === "win32" ? "ctx.exe" : "ctx"

async function loadPluginHelpers(relPath, names) {
  const fullPath = resolve(repoRoot, relPath)
  const source = readFileSync(fullPath, "utf8")
  const { outputText } = ts.transpileModule(source, {
    fileName: fullPath,
    compilerOptions: {
      module: ts.ModuleKind.ESNext,
      target: ts.ScriptTarget.ESNext,
    },
  })
  const moduleSource = `${outputText}\nexport { ${names.join(", ")} }\n`
  const encoded = Buffer.from(moduleSource, "utf8").toString("base64")
  return import(`data:text/javascript;base64,${encoded}`)
}

const v2 = await loadPluginHelpers(
  "internal/assets/integrations/opencode/plugin-v2/index.ts",
  ["entryBinary", "findOnPath"],
)
const v1 = await loadPluginHelpers(
  "internal/assets/integrations/opencode/plugin/index.ts",
  ["findOnPath"],
)
const pi = await loadPluginHelpers(
  "internal/assets/integrations/pi/extension/ctx.ts",
  ["findOnPath"],
)

function writeExecutable(dir, mode = 0o755) {
  const file = join(dir, ctxBinaryName)
  writeFileSync(file, "stub")
  if (process.platform !== "win32") {
    chmodSync(file, mode)
  }
  return file
}

async function withEnvPath(pathValue, fn) {
  const hadPath = Object.prototype.hasOwnProperty.call(process.env, "PATH")
  const prevPath = process.env.PATH
  if (pathValue === undefined) {
    delete process.env.PATH
  } else {
    process.env.PATH = pathValue
  }
  try {
    return await fn()
  } finally {
    if (hadPath) {
      process.env.PATH = prevPath
    } else {
      delete process.env.PATH
    }
  }
}

test("entryBinary accepts only exact <absolute> mcp serve commands", () => {
  const absCtx = resolve(repoRoot, ctxBinaryName)
  const absCustom = resolve(repoRoot, "ctx-0.8.1-custom")

  assert.equal(v2.entryBinary([absCtx, "mcp", "serve"]), absCtx)
  assert.equal(v2.entryBinary([absCustom, "mcp", "serve"]), absCustom)

  for (const rejected of [
    [],
    [absCtx],
    [absCtx, "mcp"],
    [absCtx, "mcp", "serve", "--extra"],
    [absCtx, "status"],
    ["ctx", "mcp", "serve"],
    ["./ctx", "mcp", "serve"],
    [resolve(repoRoot, "env"), "ctx", "mcp", "serve"],
  ]) {
    assert.equal(v2.entryBinary(rejected), undefined)
  }
})

for (const [label, findOnPath] of [
  ["OpenCode 2 plugin", v2.findOnPath],
  ["OpenCode 1 plugin", v1.findOnPath],
  ["Pi extension", pi.findOnPath],
]) {
  test(`${label}: findOnPath skips relative entries, dirs, and non-executables`, async () => {
    const root = mkdtempSync(join(tmpdir(), "ctx-path-test-"))
    const origCwd = process.cwd()
    try {
      const cwdDir = join(root, "project")
      const dirCollision = join(root, "dir-collision")
      const nonExecDir = join(root, "non-exec")
      const realDir = join(root, "real-bin")
      const quotedDir = join(root, "spaced dir")

      for (const d of [cwdDir, dirCollision, nonExecDir, realDir, quotedDir]) {
        mkdirSync(d, { recursive: true })
      }
      // Decoy executable in the working directory.
      writeExecutable(cwdDir, 0o755)
      // A directory named ctx / ctx.exe must not match as a file.
      mkdirSync(join(dirCollision, ctxBinaryName))
      // Non-executable file (checked on POSIX).
      const nonExecFile = writeExecutable(nonExecDir, 0o644)
      const realBin = writeExecutable(realDir, 0o755)
      const quotedBin = writeExecutable(quotedDir, 0o755)

      process.chdir(cwdDir)

      // Relative PATH entry "." must not pick up the cwd decoy.
      assert.equal(
        await withEnvPath(".", () => findOnPath()),
        undefined,
      )

      // Directory collision and relative entries are skipped in favor
      // of the first real executable in an absolute directory.
      const entries =
        process.platform === "win32"
          ? [".", dirCollision, realDir]
          : [".", dirCollision, nonExecDir, realDir]
      assert.equal(
        await withEnvPath(entries.join(delimiter), () => findOnPath()),
        realBin,
      )

      if (process.platform !== "win32") {
        // Confirm the non-executable file alone is rejected on POSIX.
        assert.equal(
          await withEnvPath(nonExecDir, () => findOnPath()),
          undefined,
        )
        assert.ok(nonExecFile)
      } else {
        // On Windows, surrounding double quotes on a PATH entry are
        // stripped, while quoted relative entries remain skipped.
        assert.equal(
          await withEnvPath(`"."${delimiter}"${quotedDir}"`, () =>
            findOnPath(),
          ),
          quotedBin,
        )
      }

      // Empty or unset PATH returns undefined.
      assert.equal(
        await withEnvPath("", () => findOnPath()),
        undefined,
      )
      assert.equal(
        await withEnvPath(undefined, () => findOnPath()),
        undefined,
      )
    } finally {
      process.chdir(origCwd)
      rmSync(root, { recursive: true, force: true })
    }
  })
}
