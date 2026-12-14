#!/usr/bin/env bash

#   /    ctx:                         https://ctx.ist
# ,'`./    do you remember?
# `.,'\
#   \    Copyright 2026-present Context contributors.
#                 SPDX-License-Identifier: Apache-2.0

# sync-codex-skills.sh — sync Codex plugin skills from canonical ctx skills.
#
# ctx skills (internal/assets/claude/skills/) are the source of truth.
# Codex skills (internal/assets/codex/skills/) are generated from them
# with the `allowed-tools` frontmatter key stripped (Claude Code-specific;
# Codex skills have no tool-permission frontmatter).
#
# Unlike the Copilot sync, this is a full mirror: every ctx skill that
# is not on the exclusion list below is (re)generated, and Codex skill
# directories whose ctx counterpart disappeared are removed. The
# exclusion list names skills whose body only makes sense inside
# Claude Code (its settings files, plan files, or headless runner).
#
# This tree is the one every writer of a project's .agents/skills/
# deploys (Codex and Antigravity share that directory; the Antigravity
# plugin ships a byte copy, see sync-agy-skills.sh). Skills larger than
# Antigravity's 24,000-byte skill-body cap allows are therefore split
# here: a SKILL.md over SPLIT_BYTES is cut at the last `## ` heading
# outside a code fence that keeps SKILL.md within SPLIT_BYTES, and the
# rest moves to references/extended.md.

set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

CTX_SKILLS="internal/assets/claude/skills"
CODEX_SKILLS="internal/assets/codex/skills"

# Size above which SKILL.md is split, and the most bytes the kept head may
# hold; the margin under the 24,000-byte cap leaves room for the pointer.
SPLIT_BYTES=22000

# Claude-only skills: operate on Claude Code-specific state.
EXCLUDE=(
  ctx-permission-sanitize  # audits .claude/settings.local.json
  ctx-plan-import          # imports ~/.claude/plans/
  ctx-dream                # headless `claude -p` cron + guard.sh
  ctx-skill-create         # authors Claude Code skills/plugins
)

excluded() {
  local name="$1"
  # Guard the expansion: bash 3.2 under set -u aborts on an empty
  # array; see the lint-drift.sh guard and LEARNINGS 2026-08-19.
  for x in ${EXCLUDE[@]+"${EXCLUDE[@]}"}; do
    [ "$x" = "$name" ] && return 0
  done
  return 1
}

mkdir -p "$CODEX_SKILLS"

synced=0
removed=0
skipped=0

for ctx_dir in "$CTX_SKILLS"/*/; do
  skill_name=$(basename "$ctx_dir")
  ctx_skill="$ctx_dir/SKILL.md"
  [ -f "$ctx_skill" ] || continue

  if excluded "$skill_name"; then
    skipped=$((skipped + 1))
    continue
  fi

  mkdir -p "$CODEX_SKILLS/$skill_name"
  # Strip `allowed-tools:` line from frontmatter (Claude Code-specific).
  sed '/^allowed-tools:/d' "$ctx_skill" > "$CODEX_SKILLS/$skill_name/SKILL.md"

  # Mirror the skill's references/ directory (skill bodies cite these
  # files; shipping SKILL.md alone would point agents at 404s).
  rm -rf "$CODEX_SKILLS/$skill_name/references"
  if [ -d "$ctx_dir/references" ]; then
    cp -R "$ctx_dir/references" "$CODEX_SKILLS/$skill_name/references"
  fi

  # Antigravity's strict validator caps a SKILL.md body at 24,000 bytes.
  # For files over SPLIT_BYTES, split at the last `## ` heading that sits
  # outside a code fence (a `## ` line inside a fence is template text, and
  # cutting there leaves both halves with an open fence) and that starts
  # within the first SPLIT_BYTES bytes. LC_ALL=C makes length() count bytes.
  skill_file="$CODEX_SKILLS/$skill_name/SKILL.md"
  file_size=$(wc -c < "$skill_file" | tr -d '[:space:]')
  if [ "$file_size" -gt "$SPLIT_BYTES" ]; then
    split_line=$(LC_ALL=C awk -v max="$SPLIT_BYTES" '
      /^[[:space:]]*```/ { fenced = !fenced }
      !fenced && /^## / && bytes <= max { split_line = NR }
      { bytes += length($0) + 1 }
      END { print split_line }' "$skill_file")
    if [ -n "$split_line" ] && [ "$split_line" -gt 1 ]; then
      mkdir -p "$CODEX_SKILLS/$skill_name/references"
      extended_file="$CODEX_SKILLS/$skill_name/references/extended.md"

      # Write overflow section into references/extended.md
      sed -n "${split_line},\$p" "$skill_file" > "$extended_file"

      # Write head section and extended reference pointer into SKILL.md
      head_n=$((split_line - 1))
      tmp_head="${skill_file}.tmp"
      head -n "$head_n" "$skill_file" > "$tmp_head"
      cat << 'EOF' >> "$tmp_head"

## Extended Reference

Read `references/extended.md` in this skill directory for the remaining specification and detailed steps.
EOF
      mv "$tmp_head" "$skill_file"
    fi
  fi

  synced=$((synced + 1))
done

# Remove Codex skills whose ctx counterpart is gone or now excluded.
for codex_dir in "$CODEX_SKILLS"/*/; do
  [ -d "$codex_dir" ] || continue
  skill_name=$(basename "$codex_dir")
  if [ ! -f "$CTX_SKILLS/$skill_name/SKILL.md" ] || excluded "$skill_name"; then
    rm -rf "$codex_dir"
    removed=$((removed + 1))
  fi
done

# The Claude plugin root is dual-manifest: its .codex-plugin/plugin.json
# points Codex at hooks/codex.json, so a Codex that resolves the legacy
# .claude-plugin marketplace still gets working hooks. Keep that file a
# byte-copy of the canonical Codex manifest.
cp internal/assets/codex/hooks/hooks.json internal/assets/claude/hooks/codex.json
jq '.hooks = "./hooks/codex.json"' internal/assets/codex/.codex-plugin/plugin.json \
  > internal/assets/claude/.codex-plugin/plugin.json

echo "Codex skills synced: $synced updated, $skipped Claude-only (excluded), $removed removed."
