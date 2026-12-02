// End-to-end parity: the Studio serializer must produce .ymgl that the real
// server compiles into .bym bytes identical to tests/golden for every
// official example. Skips when the studio server is not running.
import { beforeAll, describe, expect, it } from 'vitest'
import { readFileSync, readdirSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { parseYmgl, serializeYmgl } from './ymgl'

const here = dirname(fileURLToPath(import.meta.url))
const repo = join(here, '..', '..', '..', '..')
const base = process.env.STUDIO_URL ?? 'http://127.0.0.1:8080'

let serverUp = false
beforeAll(async () => {
  try {
    const res = await fetch(base + '/api/health', { signal: AbortSignal.timeout(2000) })
    serverUp = res.ok
  } catch {
    serverUp = false
  }
  if (!serverUp) {
    if (process.env.STUDIO_E2E === '1') throw new Error(`studio server required at ${base}`)
    console.warn(`e2e: studio server offline at ${base}; skipping parity tests`)
  }
})

describe('e2e: serializer <-> compiler byte parity', () => {
  const files = readdirSync(join(repo, 'examples')).filter((f) => f.endsWith('.ymgl'))

  for (const file of files) {
    const name = file.replace(/\.ymgl$/, '')
    it(`${name}: serialize(parse(src)) compiles to the golden .bym`, async (ctx) => {
      if (!serverUp) {
        ctx.skip()
        return
      }
      const src = readFileSync(join(repo, 'examples', file), 'utf8')
      const serialized = serializeYmgl(parseYmgl(src))
      const res = await fetch(base + '/api/compile', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ ymgl: serialized }),
      })
      if (!res.ok) throw new Error(`compile failed: ${await res.text()}`)
      const payload = (await res.json()) as { bym: string }
      const golden = readFileSync(join(repo, 'tests', 'golden', `${name}.bym`))
      expect(Buffer.from(payload.bym, 'base64').equals(golden)).toBe(true)
    })
  }
})
