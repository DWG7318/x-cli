package cmd

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"qwen-cli/browser"
	"qwen-cli/output"
	"qwen-cli/ownership"
	"qwen-cli/qwen"
)

type app struct {
	out          io.Writer
	errOut       io.Writer
	webbridgeURL string
	timeout      time.Duration
}

type commandError struct{ code, message string }

func (e *commandError) Error() string { return e.message }

func Execute(args []string, stdout, stderr io.Writer) int {
	a := &app{
		out: stdout, errOut: stderr,
		webbridgeURL: os.Getenv("KIMI_WEBBRIDGE_URL"), timeout: 5 * time.Minute,
	}
	root := a.rootCommand()
	root.SetArgs(args)
	root.SetOut(stdout)
	root.SetErr(stderr)
	if err := root.Execute(); err != nil {
		code, message := classifyError(err)
		_ = output.Error(stdout, code, message)
		return 1
	}
	return 0
}

func (a *app) rootCommand() *cobra.Command {
	root := &cobra.Command{
		Use: "qwen-cli", Short: "Drive Qwen Web through an already signed-in isolated Chrome session",
		SilenceErrors: true, SilenceUsage: true,
	}
	root.PersistentFlags().StringVar(&a.webbridgeURL, "webbridge-url", a.webbridgeURL, "Kimi WebBridge daemon URL")
	root.PersistentFlags().DurationVar(&a.timeout, "timeout", a.timeout, "maximum workflow wait")
	root.AddCommand(a.loginStatusCommand(), a.capabilitiesCommand(), a.chatCommand())
	return root
}

func (a *app) loginStatusCommand() *cobra.Command {
	return &cobra.Command{Use: "login-status", Short: "Check Qwen login state without exposing account identity", RunE: func(cmd *cobra.Command, args []string) error {
		state, err := a.readPageState()
		if err != nil {
			return err
		}
		return output.Success(a.out, pageResult(state))
	}}
}

func (a *app) capabilitiesCommand() *cobra.Command {
	return &cobra.Command{Use: "capabilities", Short: "List Qwen capabilities visible in the isolated Chrome page", RunE: func(cmd *cobra.Command, args []string) error {
		state, err := a.readPageState()
		if err != nil {
			return err
		}
		return output.Success(a.out, pageResult(state))
	}}
}

func (a *app) readPageState() (qwen.PageState, error) {
	client, err := a.readyBridgeClient()
	if err != nil {
		return qwen.PageState{}, err
	}
	return a.inspectPageState(client)
}

func (a *app) inspectPageState(client *browser.Client) (qwen.PageState, error) {
	if err := client.FindTab("https://www.qianwen.com/", true); err != nil {
		return qwen.PageState{}, &commandError{code: "qwen_page_unavailable", message: "Open Qwen in the isolated Chrome profile, then retry."}
	}
	var snapshot qwen.PageSnapshot
	if err := client.EvaluateValue(qwen.SnapshotScript, &snapshot); err != nil {
		return qwen.PageState{}, &commandError{code: "qwen_page_unavailable", message: err.Error()}
	}
	return qwen.AnalyzePage(snapshot), nil
}

type ChatResult struct {
	Browser         string   `json:"browser"`
	State           string   `json:"state"`
	OwnershipRef    string   `json:"ownership_ref"`
	AnswerPath      string   `json:"answer_path"`
	AnswerSHA256    string   `json:"answer_sha256"`
	AnswerBytes     int      `json:"answer_bytes"`
	StableSamples   int      `json:"stable_samples"`
	SurfaceRevision string   `json:"surface_revision"`
	SourceRefs      []string `json:"source_refs"`
}

func (a *app) chatCommand() *cobra.Command {
	chat := &cobra.Command{Use: "chat", Short: "Run privacy-scoped Qwen chat workflows"}
	chat.AddCommand(a.chatAskCommand())
	return chat
}

