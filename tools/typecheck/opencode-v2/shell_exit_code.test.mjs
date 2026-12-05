// Behavioral tests for shellExitCode in the embedded OpenCode 2 plugin.
// Transpiles the plugin source in memory using the already-installed
// TypeScript package so it runs on Node 20+ without modifying the
// deployed plugin's exports or adding dependencies.

import assert from "node:assert/strict"
import { readFileSync } from "node:fs"
import { dirname, resolve } from "node:path"
import test from "node:test"
import { fileURLToPath } from "node:url"
import ts from "typescript"

const here = dirname(fileURLToPath(import.meta.url))
const pluginPath = resolve(
  here,
  "../../../internal/assets/integrations/opencode/plugin-v2/index.ts",
)

async function loadShellExitCode() {
  const source = readFileSync(pluginPath, "utf8")
  const { outputText } = ts.transpileModule(source, {
    fileName: pluginPath,
    compilerOptions: {
      module: ts.ModuleKind.ESNext,
      target: ts.ScriptTarget.ESNext,
    },
  })
  const moduleSource = `${outputText}\nexport { shellExitCode }\n`
  const encoded = Buffer.from(moduleSource, "utf8").toString("base64")
  const mod = await import(`data:text/javascript;base64,${encoded}`)
  return mod.shellExitCode
}

const shellExitCode = await loadShellExitCode()

test("OpenCode 2.3.0+ shapes (result.output.exitCode)", () => {
  assert.equal(
    shellExitCode({ output: { exitCode: 0 }, metadata: { exit: 0 } }),
    0,
  )
  assert.equal(
    shellExitCode({ output: { exitCode: 1 }, metadata: { exit: 1 } }),
    1,
  )
  assert.equal(
    shellExitCode({
      output: { exitCode: null },
      metadata: { status: "running", truncated: false },
    }),
    undefined,
  )
})

test("OpenCode 2.2.x shapes (result.output.exit)", () => {
  assert.equal(
    shellExitCode({ output: { exit: 0 }, metadata: { exit: 0 } }),
    0,
  )
  assert.equal(
    shellExitCode({ output: { exit: 1 }, metadata: { exit: 1 } }),
    1,
  )
  assert.equal(
    shellExitCode({
      output: { status: "running", truncated: false },
      metadata: { status: "running", truncated: false },
    }),
    undefined,
  )
})

test("metadata.exit fallback when output lacks a numeric code", () => {
  assert.equal(shellExitCode({ metadata: { exit: 0 } }), 0)
  assert.equal(shellExitCode({ metadata: { exit: 2 } }), 2)
  assert.equal(shellExitCode({ output: "raw text", metadata: { exit: 0 } }), 0)
  assert.equal(shellExitCode({ output: null, metadata: { exit: 0 } }), 0)
})

test("precedence and falsy-zero handling", () => {
  assert.equal(
    shellExitCode({ output: { exitCode: 1, exit: 0 }, metadata: { exit: 0 } }),
    1,
  )
  assert.equal(
    shellExitCode({ output: { exitCode: 0, exit: 1 }, metadata: { exit: 1 } }),
    0,
  )
  assert.equal(
    shellExitCode({ output: { exit: 1 }, metadata: { exit: 0 } }),
    1,
  )
  assert.equal(
    shellExitCode({ output: { exit: 0 }, metadata: { exit: 1 } }),
    0,
  )
  assert.equal(
    shellExitCode({ output: { exitCode: "0", exit: false } }),
    undefined,
  )
  assert.equal(
    shellExitCode({ output: { exitCode: "0" }, metadata: { exit: 0 } }),
    0,
  )
})

test("malformed and non-object results fail closed to undefined", () => {
  for (const input of [
    undefined,
    null,
    "ok",
    0,
    true,
    {},
    { output: null },
    { output: "string" },
    { output: null, metadata: null },
    { metadata: { exit: "0" } },
  ]) {
    assert.equal(shellExitCode(input), undefined)
  }
})
