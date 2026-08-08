package doubao

import (
	"strings"
	"testing"
)

func TestSnapshotScriptUsesTargetedDoubaoControls(t *testing.T) {
	for _, token := range []string{"#input-engine-container", "textarea", "hasLoginControl"} {
		if !strings.Contains(SnapshotScript, token) {
			t.Fatalf("snapshot script missing %q", token)
		}
	}
	if strings.Contains(SnapshotScript, "bodyText:document.body") {
		t.Fatal("snapshot must not export the full page body")
	}
}

func TestSubmitAndAnswerScriptsFreezeOneSubmitAndStableFields(t *testing.T) {
	for _, token := range []string{"doubaoSubmitPrompt", "#input-engine-container", "send_button_not_ready"} {
		if !strings.Contains(SubmitPromptScript, token) {
			t.Fatalf("submit script missing %q", token)
		}
	}
	for _, token := range []string{"data-message-id", "data-streaming", "count", "latest"} {
		if !strings.Contains(AnswerSnapshotScript, token) {
			t.Fatalf("answer script missing %q", token)
		}
	}
}

func TestNewConversationScriptSupportsSimplifiedAndTraditionalChinese(t *testing.T) {
	for _, label := range []string{"新对话", "新對話"} {
		if !strings.Contains(NewConversationScript, label) {
			t.Fatalf("new conversation script missing %q", label)
		}
	}
}
