document.querySelector('#theme').onclick=()=>{document.documentElement.dataset.theme=document.documentElement.dataset.theme==='light'?'dark':'light'};
document.querySelector('#fallback').onclick=()=>{document.documentElement.toggleAttribute('data-fallback')};
document.fonts.ready.then(()=>{document.querySelector('#diagnostics').textContent=JSON.stringify({release:'v1.8',interface:getComputedStyle(document.body).fontFamily,status:document.fonts.status,assets:performance.getEntriesByType('resource').filter(e=>e.name.includes('.woff2')).map(e=>({url:e.name,bytes:e.encodedBodySize,duration_ms:e.duration}))},null,2)});

const weight=document.querySelector("#weight");weight.oninput=()=>{document.querySelector("#weight-sample").style.fontWeight=weight.value;document.querySelector("#weight-value").value=weight.value};
