;(async () => {
  const grid = document.querySelector('#asset-grid')
  const count = document.querySelector('#asset-count')
  const query = document.querySelector('#asset-query')
  const group = document.querySelector('#asset-group')
  const base = '/assets/components/src/visuals/'
  const response = await fetch(base + 'index.json')
  if (!response.ok) throw Error('Unable to load visual assets')
  const {assets} = await response.json()
  for (const name of new Set(assets.map(asset => asset.group))) group.add(new Option(name, name))
  const more = document.querySelector('#asset-more')

  function card(asset) {
    const url = base + asset.file
    const path = 'visuals/' + asset.file
    const item = document.createElement('article')
    item.dataset.group = asset.group
    const preview = document.createElement('div')
    const image = new Image(asset.width, asset.height)
    image.loading = 'lazy'
    image.src = url
    image.alt = ''
    if (asset.group === 'Banners') image.className = 'ak-banner'
    preview.append(image)
    const name = document.createElement('h3')
    name.textContent = asset.label
    const info = document.createElement('small')
    info.textContent = asset.file.endsWith('.svg') ? 'SVG · scalable' : 'WebP · ' + asset.width + ' × ' + asset.height
    const actions = document.createElement('div')
    const download = document.createElement('a')
    download.href = url
    download.download = asset.file
    download.textContent = 'Download'
    download.setAttribute('aria-label', 'Download ' + asset.label)
    const copy = document.createElement('button')
    copy.type = 'button'
    copy.textContent = 'Copy path'
    copy.title = path
    copy.setAttribute('aria-label', 'Copy path for ' + asset.label)
    copy.onclick = async () => {
      const feedback = document.createElement('small')
      feedback.setAttribute('role', 'status')
      item.querySelector('[role=status]')?.remove()
      item.append(feedback)
      try {
        await navigator.clipboard.writeText(path)
        feedback.textContent = 'Copied ' + path
      } catch {
        feedback.textContent = 'Select and copy this path — ' + path
      }
    }
    actions.append(download, copy)
    item.append(preview, name, info, actions)
    return item
  }
  function render(expand = false) {
    const term = query.value.trim().toLowerCase()
    const matches = assets.filter(a => (!group.value || group.value === a.group) &&
      [a.file, a.group, a.label].some(value => value.toLowerCase().includes(term)))
    const limit = !group.value && !term && expand !== true ? 6 : matches.length
    more.hidden = matches.length <= limit
    count.textContent = matches.length ? 'Showing ' + Math.min(limit, matches.length) + ' of ' + assets.length + ' assets' : 'No results. Try another name or collection.'
    grid.replaceChildren(...matches.slice(0, limit).map(card))
  }
  group.onchange = render
  query.oninput = render
  more.onclick = () => render(true)
  render()
})().catch(() => {
  document.querySelector('#asset-count').textContent = 'The visual library could not load. Reload the page to retry.'
})
