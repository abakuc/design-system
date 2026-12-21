// One broker per document. The application supplies identity and action policy.
window.AbakucUI = (() => {
  const hosts = new Map()
  let serial = 0
  function islands(module, context, dispatch) {
    const broker = window.GoHTMXElmBroker
    const name = 'Abakuc' + ++serial
    window.Elm[name] = {
      init({ node }) {
        const record = hosts.get(node)
        if (!record?.flags || record.module !== module) throw Error('Unknown island')
        const child = document.createElement('div')
        node.replaceChildren(child)
        record.app = module.init({ node: child, flags: record.flags })
        delete record.flags
        return record.app
      },
    }
    function unmountWithin(root) {
      for (const [node, record] of hosts) {
        if (!root.contains(node)) continue
        record.app.ports.command.unsubscribe(record.command)
        broker.unmount(node)
        hosts.delete(node)
      }
    }
    function mount(node, flags) {
      if (hosts.has(node)) throw Error('Already mounted')
      const scope = context()
      const record = {
        module, flags,
        command(value) {
          if (scope === context() && node.isConnected && hosts.get(node) === record)
            dispatch(value)
        },
      }
      node.classList.add('elm-island')
      node.dataset.elmModule = name
      node.dataset.islandId = 'view-' + ++serial
      hosts.set(node, record)
      broker.mount(node)
      if (!record.app) {
        hosts.delete(node)
        throw Error('View unavailable')
      }
      record.app.ports.command.subscribe(record.command)
      return record.app
    }
    return { mount, unmountWithin }
  }
  function drawer(dialog, expand, full, close, dismiss) {
    function sync() {
      const wide = dialog.classList.contains('expanded')
      expand.title = wide ? 'Collapse' : 'Expand'
      expand.setAttribute('aria-label', expand.title + ' drawer')
      expand.textContent = wide ? '⤡' : '⤢'
      full.setAttribute('aria-pressed', String(dialog.classList.contains('full')))
    }
    expand.onclick = () => {
      dialog.classList.remove('full')
      dialog.classList.toggle('expanded')
      sync()
    }
    full.onclick = () => {
      dialog.classList.toggle('full')
      sync()
    }
    close.onclick = dismiss
    dialog.oncancel = e => {
      e.preventDefault()
      dismiss()
    }
    sync()
    return sync
  }
  // Issue a new ticket on every render, including when a tab is reselected.
  const requests = new WeakMap()
  function ticket(node, context) {
    const scope = context()
    const current = () => node.isConnected && requests.get(node) === current && context() === scope
    requests.set(node, current)
    return current
  }
  // Format conversion only. The host supplies precision and enforces limits.
  function digits(value, scale) {
    if (!Number.isInteger(scale) || scale < 0 || scale > 38 ||
        typeof value !== 'string' || value.length > 78 ||
        !/^(0|[1-9][0-9]*)(\.[0-9]+)?$/.test(value)) return null
    const [whole, fraction = ''] = value.split('.')
    if (fraction.length > scale) return null
    return (whole + fraction.padEnd(scale, '0')).replace(/^0+(?=.)/, '')
  }
  function filterOptions(select, query) {
    const key = query.trim().toLowerCase()
    const matches = []
    for (const option of select.options) {
      option.hidden = ![option.value, option.label].some(s => s.toLowerCase().includes(key))
      if (!option.hidden && !option.disabled) matches.push(option)
    }
    if (!matches.includes(select.selectedOptions[0])) select.selectedIndex = -1
    if (matches.length === 1) select.selectedIndex = matches[0].index
  }
  function canConfirm(reviewed, unchanged, valid) {
    return reviewed === true && unchanged === true && valid === true
  }
  return { islands, drawer, ticket, digits, filterOptions, canConfirm }
})()

