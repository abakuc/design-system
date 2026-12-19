document.querySelector('#theme').onclick=()=>{document.documentElement.dataset.theme=document.documentElement.dataset.theme==='light'?'dark':'light'};
document.querySelector('#fallback').onclick=()=>{document.documentElement.toggleAttribute('data-fallback')};
document.fonts.ready.then(()=>{document.querySelector('#diagnostics').textContent=JSON.stringify({release:'v1.8',interface:getComputedStyle(document.body).fontFamily,status:document.fonts.status,assets:performance.getEntriesByType('resource').filter(e=>e.name.includes('.woff2')).map(e=>({url:e.name,bytes:e.encodedBodySize,duration_ms:e.duration}))},null,2)});

const weight=document.querySelector("#weight");weight.oninput=()=>{document.querySelector("#weight-sample").style.fontWeight=weight.value;document.querySelector("#weight-value").value=weight.value};

const byId = id => document.getElementById(id)
const dialog = document.querySelector('dialog')
const sync = AbakucUI.drawer(dialog,byId('wide'),byId('full'),byId('exit'),()=>dialog.close())
dialog.addEventListener('close',()=>{ byId('note').value = '' })
function openExample(ref) {
  const source = Array.from(document.querySelectorAll('.row-link')).find(b=>b.textContent===ref)
  byId('item').textContent = ref
  byId('description').textContent = source
    ? Array.from(source.closest('tr').cells).slice(1).map(cell=>cell.textContent).join(' · ')
    : 'This is a synthetic entry. Try changing the width.'
  dialog.className = ''
  sync()
  dialog.showModal()
}
byId('sample').onclick=()=>openExample('Sample review')
const register = Elm.Catalogue.init({node:byId('example')})
register.ports.inspect.subscribe(openExample)
