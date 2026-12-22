// Executed against the actual Nuxt build tree, including build-time packages.
// Inventory missing optional packages separately from installed packages.
import {existsSync, lstatSync, mkdirSync, readFileSync, readdirSync, realpathSync, writeFileSync} from 'node:fs'
import {resolve, sep} from 'node:path'

const root = realpathSync('node_modules') + sep
const lock = JSON.parse(readFileSync('package-lock.json'))
const inventory = []
const notices = []
const client = []
const modules = JSON.parse(readFileSync('/tmp/rgs-client-modules.json'))
const packages = new Set()
for (const id of modules) {
  const name = id.split('node_modules/').at(-1)
  const parts = name.split('/')
  if (name.startsWith('.')) continue
  const path = id.slice(0, id.lastIndexOf('node_modules/') + 'node_modules/'.length) +
    parts.slice(0, name.startsWith('@') ? 2 : 1).join('/')
  if (!lock.packages[path]) throw Error('Unidentified client dependency ' + path)
  packages.add(path)
}
if (!packages.size) throw Error('No client modules identified')
for (const [path, entry] of Object.entries(lock.packages)) {
  if (!path) continue
  if (!path.startsWith('node_modules/') || path.includes('..') || entry.link) throw Error('Unexpected package path')
  const dir = resolve(path)
  if (!existsSync(dir)) {
    if (packages.has(path)) throw Error('Missing client dependency ' + path)
    continue
  }
  if (!realpathSync(dir).startsWith(root)) throw Error('Package outside build tree')
  const pkg = JSON.parse(readFileSync(resolve(dir, 'package.json')))
  if (pkg.version !== entry.version) throw Error('Dependency version mismatch for ' + path)
  const files = readdirSync(dir).filter(name =>
    /^(licen[cs]es?|copying|notice|patents|copyright|third[-_]party[-_]notices)([._-].*)?$/i.test(name)
    && lstatSync(resolve(dir, name)).isFile()).sort()
  const inClient = packages.has(path)
  if (inClient && !files.some(f => /^(licen[cs]e|copying)/i.test(f))) {
    throw Error('Review missing client license for ' + path)
  }
  inventory.push({name: pkg.name, version: pkg.version, license: entry.license, path, inClient, files})
  for (const name of files) {
    const text = ('=== ' + pkg.name + '@' + pkg.version + ' / ' + name + ' ===\n\n' + readFileSync(resolve(dir,name),'utf8'))
    notices.push(text)
    if (inClient) client.push(text)
  }
}
if (!inventory.length || !notices.length) throw Error('Empty dependency inventory')
mkdirSync('/legal', {recursive:true})
writeFileSync('/legal/npm-inventory.json', JSON.stringify(inventory,null,2)+'\n')
writeFileSync('/legal/npm-notices.txt', notices.join('\n\n')+'\n')
writeFileSync('/legal/client-notices.txt', client.join('\n\n')+'\n')
