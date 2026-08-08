package browser

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const DefaultDaemonURL = "http://127.0.0.1:10086"

type Client struct {
	baseURL string
	session string
	http    *http.Client
}

type Status struct {
	Running            bool   `json:"running"`
	ExtensionConnected bool   `json:"extension_connected"`
	ExtensionVersion   string `json:"extension_version"`
	Version            string `json:"version"`
}

func NewClient(baseURL, session string) *Client {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" {
		baseURL = DefaultDaemonURL
	}
	return &Client{
		baseURL: baseURL,
		session: session,
		http:    &http.Client{Timeout: 90 * time.Second},
	}
}

func (c *Client) Status() (*Status, error) {
	response, err := c.http.Get(c.baseURL + "/status")
	if err != nil {
		return nil, fmt.Errorf("daemon unreachable: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, fmt.Errorf("daemon status returned %s", response.Status)
	}
	var status Status
	if err := json.NewDecoder(response.Body).Decode(&status); err != nil {
		return nil, fmt.Errorf("parse daemon status: %w", err)
	}
	return &status, nil
}

func (c *Client) Call(action string, args map[string]any) (json.RawMessage, error) {
	requestBytes, err := json.Marshal(map[string]any{
		"action":  action,
		"session": c.session,
		"args":    args,
	})
	if err != nil {
		return nil, fmt.Errorf("encode daemon request: %w", err)
	}
	response, err := c.http.Post(
		c.baseURL+"/command",
		"application/json",
		bytes.NewReader(requestBytes),
	)
	if err != nil {
		return nil, fmt.Errorf("daemon command unavailable: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		body, _ := io.ReadAll(response.Body)
		return nil, fmt.Errorf(
			"daemon command %s returned %s: %s",
			action,
			response.Status,
			strings.TrimSpace(string(body)),
		)
	}
	var envelope struct {
		OK    bool            `json:"ok"`
		Data  json.RawMessage `json:"data"`
		Error *struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.NewDecoder(response.Body).Decode(&envelope); err != nil {
		return nil, fmt.Errorf("decode daemon response: %w", err)
	}
	if !envelope.OK {
		if envelope.Error != nil {
			return nil, fmt.Errorf("%s: %s", envelope.Error.Code, envelope.Error.Message)
		}
		return nil, fmt.Errorf("daemon returned ok=false")
	}
	return envelope.Data, nil
}

func (c *Client) FindTab(url string, active bool) error {
	_, err := c.Call("find_tab", map[string]any{"url": url, "active": active})
	return err
}

func (c *Client) Navigate(url string, newTab bool) error {
	_, err := c.Call("navigate", map[string]any{
		"url":         url,
		"newTab":      newTab,
		"group_title": "doubao-cli",
	})
	return err
}

func (c *Client) BringToFront() error {
	_, err := c.Call("cdp", map[string]any{
		"method": "Page.bringToFront",
		"params": map[string]any{},
	})
	return err
}

func (c *Client) Fill(selector, value string) error {
	_, err := c.Call("fill", map[string]any{"selector": selector, "value": value})
	return err
}

func (c *Client) EvaluateValue(code string, value any) error {
	raw, err := c.Call("evaluate", map[string]any{"code": code})
	if err != nil {
		return err
	}
	var wrapper struct {
		Type  string          `json:"type"`
		Value json.RawMessage `json:"value"`
	}
	if err := json.Unmarshal(raw, &wrapper); err != nil {
		return fmt.Errorf("parse evaluate wrapper: %w", err)
	}
	if len(wrapper.Value) == 0 {
		return fmt.Errorf("evaluate returned no value (type=%s)", wrapper.Type)
	}
	if err := json.Unmarshal(wrapper.Value, value); err != nil {
		return fmt.Errorf("parse evaluate value: %w", err)
	}
	return nil
}
