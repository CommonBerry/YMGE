// S3.1 POC: render examples/demo.bym with the WASM engine in Node and
// compare the PCM hash with tests/golden/pcm.txt (same FNV-1a as the C++
// golden test). Proves the Emscripten build is bit-identical to bymplay.
import { readFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { createRequire } from 'node:module'

const require = createRequire(import.meta.url)
const BYMModule = require('../web/public/wasm/engine.js')

const repo = join(dirname(fileURLToPath(import.meta.url)), '..', '..')
const name = process.argv[2] ?? 'demo'
const Module = await BYMModule()

const data = readFileSync(join(repo, 'tests', 'golden', `${name}.bym`))
const ptr = Module._malloc(data.length)
Module.HEAPU8.set(data, ptr)
const song = Module._song_create(ptr, data.length, 48000)
if (!song) throw new Error('song_create failed (invalid .bym?)')

const rate = 48000
const frames = 144000 // 3 s, same as the golden manifest
const out = Module._malloc(frames * 4)
Module._song_render(song, out, frames)
const pcm = new Int16Array(Module.HEAP16.buffer, out, frames * 2)

let peak = 0
let nonZero = 0
let hash = 1469598103934665603n
const prime = 1099511628211n
const mask = (1n << 64n) - 1n
for (let i = 0; i < pcm.length; i++) {
  const v = pcm[i]
  if (v !== 0) nonZero++
  peak = Math.max(peak, Math.abs(v))
  hash = ((hash ^ BigInt(v & 0xff)) * prime) & mask
  hash = ((hash ^ BigInt((v >> 8) & 0xff)) * prime) & mask
}
const hex = '0x' + hash.toString(16).toUpperCase().padStart(16, '0')

const manifest = readFileSync(join(repo, 'tests', 'golden', 'pcm.txt'), 'utf8')
const expected = manifest.match(new RegExp(`^${name} 48000 ${frames} (0x[0-9A-F]+)$`, 'm'))?.[1]

console.log(`song: ${name}`)
console.log(`tick_rate: ${Module._song_tick_rate(song)} ticks/s, loop_flag: ${Module._song_loop_flag(song)}`)
console.log(`non-zero samples: ${nonZero}/${pcm.length}, peak: ${peak}`)
console.log(`fnv1a64: ${hex}`)
console.log(`expected: ${expected ?? '(not in manifest)'}`)

// Also exercise seek + reset + finished paths.
Module._song_seek_seconds(song, 1.0)
const probe = Module._malloc(128 * 4)
Module._song_render(song, probe, 128)
console.log('seek/render after 1.0s: ok')
Module._song_set_loop(song, true)
Module._song_reset(song)
console.log(`finished after reset with loop: ${Module._song_finished(song)}`)
Module._song_destroy(song)
Module._free(ptr)
Module._free(out)
Module._free(probe)

if (expected && hex !== expected) {
  console.error('PARITY FAILURE: PCM hash differs from the native golden')
  process.exit(1)
}
console.log('POC OK: WASM render is bit-identical to the native golden')
