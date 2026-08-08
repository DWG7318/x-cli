package qwen

import "net/url"

const SurfaceRevision = "qwen-web-dom-v1"

type PageSnapshot struct {
	Href            string `json:"href"`
	HasPromptInput  bool   `json:"hasPromptInput"`
	HasLoginControl bool   `json:"hasLoginControl"`
	HasCaptcha      bool   `json:"hasCaptcha"`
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
	origin := safeOrigin(snapshot.Href)
	humanRequired := snapshot.HasLoginControl || snapshot.HasCaptcha
	ready := origin != "" && snapshot.HasPromptInput && !humanRequired
	capabilities := []string{}
	if ready {
		capabilities = append(capabilities, "chat")
	}
	return PageState{
		Authenticated:   ready,
		PromptAvailable: ready,
		HumanRequired:   humanRequired,
		Capabilities:    capabilities,
		Origin:          origin,
		SurfaceRevision: SurfaceRevision,
	}
}

func safeOrigin(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme != "https" || parsed.Hostname() != "www.qianwen.com" {
		return ""
	}
	return "https://www.qianwen.com"
}
