package main

import (
	"encoding/json"
	"testing"
)

func decode(t *testing.T, data []byte) map[string]any {
	t.Helper()
	var v map[string]any
	if err := json.Unmarshal(data, &v); err != nil {
		t.Fatalf("output is not valid JSON: %v (%s)", err, data)
	}
	return v
}

func TestRedactLine(t *testing.T) {
	got, err := redactLine([]byte(`{"user":"sam","access_token":"abc","nested":{"email":"sam@example.com"}}`))
	if err != nil {
		t.Fatal(err)
	}
	v := decode(t, got)
	if v["access_token"] != "[REDACTED]" {
		t.Fatalf("token not redacted: %s", got)
	}
	nested := v["nested"].(map[string]any)
	if nested["email"] != "[REDACTED]" {
		t.Fatalf("email not redacted: %s", got)
	}
	if v["user"] != "sam" {
		t.Fatalf("non-sensitive field changed: %s", got)
	}
}

func TestRedactKeyVariants(t *testing.T) {
	got, err := redactLine([]byte(`{"Authorization":"Bearer x","Access-Token":"y","PASSWORD":"z"}`))
	if err != nil {
		t.Fatal(err)
	}
	v := decode(t, got)
	for _, k := range []string{"Authorization", "Access-Token", "PASSWORD"} {
		if v[k] != "[REDACTED]" {
			t.Fatalf("%s not redacted: %s", k, got)
		}
	}
}

func TestRedactInsideArrays(t *testing.T) {
	got, err := redactLine([]byte(`{"events":[{"secret":"a"},{"ok":1}]}`))
	if err != nil {
		t.Fatal(err)
	}
	events := decode(t, got)["events"].([]any)
	if events[0].(map[string]any)["secret"] != "[REDACTED]" {
		t.Fatalf("array element not redacted: %s", got)
	}
	if events[1].(map[string]any)["ok"] != float64(1) {
		t.Fatalf("array element changed: %s", got)
	}
}

func TestInvalidJSON(t *testing.T) {
	if _, err := redactLine([]byte(`{not json}`)); err == nil {
		t.Fatal("expected an error for invalid JSON")
	}
}
