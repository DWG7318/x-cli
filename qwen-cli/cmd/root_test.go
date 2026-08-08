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
		t.Fatalf("code=0 stdout=%s", stdout.String())
	}
	var envelope struct {
		OK    bool `json:"ok"`
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &envelope); err != nil {
		t.Fatal(err)
	}
	if envelope.OK || envelope.Error.Code != "extension_not_connected" {
		t.Fatalf("envelope = %#v", envelope)
	}
}

func TestLoginStatusAndCapabilitiesUseReadOnlyInspection(t *testing.T) {
	for _, command := range []string{"login-status", "capabilities"} {
		t.Run(command, func(t *testing.T) {
			server, actions := fakeWebBridge(t)
			defer server.Close()
			var stdout, stderr bytes.Buffer
			code := Execute([]string{"--webbridge-url", server.URL, command}, &stdout, &stderr)
			if code != 0 {
				t.Fatalf("code=%d stdout=%s stderr=%s", code, stdout.String(), stderr.String())
			}
			var envelope struct {
				OK   bool `json:"ok"`
				Data struct {
					Browser         string   `json:"browser"`
					Authenticated   bool     `json:"authenticated"`
					PromptAvailable bool     `json:"prompt_available"`
					Capabilities    []string `json:"capabilities"`
					Origin          string   `json:"origin"`
				} `json:"data"`
			}
			if err := json.Unmarshal(stdout.Bytes(), &envelope); err != nil {
				t.Fatal(err)
			}
			if !envelope.OK || envelope.Data.Browser != "webbridge" || !envelope.Data.Authenticated || !envelope.Data.PromptAvailable || envelope.Data.Origin != "https://www.qianwen.com" || !contains(envelope.Data.Capabilities, "chat") {
				t.Fatalf("envelope = %#v", envelope)
			}
			if want := []string{"find_tab", "evaluate"}; !reflect.DeepEqual(*actions, want) {
				t.Fatalf("actions=%#v want=%#v", *actions, want)
			}
		})
	}
}

func fakeWebBridge(t *testing.T) (*httptest.Server, *[]string) {
	t.Helper()
	actions := []string{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/status" {
			_, _ = w.Write([]byte(`{"running":true,"extension_connected":true,"extension_version":"1.9.13","version":"v1.10.3"}`))
			return
		}
		var request struct {
			Action  string `json:"action"`
			Session string `json:"session"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Fatal(err)
		}
		if request.Session == "" {
			t.Fatal("missing isolated session")
		}
		actions = append(actions, request.Action)
		data := map[string]any{"success": true}
		if request.Action == "evaluate" {
			data = map[string]any{"type": "object", "value": map[string]any{
				"href": "https://www.qianwen.com/", "hasPromptInput": true,
				"hasLoginControl": false, "hasCaptcha": false,
			}}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "data": data})
	}))
	return server, &actions
}

func contains(values []string, value string) bool {
	for _, item := range values {
		if item == value {
			return true
		}
	}
	return false
}
