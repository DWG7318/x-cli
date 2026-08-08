package browser

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestStatusUsesConfiguredDaemonURL(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/status" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"running":true,"extension_connected":true,"extension_version":"1.9.13","version":"v1.10.3"}`))
	}))
	defer server.Close()

	got, err := NewClient(server.URL, "doubao-test").Status()
	if err != nil {
		t.Fatal(err)
	}
	if !got.Running || !got.ExtensionConnected || got.ExtensionVersion != "1.9.13" {
		t.Fatalf("status = %#v", got)
	}
}

func TestCallSendsIsolatedSessionAndAction(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Action  string         `json:"action"`
			Session string         `json:"session"`
			Args    map[string]any `json:"args"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Fatal(err)
		}
		if request.Action != "find_tab" || request.Session != "doubao-test" {
			t.Fatalf("request = %#v", request)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true,"data":{"success":true}}`))
	}))
	defer server.Close()

	if _, err := NewClient(server.URL, "doubao-test").Call("find_tab", map[string]any{"active": true}); err != nil {
		t.Fatal(err)
	}
}

func TestBrowserHelpersUseExpectedWebBridgeActions(t *testing.T) {
	actions := []string{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Action string         `json:"action"`
			Args   map[string]any `json:"args"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Fatal(err)
		}
		actions = append(actions, request.Action)
		w.Header().Set("Content-Type", "application/json")
		if request.Action == "evaluate" {
			_, _ = w.Write([]byte(`{"ok":true,"data":{"type":"object","value":{"ready":true}}}`))
			return
		}
		_, _ = w.Write([]byte(`{"ok":true,"data":{"success":true}}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "doubao-test")
	if err := client.FindTab("https://www.doubao.com/", true); err != nil {
		t.Fatal(err)
	}
	if err := client.BringToFront(); err != nil {
		t.Fatal(err)
	}
	if err := client.Fill("textarea", "hello"); err != nil {
		t.Fatal(err)
	}
	var state struct {
		Ready bool `json:"ready"`
	}
	if err := client.EvaluateValue("({ready:true})", &state); err != nil {
		t.Fatal(err)
	}
	if !state.Ready {
		t.Fatal("evaluate value was not decoded")
	}
	if want := []string{"find_tab", "cdp", "fill", "evaluate"}; !reflect.DeepEqual(actions, want) {
		t.Fatalf("actions = %#v, want %#v", actions, want)
	}
}

func TestNavigateUsesQwenTabGroup(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Args map[string]any `json:"args"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Fatal(err)
		}
		if request.Args["group_title"] != "qwen-cli" {
			t.Fatalf("args = %#v", request.Args)
		}
		_, _ = w.Write([]byte(`{"ok":true,"data":{"success":true}}`))
	}))
	defer server.Close()
	if err := NewClient(server.URL, "qwen-test").Navigate("https://www.qianwen.com/", true); err != nil {
		t.Fatal(err)
	}
}
