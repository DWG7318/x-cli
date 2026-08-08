package qwen

import "testing"

func TestAnalyzePageReportsAuthenticatedPrompt(t *testing.T) {
	got := AnalyzePage(PageSnapshot{
		Href:            "https://www.qianwen.com/",
		HasPromptInput:  true,
		HasLoginControl: false,
		HasCaptcha:      false,
	})
	if !got.Authenticated || !got.PromptAvailable || got.HumanRequired {
		t.Fatalf("state = %#v", got)
	}
	if got.Origin != "https://www.qianwen.com" || got.SurfaceRevision == "" {
		t.Fatalf("state = %#v", got)
	}
	if len(got.Capabilities) != 1 || got.Capabilities[0] != "chat" {
		t.Fatalf("capabilities = %#v", got.Capabilities)
	}
}

func TestAnalyzePageRejectsLoginCaptchaAndWrongOrigin(t *testing.T) {
	for _, snapshot := range []PageSnapshot{
		{Href: "https://www.qianwen.com/", HasPromptInput: true, HasLoginControl: true},
		{Href: "https://www.qianwen.com/", HasPromptInput: true, HasCaptcha: true},
		{Href: "https://example.com/", HasPromptInput: true},
	} {
		got := AnalyzePage(snapshot)
		if got.Authenticated || got.PromptAvailable {
			t.Fatalf("snapshot %#v produced %#v", snapshot, got)
		}
	}
}
