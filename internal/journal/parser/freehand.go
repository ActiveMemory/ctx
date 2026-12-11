//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package parser

import (
	"encoding/json"
	"path/filepath"

	cfgFreeHand "github.com/ActiveMemory/ctx/internal/config/freehand"
	cfgParser "github.com/ActiveMemory/ctx/internal/config/parser"
	"github.com/ActiveMemory/ctx/internal/config/session"
	cfgWarn "github.com/ActiveMemory/ctx/internal/config/warn"
	"github.com/ActiveMemory/ctx/internal/entity"
	errParser "github.com/ActiveMemory/ctx/internal/err/parser"
	ctxIo "github.com/ActiveMemory/ctx/internal/io"
	logWarn "github.com/ActiveMemory/ctx/internal/log/warn"
	"github.com/ActiveMemory/ctx/internal/slug"
)

// Ensure FreeHand implements Session.
var _ Session = (*FreeHand)(nil)

// NewFreeHand creates a new FreeHand session parser.
//
// Returns:
//   - *FreeHand: a parser instance for FreeHand journal.jsonl files
func NewFreeHand() *FreeHand {
	return &FreeHand{}
}

// Tool returns the tool identifier for this parser.
//
// Returns:
//   - string: the identifier "freehand"
func (p *FreeHand) Tool() string {
	return session.ToolFreeHand
}

// Matches returns true if the file appears to be a FreeHand session
// journal.
//
// Only a file named `journal.jsonl` directly inside a `log/` directory
// is considered, since that is the only JSONL file FreeHand writes in a
// session. Any other `.jsonl` file, even one beside the journal, is
// left alone so it never inherits the session's ID.
// Fast path: the parent session directory holds a `session.json` file.
// Fallback when it does not: the first non-empty JSONL line decodes to
// a known FreeHand event `kind` with a positive numeric `ts`.
//
// Parameters:
//   - path: file path to check
//
// Returns:
//   - bool: true if this parser can handle the file
func (p *FreeHand) Matches(path string) bool {
	if filepath.Base(path) != cfgFreeHand.FileJournalJSONL {
		return false
	}
	sessDir := freehandSessionDir(path)
	if sessDir == "" {
		return false
	}

	sessFile := filepath.Join(sessDir, cfgFreeHand.FileSessionJSON)
	if info, statErr := ctxIo.SafeStat(
		sessFile,
	); statErr == nil && !info.IsDir() {
		return true
	}

	f, scanner, openErr := openScanner(path, cfgParser.BufMaxSizeSchema)
	if openErr != nil {
		return false
	}
	defer func() {
		if closeErr := f.Close(); closeErr != nil {
			logWarn.Warn(cfgWarn.Close, path, closeErr)
		}
	}()

	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		var raw freehandRawEvent
		if unmarshalErr := json.Unmarshal(line, &raw); unmarshalErr != nil {
			return false
		}
		return freehandKnownKind(raw.Kind) && raw.TS > 0
	}

	return false
}

// ParseFile reads a FreeHand `log/journal.jsonl` and returns the
// reconstructed session.
//
// Parsing runs in two passes faithful to `freehand.export.timeline()`:
// Pass 1 scans JSONL lines (skipping malformed lines) and applies
// `rewind` cuts (prepending `<sessDir>/task.md` for headless `-p`
// sessions lacking an opening user event); Pass 2 converts surviving
// events into normalized messages while binding sibling metadata
// (`session.json`, `config.json`, `.state/meta.json`) and safely
// reading external tool outputs from `log/outputs/tNNN_cK.txt`.
// Sessions with zero user prose yield nil, and so does a journal
// outside a `<session>/log/` directory, which [FreeHand.Matches]
// never claims. Event kinds FreeHand [cfgFreeHand.TestedVersion]
// does not write are skipped with a warning, once per kind per
// process.
//
// The session ID is the session directory name, as FreeHand itself
// reports it. The free-form `session.json` title becomes the slug via
// [slug.FromTitle], falling back to the ID when the title has no
// ASCII letters or digits.
//
// Parameters:
//   - path: path to the FreeHand journal.jsonl file
//
// Returns:
//   - []*entity.Session: the parsed session (at most one), or nil
//   - error: non-nil if the file cannot be opened or scanned
func (p *FreeHand) ParseFile(path string) ([]*entity.Session, error) {
	sessDir := freehandSessionDir(path)
	if sessDir == "" {
		return nil, nil
	}
	f, scanner, openErr := openScanner(path, cfgParser.BufMaxSizeSchema)
	if openErr != nil {
		return nil, errParser.OpenFile(openErr)
	}
	defer func() {
		if closeErr := f.Close(); closeErr != nil {
			logWarn.Warn(cfgWarn.Close, path, closeErr)
		}
	}()

	events := freehandReadEvents(scanner)
	if scanErr := scanner.Err(); scanErr != nil {
		return nil, errParser.ScanFile(scanErr)
	}

	events = freehandPrependTask(sessDir, events)
	s := &entity.Session{
		Tool:       session.ToolFreeHand,
		SourceFile: path,
	}
	freehandLoadMetadata(s, sessDir)
	freehandBuildMessages(s, sessDir, events)

	prose := 0
	for _, msg := range s.Messages {
		if !msg.BelongsToUser() {
			continue
		}
		s.TurnCount++
		if msg.Text != "" {
			prose++
		}
	}
	if prose == 0 {
		return nil, nil
	}

	s.ID = filepath.Base(sessDir)
	// session.json titles are free-form; Slug must be filename-safe.
	s.Slug = slug.FromTitle(s.Slug)
	if s.Slug == "" {
		s.Slug = slug.FromTitle(s.ID)
	}
	if s.CWD != "" {
		s.Project = filepath.Base(s.CWD)
	}
	if !s.StartTime.IsZero() && !s.EndTime.IsZero() {
		s.Duration = s.EndTime.Sub(s.StartTime)
	}
	s.TotalTokens = s.TotalTokensIn + s.TotalTokensOut

	return []*entity.Session{s}, nil
}

// ParseLine parses a single FreeHand journal JSONL line statelessly
// without disk I/O.
//
// Empty lines return nil with no error; malformed JSON returns an
// unmarshal error. Bookkeeping events (`rewind`, `model_call`,
// non-error `turn_end`) and context-only user turns return nil.
//
// Parameters:
//   - line: raw JSONL line bytes to parse
//
// Returns:
//   - *entity.Message: the parsed message, or nil if the line carries none
//   - string: always empty (the session ID is the session directory name)
//   - error: non-nil if JSON unmarshaling fails
func (p *FreeHand) ParseLine(line []byte) (*entity.Message, string, error) {
	if len(line) == 0 {
		return nil, "", nil
	}

	var raw freehandRawEvent
	if unmarshalErr := json.Unmarshal(line, &raw); unmarshalErr != nil {
		return nil, "", errParser.Unmarshal(unmarshalErr)
	}

	return freehandConvertLine(raw), "", nil
}
