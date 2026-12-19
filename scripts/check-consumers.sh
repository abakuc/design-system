#!/usr/bin/env bash
# Run on a clean build. Compile the public consumer against the actual candidate.
set -euo pipefail
root=$(pwd)
consumer=$(realpath "${1:?pinned Latinum checkout required}")/comparison
scratch=$(mktemp -d)
trap 'rm -rf "$scratch"' EXIT
cp -r "$consumer/ui" "$consumer/elm.json" "$scratch"
mkdir -p "$scratch/vendor/design-system"
cp -R dist/. "$scratch/vendor/design-system/"
(cd "$scratch/vendor/design-system"; sha256sum --check --quiet checksums.sha256)
(cd "$scratch"; "$root/node_modules/.bin/elm" make ui/Workspace.elm --optimize --output=workspace.js)
# Keep the exact font distribution contract available to static consumers.
node --input-type=module <<'NODE'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import vm from 'node:vm'
const read = path => readFileSync('dist/'+path, 'utf8')
const { files } = JSON.parse(read('manifest.json'))
const fonts = Object.keys(files).filter(f=>f.startsWith('fonts/'))
assert.equal(fonts.length, 8)
const css = read('abakuc.css')
for (const name of fonts) {
  assert.match(name, /^fonts\/[A-Za-z-]+\.[a-f0-9]{64}\.woff2$/)
  assert.ok(css.includes('./'+name))
}
for (const name of ['licences/ABAKUC.txt','licences/OFL.txt','fonts.lock.json','components/src/surface.css','components/src/grid.css'])
  assert.ok(read(name).trim())
const window = {}
vm.runInNewContext(read('components/src/ui.js'), {window})
const ui = window.AbakucUI
for (const name of ['ticket','drawer','islands','filterOptions','canConfirm','digits'])
  assert.equal(typeof ui[name], 'function', name)
assert.equal(ui.digits('9007199254740993.0000001', 7), '90071992547409930000001')
assert.equal(ui.digits('0.00000001', 7), null)
assert.equal(ui.canConfirm(true, false, true), false)
NODE
