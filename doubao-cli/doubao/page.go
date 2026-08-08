package doubao

import (
	"net/url"
	"strings"
)

const SurfaceRevision = "doubao-web-dom-v1"

type PageSnapshot struct {
	Href            string          `json:"href"`
	Title           string          `json:"title"`
	BodyText        string          `json:"bodyText"`
	HasPromptInput  bool            `json:"hasPromptInput"`
	HasLoginControl bool            `json:"hasLoginControl"`
	HasCaptcha      bool            `json:"hasCaptcha"`
	Inputs          []InputSnapshot `json:"inputs"`
}

type InputSnapshot struct {
	Tag         string `json:"tag"`
	Role        string `json:"role"`
	Type        string `json:"type"`
	Aria        string `json:"aria"`
	Placeholder string `json:"placeholder"`
	Disabled    bool   `json:"disabled"`
}

type PageState struct {
	Authenticated   bool     `json:"authenticated"`
	PromptAvailable bool     `json:"prompt_available"`
	HumanRequired   bool     `json:"human_required"`
	Capabilities    []string `json:"capabilities"`
	Origin          string   `json:"origin"`
	SurfaceRevision string   `json:"surface_revision"`
}

func AnalyzePage(snapshot PageSnapshot) PageState {
	origin := safeDoubaoOrigin(snapshot.Href)
	text := strings.ToLower(strings.Join([]string{
		snapshot.Title,
		snapshot.BodyText,
		inputText(snapshot.Inputs),
	}, " "))
	humanRequired := snapshot.HasLoginControl || snapshot.HasCaptcha || containsAny(
		text,
		"验证码",
		"人机验证",
		"captcha",
		"登录",
		"log in",
		"sign in",
	)
	promptAvailable := origin != "" && snapshot.HasPromptInput && !humanRequired
	capabilities := []string{}
	if promptAvailable {
		capabilities = append(capabilities, "chat")
	}
	return PageState{
		Authenticated:   promptAvailable,
		PromptAvailable: promptAvailable,
		HumanRequired:   humanRequired,
		Capabilities:    capabilities,
		Origin:          origin,
		SurfaceRevision: SurfaceRevision,
	}
}

func safeDoubaoOrigin(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme != "https" || parsed.Hostname() != "www.doubao.com" {
		return ""
	}
	return "https://www.doubao.com"
}

func inputText(inputs []InputSnapshot) string {
	parts := make([]string, 0, len(inputs)*3)
	for _, input := range inputs {
		parts = append(parts, input.Placeholder, input.Aria, input.Role)
	}
	return strings.Join(parts, " ")
}

func containsAny(text string, values ...string) bool {
	for _, value := range values {
		if strings.Contains(text, strings.ToLower(value)) {
			return true
		}
	}
	return false
}
