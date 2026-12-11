//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package agy

import (
	"encoding/json"
	"sync"

	cfgAgy "github.com/ActiveMemory/ctx/internal/config/agy"
)

var (
	// responseMu guards the per-invocation hook response state.
	responseMu sync.Mutex
	// active reports whether this hook run speaks the Antigravity
	// protocol.
	active bool
	// steps holds the messages recorded for injectSteps.
	steps []string
	// denyReason holds the reason of a recorded PreToolUse deny.
	denyReason string
	// event holds the payload's hookEventName.
	event string
)

// SetActive turns the Antigravity hook protocol on or off for this
// hook run, and clears the recorded steps, deny and event.
//
// Parameters:
//   - on: true when the hook runs for Antigravity
func SetActive(on bool) {
	responseMu.Lock()
	defer responseMu.Unlock()
	active = on
	steps = nil
	denyReason = ""
	event = ""
}

// Active reports whether this hook run speaks the Antigravity
// protocol.
//
// Returns:
//   - bool: true in Antigravity mode
func Active() bool {
	responseMu.Lock()
	defer responseMu.Unlock()
	return active
}

// AddStep records a message for the injectSteps response. Empty
// messages are ignored.
//
// Parameters:
//   - s: message text
func AddStep(s string) {
	if s == "" {
		return
	}
	responseMu.Lock()
	defer responseMu.Unlock()
	steps = append(steps, s)
}

// DrainSteps returns the recorded steps and clears them.
//
// Returns:
//   - []string: recorded steps in order, or nil when there are none
func DrainSteps() []string {
	responseMu.Lock()
	defer responseMu.Unlock()
	out := steps
	steps = nil
	return out
}

// Deny records a PreToolUse deny for the response written at exit.
//
// Parameters:
//   - reason: explanation shown to the agent
func Deny(reason string) {
	responseMu.Lock()
	defer responseMu.Unlock()
	denyReason = reason
}

// DenyReason returns the reason of the recorded deny.
//
// Returns:
//   - string: deny reason, or "" when nothing was denied
func DenyReason() string {
	responseMu.Lock()
	defer responseMu.Unlock()
	return denyReason
}

// SetEvent records the payload's hookEventName.
//
// Parameters:
//   - e: event name, such as cfgAgy.EventPreInvocation
func SetEvent(e string) {
	responseMu.Lock()
	defer responseMu.Unlock()
	event = e
}

// Event returns the payload's hookEventName.
//
// Returns:
//   - string: event name, or "" when the payload had none
func Event() string {
	responseMu.Lock()
	defer responseMu.Unlock()
	return event
}

// FormatInjectSteps builds an Antigravity injectSteps response.
// Empty steps are skipped.
//
// Parameters:
//   - msgs: system message texts to inject
//
// Returns:
//   - string: JSON-encoded injectSteps response, or cfgAgy.EmptyJSON
//     when no step is left
func FormatInjectSteps(msgs []string) string {
	items := make([]injectStep, 0, len(msgs))
	for _, m := range msgs {
		if m == "" {
			continue
		}
		items = append(items, injectStep{
			SystemMessage: systemMessage{SystemMessage: m},
		})
	}
	if len(items) == 0 {
		return cfgAgy.EmptyJSON
	}
	data, marshalErr := json.Marshal(injectStepsResponse{InjectSteps: items})
	if marshalErr != nil {
		return cfgAgy.EmptyJSON
	}
	return string(data)
}

// FormatDecision builds an Antigravity PreToolUse decision response.
// ctx only sends cfgAgy.DecisionDeny: `allow` would auto-approve.
//
// Parameters:
//   - decision: decision value, such as cfgAgy.DecisionDeny
//   - reason: explanation for the decision (omitted if empty)
//
// Returns:
//   - string: JSON-encoded decision response, or cfgAgy.EmptyJSON,
//     which PreToolUse also reads as a deny, if encoding fails
func FormatDecision(decision, reason string) string {
	data, marshalErr := json.Marshal(
		decisionResponse{Decision: decision, Reason: reason},
	)
	if marshalErr != nil {
		return cfgAgy.EmptyJSON
	}
	return string(data)
}
