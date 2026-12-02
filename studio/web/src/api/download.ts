import { api } from './client'
import type { Project } from '../model/types'
import { serializeYmgl } from '../model/ymgl'

export function downloadBlob(blob: Blob, filename: string) {
  const url = URL.createObjectURL(blob)
  const anchor = document.createElement('a')
  anchor.href = url
  anchor.download = filename
  anchor.click()
  setTimeout(() => URL.revokeObjectURL(url), 10_000)
}

export type ExportFormat = 'ymgl' | 'ymas' | 'bym' | 'wav'

/** Exports the *current editor buffer* (no save required), using the
 * stateless compile/render endpoints. */
export async function exportProject(project: Project, format: ExportFormat, baseName: string) {
  const ymgl = serializeYmgl(project)
  switch (format) {
    case 'ymgl':
      downloadBlob(new Blob([ymgl], { type: 'text/plain' }), `${baseName}.ymgl`)
      return
    case 'ymas': {
      const { ymas } = await api.compile(ymgl)
      downloadBlob(new Blob([ymas], { type: 'text/plain' }), `${baseName}.ymas`)
      return
    }
    case 'bym': {
      const { bym } = await api.compile(ymgl)
      const bytes = Uint8Array.from(atob(bym), (c) => c.charCodeAt(0))
      downloadBlob(new Blob([bytes], { type: 'application/octet-stream' }), `${baseName}.bym`)
      return
    }
    case 'wav': {
      const blob = await api.render({ ymgl })
      downloadBlob(blob, `${baseName}.wav`)
      return
    }
  }
}
