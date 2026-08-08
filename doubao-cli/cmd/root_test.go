package cmd

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestLoginStatusReportsExtensionDisconnectedAsJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"running":true,"extension_connected":false,"version":"v1.10.3"}`))
	}))
	defer server.Close()

	var stdout, stderr bytes.Buffer
	code := Execute([]string{"--webbridge-url", server.URL, "login-status"}, &stdout, &stderr)
	if code == 0 {
		t.Fatalf("exit code = 0, stdout=%s", stdout.String())
	}
	var envelope struct {
		OK    bool `json:"ok"`
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &envelope); err != nil {
		t.Fatalf("invalid json: %v\n%s", err, stdout.String())
	}
	if envelope.OK || envelope.Error.Code != "extension_not_connected" {
		t.Fatalf("envelope = %#v", envelope)
	}
}

func TestLoginStatusReadsAuthenticatedDoubaoPage(t *testing.T) {
	server, actions := fakeWebBridge(t)
	defer server.Close()

	var stdout, stderr bytes.Buffer
	code := Execute([]string{"--webbridge-url", server.URL, "login-status"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, stdout=%s stderr=%s", code, stdout.String(), stderr.String())
	}
	var envelope struct {
		OK   bool `json:"ok"`
		Data struct {
			Browser         string   `json:"browser"`
			Authenticated   bool     `json:"authenticated"`
			PromptAvailable bool     `json:"prompt_available"`
			HumanRequired   bool     `json:"human_required"`
			Capabilities    []string `json:"capabilities"`
			Origin          string   `json:"origin"`
			SurfaceRevision string   `json:"surface_revision"`
		} `json:"data"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &envelope); err != nil {
		t.Fatalf("invalid json: %v\n%s", err, stdout.String())
	}
	if !envelope.OK || envelope.Data.Browser != "webbridge" || !envelope.Data.Authenticated || !envelope.Data.PromptAvailable || envelope.Data.HumanRequired {
		t.Fatalf("envelope = %#v", envelope)
	}
	if envelope.Data.Origin != "https://www.doubao.com" || envelope.Data.SurfaceRevision == "" || !contains(envelope.Data.Capabilities, "chat") {
		t.Fatalf("data = %#v", envelope.Data)
	}
	if want := []string{"find_tab", "evaluate"}; !reflect.DeepEqual(*actions, want) {
		t.Fatalf("actions = %#v, want %#v", *actions, want)
	}
}

func TestCapabilitiesUsesSameReadOnlyPageInspection(t *testing.T) {
	server, actions := fakeWebBridge(t)
	defer server.Close()

	var stdout, stderr bytes.Buffer
	code := Execute([]string{"--webbridge-url", server.URL, "capabilities"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, stdout=%s stderr=%s", code, stdout.String(), stderr.String())
	}
	var envelope struct {
		OK   bool `json:"ok"`
		Data struct {
			Capabilities []string `json:"capabilities"`
		} `json:"data"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &envelope); err != nil {
		t.Fatal(err)
	}
	if !envelope.OK || !contains(envelope.Data.Capabilities, "chat") {
		t.Fatalf("envelope = %#v", envelope)
	}
	if want := []string{"find_tab", "evaluate"}; !reflect.DeepEqual(*actions, want) {
		t.Fatalf("actions = %#v, want %#v", *actions, want)
	}
}

func fakeWebBridge(t *testing.T) (*httptest.Server, *[]string) {
	t.Helper()
	actions := []string{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/status":
			_, _ = w.Write([]byte(`{"running":true,"extension_connected":true,"extension_version":"1.9.13","version":"v1.10.3"}`))
		case "/command":
			var request struct {
				Action  string         `json:"action"`
				Session string         `json:"session"`
				Args    map[string]any `json:"args"`
			}
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				t.Fatal(err)
			}
			if request.Session == "" {
				t.Fatal("missing isolated session")
			}
			actions = append(actions, request.Action)
			if request.Action == "evaluate" {
				writeBridgeData(w, map[string]any{"type": "object", "value": map[string]any{
					"href": "https://www.doubao.com/chat/owned", "title": "Doubao",
					"hasPromptInput": true, "hasLoginControl": false, "hasCaptcha": false,
				}})
				return
			}
			writeBridgeData(w, map[string]any{"success": true})
		default:
			http.NotFound(w, r)
		}
	}))
	return server, &actions
}

func writeBridgeData(w http.ResponseWriter, data any) {
	_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "data": data})
}

func contains(values []string, value string) bool {
	for _, got := range values {
		if got == value {
			return true
		}
	}
	return false
}
