package cmd

import (
	"fmt"
	"io"
	"os"
	"time"

	"github.com/spf13/cobra"

	"qwen-cli/browser"
	"qwen-cli/output"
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
	root.AddCommand(a.loginStatusCommand(), a.capabilitiesCommand())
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
	if err := client.FindTab("https://www.qianwen.com/", true); err != nil {
		return qwen.PageState{}, &commandError{code: "qwen_page_unavailable", message: "Open Qwen in the isolated Chrome profile, then retry."}
	}
	var snapshot qwen.PageSnapshot
	if err := client.EvaluateValue(qwen.SnapshotScript, &snapshot); err != nil {
		return qwen.PageState{}, &commandError{code: "qwen_page_unavailable", message: err.Error()}
	}
	return qwen.AnalyzePage(snapshot), nil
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
