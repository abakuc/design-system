// The host supplies a cancellable action and, optionally, a synchronous view swap.
export function attachRun(block,execute,notice,swap=(slot,view)=>slot.replaceChildren(view)) {
  const tools=block.querySelector(':scope > .ak-code-tools');
  if (!tools || tools.querySelector('.ak-run') || typeof execute!=='function') throw Error('Invalid run control');
  const copy=tools.querySelector('code-copy');
  const button=document.createElement('button');
  button.type='button';
  button.className='ak-run';
  const hint=document.createElement('span');
  hint.className='ak-run-hint';
  hint.setAttribute('role','status');
  const slot=document.createElement('div');
  slot.className='ak-result';
  slot.id='ak-view-'+crypto.randomUUID();
  slot.setAttribute('aria-live','polite');
  button.setAttribute('aria-controls',slot.id);
  tools.prepend(button,hint);
  block.append(slot);
  let current;
  function show(message='',text='') {
    const view=document.createDocumentFragment();
    if (message) {
      const status=document.createElement('div');
      status.textContent=message;
      view.append(status);
    }
    if (text) {
      const output=document.createElement('samp');
      output.textContent=text;
      view.append(output);
    }
    swap(slot,view);
    slot.scrollTop=0;
    slot.tabIndex=message?0:-1;
    copy?.toggleAttribute('data-copy-output',!!text);
    button.textContent=current?'Cancel':message?'View code':'▶ Run';
    button.setAttribute('aria-label',current?'Cancel local run':message?'View code':'Run locally');
    hint.textContent=message?'':notice;
  }
  function cancel() {
    current?.abort();
    current=null;
    show();
    hint.textContent='Cancelled';
  }
  button.addEventListener('click',async()=>{
    if (current) return cancel();
    if (slot.hasChildNodes()) return show();
    const controller=new AbortController();
    current=controller;
    show('Running on this device…');
    try {
      const text=await execute(controller.signal);
      if (controller.signal.aborted) return;
      if (typeof text!=='string' || !text || text.length>8192) throw Error();
      current=null;
      show('Executed locally · Unverified',text);
    } catch (err) {
      if (controller.signal.aborted) return;
      current=null;
      show(err?.name==='TimeoutError'?'Time limit reached.':'Unable to run this example.');
    }
  });
  button.textContent='▶ Run';
  button.setAttribute('aria-label','Run locally');
  hint.textContent=notice;
  return ()=>{
    current?.abort();
    copy?.removeAttribute('data-copy-output');
    button.remove();
    hint.remove();
    slot.remove();
  };
}
