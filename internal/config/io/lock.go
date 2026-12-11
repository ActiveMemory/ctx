//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package io

// ErrnoSharingViolation is the Windows ERROR_SHARING_VIOLATION code.
// CreateFile returns it while another handle holds a file opened with
// no sharing; the Windows file lock reads it as "held". Declared here
// rather than pulled from golang.org/x/sys/windows to avoid a direct
// dependency for one value.
const ErrnoSharingViolation = 32
