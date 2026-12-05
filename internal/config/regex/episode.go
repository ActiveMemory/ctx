//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package regex

import "regexp"

// EpisodeSecretPEM matches PEM-encoded private key blocks (and
// truncated blocks running to the end of a snippet) for redaction in
// episode digests. Consumed by internal/dream.
var EpisodeSecretPEM = regexp.MustCompile(
	`(?s)-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----.*?` +
		`(?:-----END [A-Z0-9 ]*PRIVATE KEY-----|$)`,
)

// EpisodeSecretBearer matches HTTP Bearer authorization tokens on a
// single line without matching already-redacted placeholders. Consumed
// by internal/dream.
var EpisodeSecretBearer = regexp.MustCompile(
	`(?i)\bBearer[ \t]+[A-Za-z0-9._~+/=-]{3,}`,
)

// EpisodeSecretOpenAI matches OpenAI and Anthropic API keys
// (sk-..., sk-ant-..., sk-proj-...) for episode redaction. Consumed
// by internal/dream.
var EpisodeSecretOpenAI = regexp.MustCompile(
	`\bsk-[A-Za-z0-9_-]{8,}`,
)

// EpisodeSecretGitHub matches GitHub classic and fine-grained personal
// access tokens (ghp_, gho_, ghu_, ghs_, ghr_, github_pat_). Consumed
// by internal/dream.
var EpisodeSecretGitHub = regexp.MustCompile(
	`\b(?:gh[pousr]_[A-Za-z0-9]{8,}|` +
		`github_pat_[A-Za-z0-9_]{8,})\b`,
)

// EpisodeSecretAWS matches AWS access key IDs (AKIA followed by 16
// uppercase alphanumeric characters). Consumed by internal/dream.
var EpisodeSecretAWS = regexp.MustCompile(
	`\bAKIA[0-9A-Z]{16}\b`,
)

// EpisodeSecretJWT matches JSON Web Tokens (a base64url header
// starting with eyJ, a payload, and an optional signature). Consumed
// by internal/dream.
var EpisodeSecretJWT = regexp.MustCompile(
	`\beyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]*`,
)

// EpisodeSecretSlack matches Slack tokens (xoxb-, xoxp-, xoxa-,
// xoxr-, xoxe- and xapp- forms). Consumed by internal/dream.
var EpisodeSecretSlack = regexp.MustCompile(
	`\bx(?:ox[a-z]|app)-[A-Za-z0-9-]{10,}`,
)

// EpisodeSecretStripe matches Stripe secret and restricted keys
// (sk_live_, sk_test_, rk_live_, rk_test_). Consumed by internal/dream.
var EpisodeSecretStripe = regexp.MustCompile(
	`\b[rs]k_(?:live|test)_[A-Za-z0-9]{10,}`,
)

// EpisodeSecretGoogle matches Google API keys (AIza followed by 35
// base64url characters). Consumed by internal/dream.
var EpisodeSecretGoogle = regexp.MustCompile(
	`\bAIza[0-9A-Za-z_-]{35}`,
)

// EpisodeSecretGitLab matches GitLab personal access tokens (glpat-).
// Consumed by internal/dream.
var EpisodeSecretGitLab = regexp.MustCompile(
	`\bglpat-[0-9A-Za-z_-]{20,}`,
)

// EpisodeSecretBasic matches HTTP Basic authorization credentials,
// capturing the header prefix in group 1. Anchored on the header name
// so prose such as "basic auth" is left alone. Consumed by
// internal/dream.
var EpisodeSecretBasic = regexp.MustCompile(
	`(?i)(\bAuthorization"?[ \t]*:[ \t]*"?Basic[ \t]+)[A-Za-z0-9+/=]{3,}`,
)

// EpisodeSecretURLUserinfo matches the user:password@ part of a URL,
// capturing the scheme in group 1. Userinfo without a colon
// (ssh://git@host) is left alone. Consumed by internal/dream.
var EpisodeSecretURLUserinfo = regexp.MustCompile(
	`(?i)(\b[a-z][a-z0-9+.-]*://)[^\s/?#@:]*:[^\s/?#]+@`,
)

