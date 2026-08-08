package doubao

import "testing"

func TestAnalyzePageReportsAuthenticatedPrompt(t *testing.T) {
	got := AnalyzePage(PageSnapshot{
		Href:           "https://www.doubao.com/chat/38437034862689282",
		Title:          "Doubao",
		BodyText:       "新对话 发消息",
		HasPromptInput: true,
		Inputs: []InputSnapshot{
			{Tag: "TEXTAREA", Placeholder: "发消息或按住空格说话..."},
		},
	})

	if !got.Authenticated || !got.PromptAvailable || got.HumanRequired {
		t.Fatalf("state = %#v", got)
	}
	if got.Origin != "https://www.doubao.com" {
		t.Fatalf("origin = %q", got.Origin)
	}
	if got.SurfaceRevision == "" {
		t.Fatal("surface revision is empty")
	}
	if !contains(got.Capabilities, "chat") {
		t.Fatalf("capabilities = %#v", got.Capabilities)
	}
}

func TestAnalyzePageRejectsLoginAndCaptcha(t *testing.T) {
	for _, body := range []string{"登录 手机号 验证码", "请完成人机验证 captcha"} {
		got := AnalyzePage(PageSnapshot{
			Href:           "https://www.doubao.com/chat/",
			BodyText:       body,
			HasPromptInput: true,
		})
		if got.Authenticated || got.PromptAvailable || !got.HumanRequired {
			t.Fatalf("body %q produced %#v", body, got)
		}
	}
}

func TestAnalyzePageRejectsWrongOrigin(t *testing.T) {
	got := AnalyzePage(PageSnapshot{
		Href:           "https://example.com/chat/",
		HasPromptInput: true,
	})
	if got.Authenticated || got.Origin != "" {
		t.Fatalf("state = %#v", got)
	}
}

func contains(values []string, value string) bool {
	for _, got := range values {
		if got == value {
			return true
		}
	}
	return false
}