// The grid owns committed bounds. Only the open picker holds a draft.
if (typeof HTMLElement !== 'undefined' && 'showPopover' in HTMLElement.prototype && !customElements.get('ak-date-range')) {
  const day = 86400000
  const hour = 3600000
  const week = 7 * day
  // Stable wire suffixes are separate from the displayed labels.
  const choices = [
    ['Minutes', 'm', 60000, [5, 10, 15, 20, 30, 45]],
    ['Hours', 'h', hour, [1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12]],
    ['Days', 'd', day, [1, 2, 3, 4, 5, 6]],
    ['Weeks', 'w', week, [1, 2, 3, 4]]
  ]
  const iso = ms => new Date(ms).toISOString().slice(0, 10)
  const monthTitle = new Intl.DateTimeFormat('en-GB', { month: 'short', year: 'numeric', timeZone: 'UTC' })
  const formatDay = new Intl.DateTimeFormat('en-GB', { day: 'numeric', month: 'short', year: 'numeric', timeZone: 'UTC' })
  const shift = (month, count) => {
    const date = new Date(month)
    return date.setUTCMonth(date.getUTCMonth() + count, 1)
  }
  function button(label, action) {
    const el = document.createElement('button')
    el.type = 'button'
    el.textContent = label
    el.onclick = action
    return el
  }

  customElements.define('ak-date-range', class extends HTMLElement {
    static observedAttributes = ['from', 'until', 'instant', 'today', 'period']

    connectedCallback() {
      this.setAttribute('role', 'group')
      this.setAttribute('aria-label', 'Date range')
      this.innerHTML = `<div class="range-presets date-presets"></div>
        <span class="range-summary" aria-live="polite"></span>
        <div class="range-panel date-popover" popover role="dialog" aria-label="Custom date range">
          <div class="range-modes"></div>
          <div class="range-absolute">
            <div class="range-navigation"></div>
            <div class="range-months"></div>
            <div class="range-footer"><span aria-live="polite"></span></div>
          </div>
          <div class="range-relative" hidden></div>
        </div>`
      this.panel = this.querySelector('.range-panel')
      this.custom = button('Custom', null)
      this.custom.popoverTargetElement = this.panel
      this.custom.setAttribute('aria-haspopup', 'dialog')
      this.querySelector('.range-modes').append(
        button('Absolute', () => this.mode(false)), button('Relative', () => this.mode(true)))
      const prev = button('‹', () => this.calendar(shift(this.month, -1)))
      const next = button('›', () => this.calendar(shift(this.month, 1)))
      prev.setAttribute('aria-label', 'Previous month')
      next.setAttribute('aria-label', 'Next month')
      this.querySelector('.range-navigation').append(prev, next)
      this.apply = button('Apply range', () => this.commit(this.start, this.end))
      this.querySelector('.range-footer').append(this.apply, button('Clear', () => this.commit('', '')))
      this.querySelector('.range-months').onkeydown = event => {
        const delta = { ArrowLeft: -1, ArrowRight: 1, ArrowUp: -7, ArrowDown: 7 }[event.key]
        if (!delta || !event.target.dataset.date) return
        event.preventDefault()
        const target = Date.parse(event.target.dataset.date) + delta * day
        const selector = '[data-date="' + iso(target) + '"]'
        if (!this.panel.querySelector(selector)?.offsetWidth) {
          this.calendar(shift(target, 0))
        }
        this.panel.querySelector(selector).focus()
      }
      this.panel.onbeforetoggle = event => {
        if (event.newState === 'open') {
          this.start = this.from.length === 10 ? this.from : ''
          this.end = this.start && this.until >= this.start ? this.until : ''
          this.calendar(shift(Date.parse(this.start || this.today), 0))
          this.mode(this.relative)
        }
      }
      this.panel.ontoggle = () => {
        if (this.panel.matches(':popover-open')) {
          this.position()
          this.querySelector('.range-modes [aria-pressed=true]').focus({ preventScroll: true })
        }
      }
      this.resize = new ResizeObserver(this.position)
      this.resize.observe(this.panel)
      window.addEventListener('resize', this.position)
      window.addEventListener('scroll', this.position, true)
      this.sync()
    }

    disconnectedCallback() {
      this.resize.disconnect()
      window.removeEventListener('resize', this.position)
      window.removeEventListener('scroll', this.position, true)
    }

    position = () => {
      if (!this.panel.matches(':popover-open')) return
      const box = this.custom.getBoundingClientRect()
      const { offsetWidth: width, offsetHeight: height } = this.panel
      const above = box.top - height - 8
      const below = box.bottom + 8
      const top = below + height <= innerHeight - 8 || above < 8 ? below : above
      this.panel.style.left = Math.max(8, Math.min(box.right - width, document.documentElement.clientWidth - width - 8)) + 'px'
      this.panel.style.top = Math.max(8, Math.min(top, innerHeight - height - 8)) + 'px'
    }

    attributeChangedCallback() {
      if (this.isConnected && this.panel) this.sync()
    }

    bounds(duration) {
      if (!duration) return ['', '']
      if (this.instant) return [new Date(Date.parse(this.instant) - duration).toISOString(), this.instant]
      return [iso(Date.parse(this.today) - duration + day), this.today]
    }

    // Server forms retain the rolling period. Snapshot grids consume the fixed bounds.
    commit(from, until, period = '') {
      if (this.panel.matches(':popover-open')) {
        this.panel.hidePopover()
        this.custom.focus({ preventScroll: true })
      }
      this.dispatchEvent(new CustomEvent('rangechange', { detail: { from, until, period } }))
    }

    sync() {
      this.today = this.getAttribute('today')
      this.instant = this.getAttribute('instant')
      this.from = this.getAttribute('from') || ''
      this.until = this.getAttribute('until') || ''
      if (!Number.isFinite(Date.parse(this.today)) || (this.instant && !Number.isFinite(Date.parse(this.instant)))) {
        this.hidden = true
        return
      }
      this.hidden = false
      const rolling = this.hasAttribute('period')
      const period = this.getAttribute('period')
      this.custom.setAttribute('aria-label', rolling ? 'Custom ▾' : 'Custom')
      const presets = this.querySelector('.range-presets')
      const relative = this.querySelector('.range-relative')
      const matches = (duration, code) => {
        if (rolling) return !this.from && !this.until && period === code
        const [from, until] = this.bounds(duration)
        return from === this.from && until === this.until
      }
      const options = this.instant
        ? [['1h', hour], ['3h', 3 * hour], ['12h', 12 * hour], ['1d', day], ['1w', week]]
        : [['1d', day], ['1w', week], ['30d', 30 * day]]
      const quick = options.map(([code, ms]) => ({ label: code, code, ms }))
      quick.push({ label: 'All', code: '', ms: 0 })
      const build = presets.lastElementChild !== this.custom || this.timed !== !!this.instant
      this.timed = !!this.instant
      if (build) {
        presets.replaceChildren(...quick.map(({label, ms, code}) =>
          button(label, () => this.commit(...this.bounds(ms), code))), this.custom)
        relative.replaceChildren()
      }
      quick.forEach(({ms, code}, index) => presets.children[index].setAttribute('aria-pressed', matches(ms, code)))
      this.custom.setAttribute('aria-pressed', !quick.some(({ms, code}) => matches(ms, code)))
      this.relative = false
      let summary = period ? 'Last ' + period : 'All time'
      if (this.from || this.until) {
        const show = value => {
          if (!Number.isFinite(Date.parse(value))) return '…'
          return formatDay.format(Date.parse(value)) + (value.length > 10 ? ' ' + value.slice(11, 16) : '')
        }
        summary = show(this.from) + ' – ' + show(this.until)
      }
      for (const [unit, suffix, duration, values] of choices) {
        if (!this.instant && duration < day) continue
        const code = n => n + suffix
        if (build) {
          const row = document.createElement('div')
          const heading = document.createElement('strong')
          heading.textContent = unit
          row.append(heading)
          for (const n of values) {
            const ms = duration * n
            const item = button(n, () => this.commit(...this.bounds(ms), code(n)))
            item.dataset.duration = ms
            row.append(item)
          }
          relative.append(row)
        }
        for (const n of values) {
          const ms = duration * n
          const item = relative.querySelector(`[data-duration="${ms}"]`)
          const label = n + ' ' + (n === 1 ? unit.slice(0, -1) : unit).toLowerCase()
          item.setAttribute('aria-label', rolling ? 'Last ' + label : label)
          item.setAttribute('aria-pressed', matches(ms, code(n)))
          if (matches(ms, code(n))) {
            summary = 'Last ' + label
            this.relative = true
          }
        }
      }
      if (!this.instant && matches(30 * day, '30d')) summary = 'Last 30 days'
      this.querySelector('.range-summary').textContent = summary + ' · UTC'
    }

    mode(relative) {
      this.querySelector('.range-absolute').hidden = relative
      this.querySelector('.range-relative').hidden = !relative
      const modes = this.querySelector('.range-modes')
      modes.firstChild.setAttribute('aria-pressed', !relative)
      modes.lastChild.setAttribute('aria-pressed', relative)
    }

    calendar(month) {
      this.month = month
      const months = this.querySelector('.range-months')
      months.replaceChildren()
      for (const start of [month, shift(month, 1)]) {
        const grid = document.createElement('div')
        const title = document.createElement('strong')
        title.textContent = monthTitle.format(start)
        grid.append(title)
        for (const name of ['Mo', 'Tu', 'We', 'Th', 'Fr', 'Sa', 'Su']) {
          const label = document.createElement('span')
          label.textContent = name
          grid.append(label)
        }
        const limit = shift(start, 1)
        for (let ms = start; ms < limit; ms += day) {
          const date = iso(ms)
          const item = button(new Date(ms).getUTCDate(), () => {
            if (this.start && !this.end) {
              this.end = date < this.start ? this.start : date
              if (date < this.start) this.start = date
            } else {
              this.start = date
              this.end = ''
            }
            this.highlight()
          })
          if (ms === start) item.style.gridColumnStart = (new Date(ms).getUTCDay() + 6) % 7 + 1
          item.dataset.date = date
          item.tabIndex = -1
          item.onfocus = () => {
            const previous = months.querySelector('[tabindex="0"]')
            if (previous) previous.tabIndex = -1
            item.tabIndex = 0
          }
          item.setAttribute('aria-label', formatDay.format(ms))
          if (date === this.today) item.setAttribute('aria-current', 'date')
          grid.append(item)
        }
        months.append(grid)
      }
      const first = months.firstChild
      const initial = first.querySelector('[data-date="' + (this.start || this.today) + '"]') || first.querySelector('button')
      initial.tabIndex = 0
      this.highlight()
    }

    highlight() {
      for (const item of this.querySelectorAll('[data-date]')) {
        const date = item.dataset.date
        item.setAttribute('aria-pressed', date === this.start || date === this.end)
        item.classList.toggle('in-range', date > this.start && date < this.end)
      }
      this.apply.disabled = !(this.start && this.end)
      this.querySelector('.range-footer span').textContent = !this.start ? 'Select a date range'
        : formatDay.format(Date.parse(this.start)) + ' – ' + (this.end ? formatDay.format(Date.parse(this.end)) : '…')
    }
  })
}