func (a *app) chatAskCommand() *cobra.Command {
	var promptPath, outputPath, registryPath, ownershipRef string
	ask := &cobra.Command{
		Use:   "ask",
		Short: "Create one new Qwen conversation and persist its stable answer",
		RunE: func(cmd *cobra.Command, args []string) error {
			result, err := a.askQwen(promptPath, outputPath, registryPath, ownershipRef)
			if err != nil {
				return err
			}
			return output.Success(a.out, result)
		},
	}
	ask.Flags().StringVar(&promptPath, "prompt-file", "", "absolute UTF-8 prompt file")
	ask.Flags().StringVar(&outputPath, "output", "", "absolute create-only answer path")
	ask.Flags().StringVar(&registryPath, "registry", "", "absolute ownership registry path")
	ask.Flags().StringVar(&ownershipRef, "ownership-ref", "", "safe caller-owned reference")
	for _, name := range []string{"prompt-file", "output", "registry", "ownership-ref"} {
		_ = ask.MarkFlagRequired(name)
	}
	return ask
}

func (a *app) askQwen(promptPath, outputPath, registryPath, ownershipRef string) (ChatResult, error) {
	for name, path := range map[string]string{"prompt-file": promptPath, "output": outputPath, "registry": registryPath} {
		if !filepath.IsAbs(path) {
			return ChatResult{}, &commandError{code: "invalid_path", message: name + " must be absolute"}
		}
	}
	if _, err := os.Stat(outputPath); err == nil {
		return ChatResult{}, &commandError{code: "output_exists", message: "output path already exists"}
	} else if !os.IsNotExist(err) {
		return ChatResult{}, &commandError{code: "output_unavailable", message: err.Error()}
	}
	promptBytes, err := os.ReadFile(promptPath)
	if err != nil {
		return ChatResult{}, &commandError{code: "prompt_unavailable", message: err.Error()}
	}
	prompt := strings.TrimSpace(string(promptBytes))
	if prompt == "" {
		return ChatResult{}, &commandError{code: "prompt_empty", message: "prompt file is empty"}
	}
	promptHash := fmt.Sprintf("%x", sha256.Sum256([]byte(prompt)))
	registry := ownership.NewRegistry(registryPath)
	if err := registry.Prepare(ownershipRef, promptHash); err != nil {
		return ChatResult{}, &commandError{code: registryErrorCode(err), message: err.Error()}
	}

	client, err := a.readyBridgeClient()
	if err != nil {
		return ChatResult{}, err
	}
	state, err := a.inspectPageState(client)
	if err != nil {
		return ChatResult{}, err
	}
	if !state.Authenticated || !state.PromptAvailable {
		return ChatResult{}, &commandError{code: "login_required", message: "Qwen login or human verification is required"}
	}
	if err := client.BringToFront(); err != nil {
		return ChatResult{}, &commandError{code: "qwen_chat_failed", message: err.Error()}
	}
	var newChat qwen.ActionResult
	if err := client.EvaluateValue(qwen.NewConversationScript, &newChat); err != nil || !newChat.OK {
		if err == nil {
			err = fmt.Errorf("%s", defaultText(newChat.Error, "new_chat_failed"))
		}
		return ChatResult{}, &commandError{code: "qwen_chat_failed", message: err.Error()}
	}
	var baseline qwen.AnswerSnapshot
	if err := client.EvaluateValue(qwen.AnswerSnapshotScript, &baseline); err != nil {
		return ChatResult{}, &commandError{code: "qwen_chat_failed", message: err.Error()}
	}
	var input qwen.ActionResult
	if err := client.EvaluateValue(qwen.PromptInputScript(prompt), &input); err != nil || !input.OK {
		if err == nil {
			err = fmt.Errorf("%s", defaultText(input.Error, "prompt_input_failed"))
		}
		return ChatResult{}, &commandError{code: "qwen_chat_failed", message: err.Error()}
	}
	var submit qwen.ActionResult
	if err := client.EvaluateValue(qwen.SubmitPromptScript, &submit); err != nil || !submit.OK {
		if err == nil {
			err = fmt.Errorf("%s", defaultText(submit.Error, "submit_failed"))
		}
		return ChatResult{}, &commandError{code: "qwen_chat_failed", message: err.Error()}
	}
	answer, stable, err := a.waitForStableAnswer(client, baseline.Count)
	if err != nil {
		return ChatResult{}, &commandError{code: "qwen_chat_failed", message: err.Error()}
	}
	answerBytes := []byte(answer)
	answerHash := fmt.Sprintf("%x", sha256.Sum256(answerBytes))
	if err := writeCreateOnly(outputPath, answerBytes); err != nil {
		return ChatResult{}, &commandError{code: "write_output_failed", message: err.Error()}
	}
	verified, err := os.ReadFile(outputPath)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(verified)) != answerHash {
		return ChatResult{}, &commandError{code: "verify_output_failed", message: "persisted answer hash mismatch"}
	}
	if err := registry.Complete(ownershipRef, answerHash, len(verified)); err != nil {
		return ChatResult{}, &commandError{code: "registry_update_failed", message: err.Error()}
	}
	return ChatResult{
		Browser: "webbridge", State: "completed", OwnershipRef: ownershipRef,
		AnswerPath: outputPath, AnswerSHA256: answerHash, AnswerBytes: len(verified),
		StableSamples: stable, SurfaceRevision: qwen.SurfaceRevision, SourceRefs: []string{},
	}, nil
}