// EpisodeSecretAssign matches key-value secret assignments
// (API_KEY=..., X-API-Key: ..., apiKey: ..., SECRET: ..., TOKEN=...,
// PASSWORD=..., PRIVATE_KEY=...) with optional quotes, capturing the
// key in group 1 and separator in group 2 while skipping
// already-redacted values. Consumed by internal/dream.
var EpisodeSecretAssign = regexp.MustCompile(
	`(?i)(\b[A-Z0-9_]*(?:API[_-]?KEY|SECRET[_-]?KEY|ACCESS[_-]?KEY|` +
		`PRIVATE[_-]?KEY|SECRET|TOKEN|PASSWORD|PASSWD)\b)` +
		`("?[ \t]*[:=][ \t]*)` +
		`(?:"[^"\r\n]+"|'[^'\r\n]+'|` +
		`[^\s"',;}\])\[]` +
		`[^\s"',;}\])]*)`,
)

// EpisodeEnvPrefix matches leading POSIX environment variable
// assignments (with optional leading env command) before a shell
// command. Consumed by internal/dream.
var EpisodeEnvPrefix = regexp.MustCompile(
	`^(?:env[ \t]+)?(?:[A-Za-z_][A-Za-z0-9_]*=` +
		`(?:"[^"]*"|'[^']*'|\S*)[ \t]+)+`,
)

// EpisodePSEnvPrefix matches leading PowerShell $env:VAR = value
// statements terminated by semicolon or newline before a command.
// Consumed by internal/dream.
var EpisodePSEnvPrefix = regexp.MustCompile(
	`(?i)^(?:\$env:[A-Za-z_][A-Za-z0-9_]*[ \t]*=[ \t]*` +
		`(?:"[^"]*"|'[^']*'|[^;\r\n]+)[ \t]*[;\r\n]\s*)+`,
)

// EpisodeWrapUpSlash matches an explicit /ctx-wrap-up command token in
// a user message (standalone, inline, or inside <command-name> tags).
// Consumed by internal/dream.
var EpisodeWrapUpSlash = regexp.MustCompile(
	`(?i)(?:^|[\s>])/ctx-wrap-up(?:$|[\s<.,!?:;])`,
)

// EpisodeWrapUpSkill matches a JSON Skill tool input invoking
// ctx-wrap-up via either a "skill" or "name" field. Consumed by
// internal/dream.
var EpisodeWrapUpSkill = regexp.MustCompile(
	`(?i)"(?:skill|name)"\s*:\s*"/?ctx-wrap-up"`,
)

// EpisodePatchFile matches apply_patch file header lines
// (*** Update File: <path> and *** Add File: <path>) and captures the
// target path in group 1. Consumed by internal/dream.
var EpisodePatchFile = regexp.MustCompile(
	`(?m)^\*{3}[ \t]+(?:Update|Add)[ \t]+File:[ \t]*(.+?)[ \t\r]*$`,
)

// EpisodeSlashOnly matches user messages whose entire trimmed text is a
// slash-command invocation or Claude Code command tag wrapper. Consumed
// by internal/dream.
var EpisodeSlashOnly = regexp.MustCompile(
	`(?i)^(?:/[a-z][a-z0-9:_-]*(?:[ \t]+[^\r\n]*)?|` +
		`(?s:(?:<(?:command-name|command-message|command-args|` +
		`local-command-[a-z-]+)>.*?` +
		`</(?:command-name|command-message|command-args|` +
		`local-command-[a-z-]+)>\s*)+))$`,
)

// EpisodeUserCorrection matches explicit corrective or redirecting
// phrasing in mid-session user turns while avoiding routine follow-up
// prompts. Negative imperatives (don't, do not, never) count only at
// the start of the text, a sentence, or a clause, or right after
// "please", "no", or "but", so observations such as "I don't see
// output" do not match. Consumed by internal/dream.
var EpisodeUserCorrection = regexp.MustCompile(
	`(?i)(?:\binstead\s+of\b|` +
		`\buse\b[^\r\n.!?]{1,80}\binstead\b|` +
		`(?:^|[.!?;:,\n]\s*|\b(?:please|no|but)\s+)` +
		`(?:don['’]t\b|do\s+not\b|never\s+[a-z])|` +
		`\bwrong\b|` +
		`\brevert\b|` +
		`\bundo\b|` +
		`(?:^|[.!?;]\s*)stop\b|` +
		`\bstop\s+(?:doing|using|editing|touching|` +
		`adding|modifying|running|changing|writing|that)\b|` +
		`(?:^|[.!?;]\s*)(?:no|actually|wait)\s*[,!])`,
)
