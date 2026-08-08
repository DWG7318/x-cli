package cmd

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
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

func TestChatAskCreatesOwnedAnswerAndCompletesRegistry(t *testing.T) {
	server, actions := fakeChatWebBridge(t)
	defer server.Close()
	temp := t.TempDir()
	promptPath := filepath.Join(temp, "prompt.txt")
	outputPath := filepath.Join(temp, "answer.txt")
	registryPath := filepath.Join(temp, "registry.json")
	if err := os.WriteFile(promptPath, []byte("BOM-DOUBAO-CLI-TEXT-001"), 0o600); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"--webbridge-url", server.URL,
		"--timeout", "5s",
		"chat", "ask",
		"--prompt-file", promptPath,
		"--output", outputPath,
		"--registry", registryPath,
		"--ownership-ref", "case-001",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, stdout=%s stderr=%s", code, stdout.String(), stderr.String())
	}
	answer, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(answer) != "stable owned answer" {
		t.Fatalf("answer = %q", answer)
	}
	registryBytes, err := os.ReadFile(registryPath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(registryBytes), "BOM-DOUBAO-CLI-TEXT-001") || strings.Contains(string(registryBytes), "stable owned answer") {
		t.Fatalf("registry leaked prompt or answer: %s", registryBytes)
	}
	var envelope struct {
		OK   bool `json:"ok"`
		Data struct {
			State         string `json:"state"`
			OwnershipRef  string `json:"ownership_ref"`
			AnswerPath    string `json:"answer_path"`
			AnswerSHA256  string `json:"answer_sha256"`
			AnswerBytes   int    `json:"answer_bytes"`
			StableSamples int    `json:"stable_samples"`
		} `json:"data"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &envelope); err != nil {
		t.Fatal(err)
	}
	if !envelope.OK || envelope.Data.State != "completed" || envelope.Data.OwnershipRef != "case-001" || envelope.Data.AnswerPath != outputPath || envelope.Data.AnswerSHA256 == "" || envelope.Data.AnswerBytes != len(answer) || envelope.Data.StableSamples != 2 {
		t.Fatalf("envelope = %#v", envelope)
	}
	want := []string{"find_tab", "evaluate", "cdp", "evaluate", "evaluate", "fill", "evaluate", "evaluate", "evaluate"}
	if !reflect.DeepEqual(*actions, want) {
		t.Fatalf("actions = %#v, want %#v", *actions, want)
	}
}

func TestChatAskRejectsKnownOwnershipBeforeBrowserCommand(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		http.Error(w, "browser must not be called", http.StatusInternalServerError)
	}))
	defer server.Close()
	temp := t.TempDir()
	promptPath := filepath.Join(temp, "prompt.txt")
	registryPath := filepath.Join(temp, "registry.json")
	if err := os.WriteFile(promptPath, []byte("private prompt"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(registryPath, []byte(`{"records":[{"ownership_ref":"known-ref","state":"prepared","prompt_sha256":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}]}`), 0o600); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"--webbridge-url", server.URL,
		"chat", "ask",
		"--prompt-file", promptPath,
		"--output", filepath.Join(temp, "answer.txt"),
		"--registry", registryPath,
		"--ownership-ref", "known-ref",
	}, &stdout, &stderr)
	if code == 0 || requests != 0 {
		t.Fatalf("code=%d requests=%d stdout=%s", code, requests, stdout.String())
	}
	if !strings.Contains(stdout.String(), "ownership_ref_exists") {
		t.Fatalf("unexpected error: %s", stdout.String())
	}
}

func fakeChatWebBridge(t *testing.T) (*httptest.Server, *[]string) {
	t.Helper()
	actions := []string{}
	answerReads := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/status" {
			_, _ = w.Write([]byte(`{"running":true,"extension_connected":true,"extension_version":"1.9.13","version":"v1.10.3"}`))
			return
		}
		if r.URL.Path != "/command" {
			http.NotFound(w, r)
			return
		}
		var request struct {
			Action string         `json:"action"`
			Args   map[string]any `json:"args"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Fatal(err)
		}
		actions = append(actions, request.Action)
		if request.Action != "evaluate" {
			writeBridgeData(w, map[string]any{"success": true})
			return
		}
		code, _ := request.Args["code"].(string)
		switch {
		case strings.Contains(code, "hasLoginControl"):
			writeBridgeData(w, map[string]any{"type": "object", "value": map[string]any{
				"href": "https://www.doubao.com/chat/owned", "hasPromptInput": true,
			}})
		case strings.Contains(code, "new_chat_control_missing"):
			writeBridgeData(w, map[string]any{"type": "object", "value": map[string]any{"ok": true}})
		case strings.Contains(code, "doubaoSubmitPrompt"):
			writeBridgeData(w, map[string]any{"type": "object", "value": map[string]any{"ok": true}})
		case strings.Contains(code, "data-message-id"):
			answerReads++
			value := map[string]any{"count": 0, "latest": "", "streaming": false}
			if answerReads >= 2 {
				value = map[string]any{"count": 1, "latest": "stable owned answer", "streaming": false}
			}
			writeBridgeData(w, map[string]any{"type": "object", "value": value})
		default:
			t.Fatalf("unexpected evaluate script: %s", code)
		}
	}))
	return server, &actions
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
