//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package agy

import (
	"encoding/json"
	"reflect"
	"testing"

	cfgAgy "github.com/ActiveMemory/ctx/internal/config/agy"
)

// TestResponseState checks that SetActive starts each hook run with
// no steps, no deny and no event, and that DrainSteps hands every
// step out once.
func TestResponseState(t *testing.T) {
	t.Cleanup(func() { SetActive(false) })

	SetActive(true)
	if !Active() {
		t.Fatal("Active() = false after SetActive(true)")
	}
	AddStep("stale")
	Deny("stale deny")
	SetEvent(cfgAgy.EventPreToolUse)

	SetActive(true)
	if got := DrainSteps(); got != nil {
		t.Errorf("SetActive kept steps %q", got)
	}
	if got := DenyReason(); got != "" {
		t.Errorf("SetActive kept deny %q", got)
	}
	if got := Event(); got != "" {
		t.Errorf("SetActive kept event %q", got)
	}

	SetEvent(cfgAgy.EventPostInvocation)
	if got := Event(); got != cfgAgy.EventPostInvocation {
		t.Errorf("Event() = %q, want %q", got, cfgAgy.EventPostInvocation)
	}
	Deny("blocked")
	if got := DenyReason(); got != "blocked" {
		t.Errorf("DenyReason() = %q, want %q", got, "blocked")
	}
	AddStep("")
	AddStep("one")
	AddStep("two")
	if got, want := DrainSteps(), []string{"one", "two"}; !reflect.DeepEqual(
		got, want,
	) {
		t.Errorf("DrainSteps() = %q, want %q", got, want)
	}
	if got := DrainSteps(); got != nil {
		t.Errorf("second DrainSteps() = %q, want nil", got)
	}

	SetActive(false)
	if Active() {
		t.Error("Active() = true after SetActive(false)")
	}
}

// TestFormatInjectSteps checks that empty steps are dropped, that no
// step left gives cfgAgy.EmptyJSON, and that the order is kept.
func TestFormatInjectSteps(t *testing.T) {
	for _, steps := range [][]string{nil, {}, {""}} {
		if got := FormatInjectSteps(steps); got != cfgAgy.EmptyJSON {
			t.Errorf("FormatInjectSteps(%q) = %q, want %q",
				steps, got, cfgAgy.EmptyJSON)
		}
	}

	var parsed injectStepsResponse
	res := FormatInjectSteps([]string{"step 1", "", "step 2"})
	if err := json.Unmarshal([]byte(res), &parsed); err != nil {
		t.Fatalf("unmarshal %q: %v", res, err)
	}
	var got []string
	for _, s := range parsed.InjectSteps {
		got = append(got, s.SystemMessage.SystemMessage)
	}
	if want := []string{"step 1", "step 2"}; !reflect.DeepEqual(got, want) {
		t.Errorf("injectSteps = %q, want %q", got, want)
	}
}

// TestFormatDecision covers the deny, the only decision ctx sends.
func TestFormatDecision(t *testing.T) {
	res := FormatDecision(cfgAgy.DecisionDeny, "access denied")
	var parsed decisionResponse
	if err := json.Unmarshal([]byte(res), &parsed); err != nil {
		t.Fatalf("unmarshal %q: %v", res, err)
	}
	if parsed.Decision != cfgAgy.DecisionDeny ||
		parsed.Reason != "access denied" {
		t.Errorf("decision = %+v", parsed)
	}
}
