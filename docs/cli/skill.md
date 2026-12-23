---
#   /    ctx:                         https://ctx.ist
# ,'`./    do you remember?
# `.,'\
#   \    Copyright 2026-present Context contributors.
#                 SPDX-License-Identifier: Apache-2.0

title: Skill
icon: lucide/sparkles
---

![ctx](../images/ctx-banner.png)

## `ctx skill`

Manage reusable instruction bundles that can be installed into
`.context/skills/`.

A skill is a directory containing a `SKILL.md` file with YAML
frontmatter (`name`, `description`) and a Markdown instruction
body. Skills are loaded by the agent context packet when
`--skill <name>` is passed to `ctx agent`.

```bash
ctx skill <subcommand>
```

### `ctx skill install`

Install a skill from a source directory.

```bash
ctx skill install <source>
```

**Arguments**:

- `source`: Path to a directory containing `SKILL.md`

**Examples**:

```bash
ctx skill install ./my-skills/code-review
# Installed code-review → .context/skills/code-review
```

The copy is made beside the skill and moved into place when it is
complete. Installing a name that is already installed replaces that
skill, files the new source no longer has included; an install that
fails leaves the installed skill as it was.

The copy in progress is a folder named `.install-<random>` under
`.context/skills/`, and a skill being replaced is briefly
`.install-<random>.old`. An install that is killed can leave one
behind; `ctx skill list` ignores them and they are safe to delete.

### `ctx skill list`

List all installed skills.

**Examples**:

```bash
ctx skill list
```

### `ctx skill remove`

Remove an installed skill.

**Arguments**:

- `name`: Skill name to remove

**Examples**:

```bash
ctx skill remove code-review
```

**See also**: [Building Project Skills recipe](../recipes/building-skills.md).

## Skill Names

A skill name is a single folder name under `.context/skills/`. `ctx
skill remove`, `ctx agent --skill`, and the name in an installed
`SKILL.md` are rejected when they contain a path separator (`/` on its
own included), are `.` or `..`, or end in a dot or a space (Windows
drops those, so the name would open another folder). A skill directory
that is a symbolic link is refused.

`ctx skill install` does not copy symbolic links found in the source.
It refuses a source that contains the skills directory, such as the
project root, and a source that is the installed skill itself. The
source is compared as a real path, so `.`, an absolute path, a
symbolic link to the same directory, and its name in another case on a
filesystem that ignores case are treated alike. A source whose
`SKILL.md` is itself a symbolic link is refused, since the link would
not be copied.

## Over MCP

An MCP client reaches these commands through the [MCP server](mcp.md):
[`ctx_skill_list`](mcp.md#ctx_skill_list),
[`ctx_skill_get`](mcp.md#ctx_skill_get),
[`ctx_skill_install`](mcp.md#ctx_skill_install),
[`ctx_skill_remove`](mcp.md#ctx_skill_remove).

Over MCP the install source must be a directory inside the project.
