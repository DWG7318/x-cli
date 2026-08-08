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

## Pending Authenticated Archaeology

- Freeze assistant-message selectors after owner login.
- Verify one CLI-owned new conversation with one marker prompt.
- Freeze completion detection using two stable non-empty samples after loading ends.
