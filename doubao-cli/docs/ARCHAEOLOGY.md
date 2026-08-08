# Doubao Web Archaeology

> Date: 2026-08-08
> Scope: first text-only CLI slice
> Account identity: intentionally not recorded

## Runtime

- Browser profile alias: `doubao-owner-primary`
- Browser profile root: repository-external
- WebBridge endpoint: `http://127.0.0.1:10086`
- WebBridge daemon: `v1.10.3`
- WebBridge extension: `1.9.13`
- Extension ID and account identity are not part of the CLI output contract.

## Read-only Preflight

The active isolated tab reported:

```json
{
  "origin": "https://www.doubao.com",
  "path": "/chat/",
  "authenticated": true,
  "prompt_available": true,
  "login_visible": false,
  "captcha_visible": false
}
```

No existing conversation was opened, listed, modified, or deleted. No Cookie,
header, storage value, profile data, or account identity was inspected.

## Initial Text Controls

### Prompt

The visible text input is:

```text
textarea[placeholder="发消息或按住空格说话..."]
```

The CLI should prefer the visible `textarea` under `#input-engine-container`
and require exactly one match.

### New conversation

The sidebar contains a visible cursor-enabled element under
`#flow_chat_sidebar` whose normalized text begins with `新对话`. The CLI must
select its smallest cursor-enabled ancestor and must not inspect any historical
conversation item.

The login redirect already landed on a blank `/chat/` page during the bounded
proof, so no existing conversation was used.

### Submit

After the prompt is filled, the send control is the rightmost visible enabled
`button` inside `#input-engine-container`. In the observed revision it was a
36-by-36 button containing one SVG. The CLI must require:

- one rightmost candidate;
- width and height of at least 32 pixels;
- `disabled == false`;
- `aria-disabled != true`;
- non-empty prompt value before click.

The control is clicked once. A missing or ambiguous control fails closed.

## Completion Boundary

Messages are visible elements with `data-message-id`.

- Outgoing messages have the `justify-end` class.
- Assistant messages are the remaining message elements.
- A descendant with `data-streaming="true"` means the message is incomplete.
- The latest assistant text must be non-empty, not streaming, and identical in
  two consecutive one-second samples.

The answer baseline is captured before filling. Completion requires the
assistant-message count to increase beyond that baseline.

## Bounded Live Proof

One blank new conversation received exactly one prompt:

```text
只回复：BOM-DOUBAO-TEXT-READY
```

Observed result:

```json
{
  "new_conversations": 1,
  "submits": 1,
  "answer_count": 1,
  "stable_samples": 2,
  "streaming": false,
  "answer": "BOM-DOUBAO-TEXT-READY"
}
```

No retry, resubmit, alternate mode, file upload, image generation, search,
history access, or account action occurred.

## First-slice Decisions

- Commands: `login-status`, `capabilities`, and `chat ask`.
- `chat ask` accepts a prompt file and create-only output/registry paths.
- Only text answer is advertised.
- Visible optional labels such as `PPT 生成`, `图像生成`, and `帮我写作` are
  discovery evidence only and are not first-slice capabilities.
- Full page URLs, conversation titles, account identity, and authentication data
  are forbidden from public CLI results.
- A submission without a durable ownership record is `ambiguous_submit` and is
  never retried automatically.
