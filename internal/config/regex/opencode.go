//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package regex

import "regexp"

// OpenCodeVersion captures the major version from `opencode --version`
// output. OpenCode 1 prints a bare "1.18.18"; OpenCode 2 prints
// "opencode v2.4.3". Only a line that is a version counts, so a
// launcher banner or a notice carrying some other dotted number
// (a runtime version, an address) is not taken for it.
var OpenCodeVersion = regexp.MustCompile(
	`(?m)^(?:opencode\s+)?v?(\d+)\.\d+\.\d+(?:[-+]\S*)?\s*$`,
)

// OpenCodePreviewVersion matches the stamp OpenCode puts on
// preview-channel builds, "0.0.0-<channel>-<build>". It names no
// major version: an OpenCode 2 beta reports it too.
var OpenCodePreviewVersion = regexp.MustCompile(
	`(?m)^(?:opencode\s+)?v?0\.0\.0-\S+\s*$`,
)
