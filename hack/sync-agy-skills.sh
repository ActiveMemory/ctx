#!/usr/bin/env bash

#   /    ctx:                         https://ctx.ist
# ,'`./    do you remember?
# `.,'\
#   \    Copyright 2026-present Context contributors.
#                 SPDX-License-Identifier: Apache-2.0

# sync-agy-skills.sh — sync Antigravity plugin skills from the Codex skills.
#
# Codex and Antigravity share a project's .agents/skills/, so every
# writer of that directory deploys the same files. The Antigravity plugin
# (internal/assets/agy/skills/) therefore ships a byte copy of the Codex
# skill tree, which hack/sync-codex-skills.sh generates from the
# canonical ctx skills, including the split of skills too large for
# Antigravity's 24,000-byte skill-body cap. Run that script first;
# `make sync-agy-skills` does.

set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

CODEX_SKILLS="internal/assets/codex/skills"
AGY_SKILLS="internal/assets/agy/skills"

rm -rf "$AGY_SKILLS"
cp -R "$CODEX_SKILLS" "$AGY_SKILLS"

echo "Antigravity skills synced: byte copy of $CODEX_SKILLS."
