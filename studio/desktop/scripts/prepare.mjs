import { copyFileSync, chmodSync, mkdirSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { spawnSync } from 'node:child_process'

const desktop = dirname(dirname(fileURLToPath(import.meta.url)))
const root = join(desktop, '..', '..')
const host = spawnSync('rustc', ['--print', 'host-tuple'], { encoding: 'utf8' }).stdout.trim()
const target = process.env.TAURI_ENV_TARGET_TRIPLE || host
if (!target) throw new Error('Unable to determine the Rust target triple')
if (target !== host) {
  throw new Error(`Cross-compiling desktop sidecars is not supported: build on ${target} (host is ${host})`)
}

// Reuse the canonical Studio build: C++ tools, WASM, Vue and Go server.
const result = spawnSync(join(root, 'scripts', 'studio.sh'), ['--no-run'], {
  cwd: root,
  stdio: 'inherit',
  env: process.env,
})
if (result.error) throw result.error
if (result.status !== 0) process.exit(result.status ?? 1)

const suffix = process.platform === 'win32' ? '.exe' : ''
const output = join(desktop, 'src-tauri', 'binaries')
mkdirSync(output, { recursive: true })
for (const name of ['studio', 'bymplay']) {
  const destination = join(output, `${name}-${target}${suffix}`)
  copyFileSync(join(root, 'build', `${name}${suffix}`), destination)
  if (process.platform !== 'win32') chmodSync(destination, 0o755)
}
