// Load deferred. The copy control owns only its shadow tree, including inside Elm.
(() => {
 const script = document.currentScript;
 const css = script?.dataset.codeCss || new URL('code-block.css', script?.src || document.baseURI).href;
 const key = 'abakuc:syntax-colours';
 const selector = '.ak-code-tools .syntax-choice input';
 function restore(block) {
  const choice = block.querySelector(selector);
  if (!choice) return;
  try { choice.checked = sessionStorage.getItem(key) !== 'off'; } catch {}
 }
 class CodeBlock extends HTMLElement {
  connectedCallback() { restore(this); }
 }
 document.addEventListener('change', event => {
  const input = event.target;
  if (!input.matches?.('ak-code-block ' + selector)) return;
  try { sessionStorage.setItem(key, input.checked ? 'on' : 'off'); } catch {}
  for (const peer of document.querySelectorAll('ak-code-block ' + selector)) peer.checked = input.checked;
 });
 document.addEventListener('htmx:historyRestore', () => document.querySelectorAll('ak-code-block').forEach(restore));
 customElements.define('ak-code-block', CodeBlock);
 const icon='<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"><rect x="8" y="8" width="12" height="13" rx="2"/><path d="M16 8V3H3v13h5"/></svg>';
 class CodeCopy extends HTMLElement {
  static get observedAttributes(){return ['data-copy-output']}
  attributeChangedCallback(){
   const button=this.shadowRoot.querySelector('button');
   button.title=this.hasAttribute('data-copy-output')?'Copy output':'Copy code';
   button.setAttribute('aria-label',button.title);
   this.shadowRoot.querySelector('[role=status]').textContent='';
  }
  constructor() {
   super();
   const shadow=this.attachShadow({mode:'open'});
   const link=document.createElement("link");link.rel="stylesheet";link.href=css;
   shadow.innerHTML='<div class="ak-copy-tools"><span role="status"></span><button type="button" class="code-copy" title="Copy code" aria-label="Copy code">'+icon+'</button></div>';
   shadow.prepend(link);
   const button=shadow.querySelector('button'),status=shadow.querySelector('[role=status]');
   button.addEventListener('click',async()=>{
    const box=this.closest('.code-box');
    const pre=box?.querySelector('pre');
    const target=this.hasAttribute('data-copy-output')?box?.querySelector('.ak-result samp'):(pre?.querySelector('code')||pre);
    if(!target)return;
    button.disabled=true;status.textContent='';
    try {await navigator.clipboard.writeText(target.textContent);status.textContent='Copied';}
    catch {status.textContent='Unable to copy. Select the text and copy manually.';}
    finally {button.disabled=false;}
   });
  }
 }
 customElements.define('code-copy',CodeCopy);
})();
