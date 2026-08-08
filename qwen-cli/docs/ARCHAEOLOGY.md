# Qwen Web Archaeology

## Boundary

- Site: `https://www.qianwen.com/`
- Browser: isolated owner-managed Chrome profile
- Transport: Kimi WebBridge on `http://127.0.0.1:10086`
- Existing conversations opened or read: `0`
- Cookies, credentials, account identity, and private headers persisted: `0`

## Verified Read-Only Surface

- Prompt input: visible `[contenteditable="true"][role="textbox"]`
- Login state: exact visible login controls and captcha presence are returned as booleans only
- New conversation labels: `新建对话`, `新建對話`, or `New chat`
- Safe origin: exact `https://www.qianwen.com`
- Surface revision: `qwen-web-dom-v1`

## Verified Authenticated Text Surface

- Editor: Slate `[data-slate-editor="true"]`; generic DOM fill is rejected because it does not update Slate state.
- Input event: cancelable `beforeinput` with `inputType="insertText"`; submission is allowed only after Slate consumes the event and enables the send control.
- Submit control: visible `button[aria-label="发送消息"]`; one click only after `disabled=false`.
- Assistant answer: visible `.qk-md-text`; `complete` marks the non-streaming state.
- Final condition: answer count increased after a new conversation, non-empty answer, `complete`, and two identical stable samples.

## Bounded Live Proof

- New CLI-owned conversations: `2` total during archaeology and final CLI verification.
- Prompt submissions: `1` per owned conversation; no retry or continuation.
- Final CLI marker: exact `BOM-QWEN-CLI-TEXT-002`.
- Final answer SHA-256: `df4ca15620e1fb46363fa3e9619e25101cc1cfd0b5226b6b18f8abccc73664c3`.
- Stable samples: `2`.
- Existing conversations opened or read: `0`.
