const fs = require('node:fs')
const assert = require('node:assert/strict')
const vm = require('node:vm')
const window = {}
vm.runInNewContext(fs.readFileSync('components/src/ui.js','utf8'), {window})
const {canConfirm} = window.AbakucUI
const [positive, ...controls] = process.argv.slice(2)
function compare(file) {
  const {states, inputs, transitions} = JSON.parse(fs.readFileSync(file))
  assert.equal(states.length, 16)
  assert.equal(inputs.length, 8)
  assert.equal(new Set(transitions.map(t => t.state + ':' + t.event)).size, 128)
  let disagreements = 0
  for (const t of transitions) {
    const {reviewed, unchanged, valid} = inputs[t.event].values
    const decision = canConfirm(reviewed === 'yes', unchanged === 'yes', valid === 'yes')
    if (decision !== t.accepted) disagreements++
    if (t.accepted) assert.deepEqual(states[t.next], {stage:'confirmed',reviewed,unchanged,valid})
    else assert.equal(t.next, t.state)
  }
  return disagreements
}
assert.equal(compare(positive), 0)
assert.equal(controls.length, 3)
for (const control of controls) assert.equal(compare(control), 16)
