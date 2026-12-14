//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package agy

// SuffixClaim is the suffix of a pending queue ([PrefixPendingQueue])
// claimed for draining: the queue is renamed to it, then read and
// removed.
const SuffixClaim = ".tmp"
