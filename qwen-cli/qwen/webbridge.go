package qwen

import (
	"encoding/json"
	"fmt"
)

type AnswerSnapshot struct {
	Count     int    `json:"count"`
	Latest    string `json:"latest"`
	Streaming bool   `json:"streaming"`
}

type ActionResult struct {
	OK    bool   `json:"ok"`
	Error string `json:"error"`
}

const SnapshotScript = `
(() => {
  const visible=e=>{if(!e)return false;const r=e.getBoundingClientRect(),s=getComputedStyle(e);return r.width>0&&r.height>0&&s.display!=='none'&&s.visibility!=='hidden'&&s.opacity!=='0'};
  const clean=s=>(s||'').replace(/\s+/g,' ').trim();
  const prompt=[...document.querySelectorAll('[contenteditable="true"][role="textbox"],textarea')].find(visible);
  const controls=[...document.querySelectorAll('button,a,[role="button"]')].filter(visible);
  const hasLoginControl=controls.some(e=>/^(登录|登入|立即登录|立即登入|扫码登录)$/.test(clean(e.innerText||e.textContent)));
  const hasCaptcha=!![...document.querySelectorAll('iframe,[class*="captcha"],[id*="captcha"]')].find(visible);
  return {href:location.href,hasPromptInput:!!prompt,hasLoginControl,hasCaptcha};
})()
`

const NewConversationScript = `
(() => {
  const visible=e=>{const r=e.getBoundingClientRect();return r.width>0&&r.height>0};
  const clean=s=>(s||'').replace(/\s+/g,' ').trim();
  const labels=new Set(['新建对话','新建對話','New chat']);
  const candidates=[...document.querySelectorAll('button,a,[role="button"],div')]
    .filter(e=>visible(e)&&labels.has(clean(e.innerText||e.textContent)))
    .sort((a,b)=>(a.getBoundingClientRect().width*a.getBoundingClientRect().height)-(b.getBoundingClientRect().width*b.getBoundingClientRect().height));
  const target=candidates[0];
  if(!target)return {ok:false,error:'new_chat_control_missing'};
  target.click();
  return {ok:true};
})()
`

func PromptInputScript(prompt string) string {
	encoded, _ := json.Marshal(prompt)
	return fmt.Sprintf(`
(async () => {
  const visible=e=>!!(e&&(e.offsetWidth||e.offsetHeight||e.getClientRects().length));
  const input=[...document.querySelectorAll('[contenteditable="true"][role="textbox"][data-slate-editor="true"]')].find(visible);
  if(!input)return {ok:false,error:'prompt_input_missing'};
  input.focus();
  const handled=!input.dispatchEvent(new InputEvent('beforeinput',{inputType:'insertText',data:%s,bubbles:true,cancelable:true,composed:true}));
  if(!handled)return {ok:false,error:'slate_input_not_accepted'};
  for(let i=0;i<40;i++){
    const send=[...document.querySelectorAll('button[aria-label="发送消息"]')].find(visible);
    const disabled=!send||!!send.disabled||send.getAttribute('aria-disabled')==='true';
    if(!disabled)return {ok:true};
    await new Promise(r=>setTimeout(r,50));
  }
  return {ok:false,error:'send_button_not_ready'};
})()
`, encoded)
}

const SubmitPromptScript = `
(() => {
  function qwenSubmitPrompt() {
    const visible=e=>!!(e&&(e.offsetWidth||e.offsetHeight||e.getClientRects().length));
    const target=[...document.querySelectorAll('button[aria-label="发送消息"]')].find(visible);
    if(!target)return {ok:false,error:'send_button_missing'};
    const disabled=!!target.disabled||target.getAttribute('aria-disabled')==='true'||/disabled|loading|cursor-not-allowed/i.test(String(target.className||''));
    if(disabled)return {ok:false,error:'send_button_not_ready'};
    target.click();
    return {ok:true};
  }
  return qwenSubmitPrompt();
})()
`

const AnswerSnapshotScript = `
(() => {
  const visible=e=>!!(e&&(e.offsetWidth||e.offsetHeight||e.getClientRects().length));
  const clean=s=>(s||'').replace(/\s+/g,' ').trim();
  const answers=[...document.querySelectorAll('.qk-md-text')].filter(visible);
  const latestNode=answers[answers.length-1];
  return {count:answers.length,latest:clean(latestNode?.innerText||latestNode?.textContent),streaming:!!latestNode&&!latestNode.classList.contains('complete')};
})()
`
