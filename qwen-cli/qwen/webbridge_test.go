package qwen

import (
	"strings"
	"testing"
)

func TestSnapshotScriptUsesTargetedQwenControls(t *testing.T) {
	for _, token := range []string{"contenteditable", "role=\"textbox\"", "hasLoginControl"} {
		if !strings.Contains(SnapshotScript, token) {
			t.Fatalf("snapshot script missing %q", token)
		}
	}
	if strings.Contains(SnapshotScript, "document.body.innerText") {
		t.Fatal("snapshot must not export page body text")
	}
}

func TestNewConversationScriptSupportsQwenLabels(t *testing.T) {
	for _, label := range []string{"新建对话", "新建對話", "New chat"} {
		if !strings.Contains(NewConversationScript, label) {
			t.Fatalf("new conversation script missing %q", label)
		}
	}
}

func TestPromptSubmitAndAnswerScriptsMatchObservedQwenSurface(t *testing.T) {
	promptScript := PromptInputScript("marker\nwith quote: \"")
	for _, token := range []string{"data-slate-editor", "beforeinput", "insertText", `marker\nwith quote: \"`} {
		if !strings.Contains(promptScript, token) {
			t.Fatalf("prompt script missing %q", token)
		}
	}
	for _, token := range []string{`aria-label="发送消息"`, "send_button_not_ready", "qwenSubmitPrompt"} {
		if !strings.Contains(SubmitPromptScript, token) {
			t.Fatalf("submit script missing %q", token)
		}
	}
	for _, token := range []string{".qk-md-text", "complete", "count", "latest"} {
		if !strings.Contains(AnswerSnapshotScript, token) {
			t.Fatalf("answer script missing %q", token)
		}
	}
}
