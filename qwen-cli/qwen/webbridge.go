package qwen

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
