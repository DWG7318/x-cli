package output

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestSuccessWritesUniversalEnvelope(t *testing.T) {
	var out bytes.Buffer
	if err := Success(&out, map[string]any{"ready": true}); err != nil {
		t.Fatal(err)
	}
	var value map[string]any
	if err := json.Unmarshal(out.Bytes(), &value); err != nil {
		t.Fatal(err)
	}
	if value["ok"] != true || value["data"].(map[string]any)["ready"] != true {
		t.Fatalf("value = %#v", value)
	}
}

func TestErrorWritesUniversalEnvelope(t *testing.T) {
	var out bytes.Buffer
	if err := Error(&out, "login_required", "manual login required"); err != nil {
		t.Fatal(err)
	}
	var value map[string]any
	if err := json.Unmarshal(out.Bytes(), &value); err != nil {
		t.Fatal(err)
	}
	errorValue := value["error"].(map[string]any)
	if value["ok"] != false || errorValue["code"] != "login_required" {
		t.Fatalf("value = %#v", value)
	}
}
