//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package rc

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/ActiveMemory/ctx/internal/assets"
	"github.com/ActiveMemory/ctx/internal/config/asset"
)

// TestSchemaCoversCtxRC asserts a bijection between the yaml tags of
// the real rc.CtxRC struct and the properties declared in the embedded
// .ctxrc JSON schema. It reflects over the live struct (not a
// hand-maintained copy) so a field added to CtxRC without a matching
// schema property — or vice versa — fails the build's tests.
func TestSchemaCoversCtxRC(t *testing.T) {
	schema := readSchema(t)
	assertSchemaCovers(t, reflect.TypeOf(CtxRC{}), schema.Properties)
}

// TestSchemaCoversDreamRC asserts the same bijection one level down,
// between the yaml tags of rc.DreamRC and the properties of the
// schema's dream object, so a dream setting cannot go unlisted.
func TestSchemaCoversDreamRC(t *testing.T) {
	var dream schemaObject
	if parseErr := json.Unmarshal(
		readSchema(t).Properties["dream"], &dream,
	); parseErr != nil {
		t.Fatalf("parse dream schema: %v", parseErr)
	}
	assertSchemaCovers(t, reflect.TypeOf(DreamRC{}), dream.Properties)
}

// schemaObject is a JSON schema object reduced to its properties.
type schemaObject struct {
	Properties map[string]json.RawMessage `json:"properties"`
}

// readSchema parses the embedded .ctxrc JSON schema.
func readSchema(t *testing.T) schemaObject {
	t.Helper()
	schemaData, readErr := assets.FS.ReadFile(asset.PathCtxrcSchema)
	if readErr != nil {
		t.Fatalf("read schema: %v", readErr)
	}
	var schema schemaObject
	if parseErr := json.Unmarshal(schemaData, &schema); parseErr != nil {
		t.Fatalf("parse schema: %v", parseErr)
	}
	return schema
}

// assertSchemaCovers fails unless the yaml-tagged fields of rt and
// the schema properties name the same keys.
func assertSchemaCovers(
	t *testing.T, rt reflect.Type, properties map[string]json.RawMessage,
) {
	t.Helper()
	structKeys := make(map[string]bool)
	for i := 0; i < rt.NumField(); i++ {
		tag := rt.Field(i).Tag.Get("yaml")
		if tag == "" || tag == "-" {
			continue
		}
		// Strip options like ",omitempty" to get the bare key.
		name := strings.Split(tag, ",")[0]
		if name == "" {
			continue
		}
		structKeys[name] = true
	}

	if len(structKeys) == 0 {
		t.Fatalf("reflected zero yaml-tagged fields from %s", rt.Name())
	}

	// Every struct field must appear in the schema.
	for key := range structKeys {
		if _, ok := properties[key]; !ok {
			t.Errorf("%s field %q has no schema property", rt.Name(), key)
		}
	}
	// Every schema property must map to a struct field.
	for key := range properties {
		if _, ok := structKeys[key]; !ok {
			t.Errorf("schema property %q has no %s field", key, rt.Name())
		}
	}
}
