//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package mcp

import (
	"errors"
	"fmt"
	"strings"

	"github.com/ActiveMemory/ctx/internal/assets/read/desc"
	"github.com/ActiveMemory/ctx/internal/config/embed/text"
)

// TypeContentRequired returns an error when type or content is missing
// from an MCP tool call.
//
// Returns:
//   - error: "type and content are required"
func TypeContentRequired() error {
	return errors.New(
		desc.Text(text.DescKeyMCPErrTypeContentRequired),
	)
}

// QueryRequired returns an error when query is missing from a search
// tool call.
//
// Returns:
//   - error: "query is required"
func QueryRequired() error {
	return errors.New(
		desc.Text(text.DescKeyMCPErrQueryRequired),
	)
}

// SearchRead wraps a failure to read the context directory during
// search.
//
// Parameters:
//   - dir: the directory path
//   - cause: the underlying read error
//
// Returns:
//   - error: "search: read <dir>: <cause>"
func SearchRead(dir string, cause error) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyMCPErrSearchRead), dir, cause,
	)
}

// UnknownEventType returns an error for an unrecognized session event
// type.
//
// Parameters:
//   - eventType: the unrecognized event type string
//
// Returns:
//   - error: "unknown event type: <eventType>"
func UnknownEventType(eventType string) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyMCPUnknownEventType),
		eventType,
	)
}

// InputTooLong returns an error indicating that a field exceeds the
// maximum allowed byte length.
//
// Parameters:
//   - field: the name of the field that was too long
//   - maxLen: the maximum allowed byte length
//
// Returns:
//   - error: "<field> exceeds maximum length (<maxLen> bytes)"
func InputTooLong(field string, maxLen int) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyMCPErrInputTooLong),
		field, maxLen,
	)
}

// InputWhitespace returns an error indicating that a field written as
// a single-word tag contains whitespace.
//
// Parameters:
//   - field: the name of the field that contains whitespace
//
// Returns:
//   - error: "<field> must not contain whitespace"
func InputWhitespace(field string) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyMCPErrInputWhitespace), field,
	)
}

// ArgRequired returns an error indicating that a required tool
// argument is missing or empty.
//
// Parameters:
//   - name: the argument name
//
// Returns:
//   - error: "<name> is required"
func ArgRequired(name string) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyMCPErrArgRequired), name,
	)
}

// ArgType returns an error indicating that a tool argument has
// the wrong JSON type.
//
// Parameters:
//   - name: the argument name
//   - want: the expected JSON Schema type
//
// Returns:
//   - error: "<name> must be of type <want>"
func ArgType(name, want string) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyMCPErrArgType), name, want,
	)
}

// CommandFailed wraps the error of a CLI command run through the
// command bridge together with what the command printed, so the
// MCP client sees the same text a terminal user would.
//
// Parameters:
//   - output: everything the command printed before failing
//   - cause: the command's error
//
// Returns:
//   - error: cause alone when output is blank, otherwise
//     "<output>\nError: <cause>"
func CommandFailed(output string, cause error) error {
	trimmed := strings.TrimSpace(output)
	if trimmed == "" {
		return cause
	}
	return fmt.Errorf(
		desc.Text(text.DescKeyMCPErrCommandFailed), trimmed, cause,
	)
}

// Detach returns an error indicating that a detached ctx process
// could not be started.
//
// Parameters:
//   - command: the command path that was to run (e.g. "dream")
//   - cause: the underlying start error
//
// Returns:
//   - error: "start ctx <command>: <cause>"
func Detach(command string, cause error) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyMCPErrDetach), command, cause,
	)
}

// TopicInvalid returns an error indicating that a kb topic name
// is not a plain slug.
//
// Parameters:
//   - topic: the rejected topic name
//
// Returns:
//   - error: "invalid topic name: <topic>"
func TopicInvalid(topic string) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyMCPErrTopicInvalid), topic,
	)
}

// TopicNotFound returns an error indicating that a kb topic page
// does not exist.
//
// Parameters:
//   - topic: the topic name that was looked up
//
// Returns:
//   - error: "topic not found: <topic>"
func TopicNotFound(topic string) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyMCPErrTopicNotFound), topic,
	)
}

// ArgEnum returns an error indicating that a tool argument is not
// one of its allowed values.
//
// Parameters:
//   - name: the argument name
//   - allowed: the allowed values, comma-separated
//
// Returns:
//   - error: "<name> must be one of: <allowed>"
func ArgEnum(name, allowed string) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyMCPErrArgEnum), name, allowed,
	)
}

// ArgOutsideProject returns an error indicating that a path
// argument resolves outside the project root.
//
// Parameters:
//   - name: the argument name
//
// Returns:
//   - error: "<name> must be a path inside the project"
func ArgOutsideProject(name string) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyMCPErrArgOutsideProject), name,
	)
}

// ArgOneOf returns an error indicating that none of a group of
// alternative arguments was given.
//
// Parameters:
//   - names: the alternative argument names, comma-separated
//
// Returns:
//   - error: "one of these is required: <names>"
func ArgOneOf(names string) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyMCPErrArgOneOf), names,
	)
}

// ArgConflict returns an error indicating that mutually exclusive
// arguments were given together.
//
// Parameters:
//   - names: the conflicting argument names, comma-separated
//
// Returns:
//   - error: "give only one of: <names>"
func ArgConflict(names string) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyMCPErrArgConflict), names,
	)
}

// CommandPanic returns an error for a CLI command that panicked
// while running through the command bridge. The server recovers
// so that one failing command does not end the session.
//
// Parameters:
//   - command: the command name
//   - recovered: the value recovered from the panic
//
// Returns:
//   - error: "ctx <command> failed unexpectedly: <recovered>"
func CommandPanic(command string, recovered any) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyMCPErrCommandPanic), command, recovered,
	)
}

// DraftInvalid returns an error indicating that an inline draft
// is not a valid JSON document.
//
// Parameters:
//   - name: the argument name
//
// Returns:
//   - error: "<name> must be valid JSON"
func DraftInvalid(name string) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyMCPErrDraftInvalid), name,
	)
}

// ArgInvalid returns an error indicating that a tool argument
// was given a value it cannot take.
//
// Parameters:
//   - name: the argument name
//   - value: the rejected value
//
// Returns:
//   - error: "invalid <name>: <value>"
func ArgInvalid(name, value string) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyMCPErrArgInvalid), name, value,
	)
}

// ArgNegative returns an error indicating that an integer
// argument is negative.
//
// Parameters:
//   - name: the argument name
//
// Returns:
//   - error: "<name> must not be negative"
func ArgNegative(name string) error {
	return fmt.Errorf(
		desc.Text(text.DescKeyMCPErrArgNegative), name,
	)
}