func (a *app) waitForStableAnswer(client *browser.Client, baselineCount int) (string, int, error) {
	deadline := time.Now().Add(a.timeout)
	previous := ""
	stable := 0
	for time.Now().Before(deadline) {
		var current qwen.AnswerSnapshot
		if err := client.EvaluateValue(qwen.AnswerSnapshotScript, &current); err != nil {
			return "", 0, err
		}
		answer := strings.TrimSpace(current.Latest)
		if current.Count > baselineCount && answer != "" && !current.Streaming {
			if answer == previous {
				stable++
			} else {
				previous, stable = answer, 1
			}
			if stable >= 2 {
				return answer, stable, nil
			}
		} else {
			previous, stable = "", 0
		}
		time.Sleep(time.Second)
	}
	return "", 0, fmt.Errorf("timed out waiting for a stable Qwen answer")
}

func writeCreateOnly(path string, bytes []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	if _, err := file.Write(bytes); err != nil {
		_ = file.Close()
		return err
	}
	return file.Close()
}

func registryErrorCode(err error) string {
	if strings.Contains(err.Error(), "ownership_ref_exists") {
		return "ownership_ref_exists"
	}
	return "registry_prepare_failed"
}

func defaultText(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

func (a *app) readyBridgeClient() (*browser.Client, error) {
	client := browser.NewClient(a.webbridgeURL, fmt.Sprintf("qwen-cli-%d", time.Now().UnixNano()))
	status, err := client.Status()
	if err != nil {
		return nil, &commandError{code: "daemon_unreachable", message: err.Error()}
	}
	if !status.Running {
		return nil, &commandError{code: "daemon_not_running", message: "Kimi WebBridge daemon is not running."}
	}
	if !status.ExtensionConnected {
		return nil, &commandError{code: "extension_not_connected", message: "Kimi WebBridge extension is not connected. Open the isolated Chrome profile and reconnect the extension."}
	}
	return client, nil
}

func pageResult(state qwen.PageState) map[string]any {
	return map[string]any{
		"browser": "webbridge", "authenticated": state.Authenticated,
		"prompt_available": state.PromptAvailable, "human_required": state.HumanRequired,
		"capabilities": state.Capabilities, "origin": state.Origin,
		"surface_revision": state.SurfaceRevision,
	}
}

func classifyError(err error) (string, string) {
	if typed, ok := err.(*commandError); ok {
		return typed.code, typed.message
	}
	return "command_failed", err.Error()
}
