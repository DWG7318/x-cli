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
