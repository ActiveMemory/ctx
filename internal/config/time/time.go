//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package time

import "time"

// Date and time format constants.
const (
	// DateFormat is the canonical YYYY-MM-DD date layout for time.Parse.
	DateFormat = "2006-01-02"
	// DateTimeFmt is DateFormat with hours and minutes (HH:MM).
	DateTimeFmt = "2006-01-02 15:04"
	// DateTimePreciseFmt is DateFormat with hours, minutes, and seconds.
	DateTimePreciseFmt = "2006-01-02 15:04:05"
	// Format is the hours:minutes:seconds layout for timestamps.
	Format = "15:04:05"
	// CompactTimestamp is the YYYYMMDD-HHMMSS layout used in entry headers
	// and task timestamps (e.g., 2026-01-28-143022).
	CompactTimestamp = "2006-01-02-150405"
	// RFC3339Compact is the compact UTC timestamp used in closeout
	// filename prefixes (e.g., 20260128T143022Z).
	RFC3339Compact = "20060102T150405Z"
	// RFC3339CompactMilli is RFC3339Compact with fixed-width
	// milliseconds, used in handover filename prefixes so name order
	// follows write order (e.g., 20260128T143022.123Z).
	RFC3339CompactMilli = "20060102T150405.000Z"
	// ISO8601NoColonTZ parses ISO-8601 timestamps whose timezone offset
	// omits the colon (e.g., 2026-04-12T10:15:30+0300 from FreeHand).
	ISO8601NoColonTZ = "2006-01-02T15:04:05.999999999-0700"
)

// DateMinLen is the minimum string length for a
// YYYY-MM-DD date (10 characters).
const DateMinLen = len(DateFormat)

// Byte positions of hyphens in a YYYY-MM-DD date string.
const (
	// DateHyphenPos1 is the index of the first hyphen (after YYYY).
	DateHyphenPos1 = 4
	// DateHyphenPos2 is the index of the second hyphen (after MM).
	DateHyphenPos2 = 7
)

// InclusiveUntilOffset is the duration added to an --until date to make
// it inclusive of the entire day (23:59:59).
const InclusiveUntilOffset = 24*time.Hour - time.Second

// OlderFormat is the Go time layout for dates older than a week.
// Exported because callers must format the fallback date
// before calling FormatTimeAgo.
const OlderFormat = "Jan 2, 2006"
