package doubao

type AnswerSnapshot struct {
	Count     int    `json:"count"`
	Latest    string `json:"latest"`
	Streaming bool   `json:"streaming"`
}

type SubmitResult struct {
	OK    bool   `json:"ok"`
	Error string `json:"error"`
}

const SnapshotScript = `
(() => {
  const visible=e=>!!(e&&(e.offsetWidth||e.offsetHeight||e.getClientRects().length));
  const clean=s=>(s||'').replace(/\s+/g,' ').trim();
  const prompt=[...document.querySelectorAll('#input-engine-container textarea,#input-engine-container [contenteditable="true"]')].find(visible);
  const controls=[...document.querySelectorAll('button,a,[role="button"]')].filter(visible);
  const hasLoginControl=controls.some(e=>/^(登录|立即登录|扫码登录)$/.test(clean(e.innerText||e.textContent)));
  const hasCaptcha=!![...document.querySelectorAll('iframe,[class*="captcha"],[id*="captcha"]')].find(visible);
  return {href:location.href,title:document.title,hasPromptInput:!!prompt,hasLoginControl,hasCaptcha};
})()
`

const AnswerSnapshotScript = `
(() => {
  const visible=e=>!!(e&&(e.offsetWidth||e.offsetHeight||e.getClientRects().length));
  const clean=s=>(s||'').replace(/\s+/g,' ').trim();
  const messages=[...document.querySelectorAll('[data-message-id]')].filter(visible);
  const answers=messages.filter(e=>!e.classList.contains('justify-end'));
  const latestNode=answers[answers.length-1];
  return {count:answers.length,latest:clean(latestNode?.innerText||latestNode?.textContent),streaming:!!latestNode?.querySelector('[data-streaming="true"]')};
})()
`

const NewConversationScript = `
(() => {
  const visible=e=>!!(e&&(e.offsetWidth||e.offsetHeight||e.getClientRects().length));
  const clean=s=>(s||'').replace(/\s+/g,' ').trim();
  const candidates=[...document.querySelectorAll('#flow_chat_sidebar button,#flow_chat_sidebar [role="button"],#flow_chat_sidebar a,#flow_chat_sidebar div')]
    .filter(e=>visible(e)&&/^(?:新对话|新對話)(?:\s|$)/.test(clean(e.innerText||e.textContent)))
    .sort((a,b)=>(a.getBoundingClientRect().width*a.getBoundingClientRect().height)-(b.getBoundingClientRect().width*b.getBoundingClientRect().height));
  const target=candidates[0];
  if(!target) return {ok:false,error:'new_chat_control_missing'};
  target.click();
  return {ok:true};
})()
`

const SubmitPromptScript = `
(() => {
  function doubaoSubmitPrompt() {
    const root=document.querySelector('#input-engine-container');
    const textarea=root?.querySelector('textarea,[contenteditable="true"]');
    if(!root||!textarea) return {ok:false,error:'prompt_input_missing'};
    const tr=textarea.getBoundingClientRect();
    const candidates=[...root.querySelectorAll('button,[role="button"]')]
      .map(e=>({e,r:e.getBoundingClientRect()}))
      .filter(x=>x.r.width>=24&&x.r.height>=24&&x.r.x>tr.x+tr.width*0.65)
      .sort((a,b)=>b.r.x-a.r.x);
    const target=candidates[0]?.e;
    if(!target) return {ok:false,error:'send_button_missing'};
    const disabled=!!target.disabled||target.getAttribute('aria-disabled')==='true'||/disabled|loading/i.test(String(target.className||''));
    if(disabled) return {ok:false,error:'send_button_not_ready'};
    target.click();
    return {ok:true};
  }
  return doubaoSubmitPrompt();
})()
`
