// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package register

import (
	"encoding/json"
	"testing"

	"github.com/google/jsonschema-go/jsonschema"
)

func TestCallInputBodySchemaAllowsObject(t *testing.T) {
	s, err := jsonschema.For[CallInput](nil)
	if err != nil {
		t.Fatal(err)
	}
	body := s.Properties["body"]
	if body == nil {
		t.Fatal("missing body property")
	}
	if body.Type == "array" {
		t.Fatalf("body must not be array (json.RawMessage/[]byte trap); got type=%q items=%#v", body.Type, body.Items)
	}
	if body.Items != nil && body.Items.Type == "integer" {
		t.Fatalf("body.items must not be integer; got %#v", body.Items)
	}

	rs, err := s.Resolve(nil)
	if err != nil {
		t.Fatal(err)
	}
	instance := map[string]any{
		"path_params": map[string]any{},
		"body":        map[string]any{"domains": "a.com", "wildcard": false},
	}
	if err := rs.Validate(instance); err != nil {
		t.Fatalf("object body should validate: %v\nschema=%s", err, mustJSON(s))
	}
}

func TestCallInputQueryAllowsNumber(t *testing.T) {
	s, err := jsonschema.For[CallInput](nil)
	if err != nil {
		t.Fatal(err)
	}
	query := s.Properties["query"]
	if query == nil || query.AdditionalProperties == nil {
		t.Fatal("missing query additionalProperties")
	}
	if query.AdditionalProperties.Type == "string" {
		t.Fatal("query values must accept numbers, not only strings")
	}
	rs, err := s.Resolve(nil)
	if err != nil {
		t.Fatal(err)
	}
	instance := map[string]any{"query": map[string]any{"limit": 50, "q": "mysql", "active": true}}
	if err := rs.Validate(instance); err != nil {
		t.Fatalf("numeric query should validate: %v", err)
	}
	raw, err := json.Marshal(instance)
	if err != nil {
		t.Fatal(err)
	}
	var in CallInput
	if err := json.Unmarshal(raw, &in); err != nil {
		t.Fatal(err)
	}
	got, err := stringifyQuery(in.Query)
	if err != nil {
		t.Fatal(err)
	}
	if got["limit"] != "50" || got["q"] != "mysql" || got["active"] != "true" {
		t.Fatalf("got %#v", got)
	}
	if _, err := stringifyQuery(map[string]any{"filter": map[string]any{"a": 1}}); err == nil {
		t.Fatal("nested query value should fail")
	}
}

func mustJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return err.Error()
	}
	return string(b)
}
