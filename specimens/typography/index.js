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

const form = byId('transfer')
const credit = byId('credit')
const amount = byId('amount')
const currency = byId('currency')
const confirmExample = byId('confirm')
let reviewed = null
function draft() {
  const units = AbakucUI.digits(amount.value, 7)
  if (!units || units === '0' || !credit.value) return null
  return amount.value + ' ' + currency.value + ' → ' + credit.value + ' · ' + units + ' units'
}
function updateReview() {
  const value = draft()
  confirmExample.disabled = !AbakucUI.canConfirm(reviewed !== null, reviewed === value, !!value)
  return !confirmExample.disabled
}
function edit(event) {
  reviewed = null
  if (!event || event.target === currency) {
    credit.replaceChildren(...['Escrow', 'Supplier', 'Fees'].map(name => new Option(name, currency.value + '/' + name)))
    byId('find').value = ''
  }
  if (event?.target === byId('find')) AbakucUI.filterOptions(credit, event.target.value)
  const value = draft()
  amount.setAttribute('aria-invalid', String(['0', null].includes(AbakucUI.digits(amount.value, 7))))
  credit.setAttribute('aria-invalid', String(!credit.value))
  byId('result').textContent = value || (!credit.value ? 'Choose a matching account.' : 'Enter a positive amount with up to seven decimal places.')
  updateReview()
}
form.oninput = edit
form.onsubmit = event => {
  event.preventDefault()
  reviewed = draft()
  if (updateReview()) byId('result').textContent = 'Review · ' + reviewed
}
confirmExample.onclick = () => {
  if (!updateReview()) return
  byId('result').textContent = 'Confirmed locally · ' + reviewed + '. No funds moved.'
  reviewed = null
  updateReview()
}
edit()

// Both samples read the shipped surface declarations, even when the page theme changes.
const colours = {
  base: 'Background', panel: 'Panel', line: 'Divider', edge: 'Control border',
  ink: 'Primary text', muted: 'Secondary text', accent: 'Links and focus',
  gold: 'Actions and selection', 'on-gold': 'Text on gold', invalid: 'Error'
}
for (const palette of document.querySelectorAll('.palettes .ak-surface')) {
  const theme = getComputedStyle(palette)
  for (const [name, role] of Object.entries(colours)) {
    const token = '--' + name
    const hex = theme.getPropertyValue(token).trim().toUpperCase()
    const swatch = document.createElement('button')
    swatch.type = 'button'
    swatch.style.setProperty('--sample', 'var(' + token + ')')
    const label = document.createElement('strong')
    const variable = document.createElement('code')
    const value = document.createElement('code')
    label.textContent = role
    variable.textContent = token
    value.textContent = hex
    swatch.append(label, variable, value)
    swatch.onclick = async () => {
      try {
        await navigator.clipboard.writeText(hex)
        byId('colour-status').textContent = 'Copied ' + hex + ' for ' + token + '.'
      } catch {
        const selection = window.getSelection()
        selection.selectAllChildren(value)
        byId('colour-status').textContent = 'Use your copy shortcut to copy ' + hex + '.'
      }
    }
    palette.append(swatch)
  }
}
