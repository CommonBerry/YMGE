// Typed client for the YMGE Studio Go server.
// All compile/render endpoints are stateless: they receive .ymgl text (or
// base64 .bym), so unsaved edits can be previewed and exported.

export interface ApiError {
  line: number
  col: number
  code: string
  message: string
}

export interface CompileResponse {
  ymas: string
  bym: string // base64
}

export interface FmOperator {
  dt: number
  mul: number
  tl: number
  ar: number
  d1r: number
  d2r: number
  sl: number
  rr: number
  ssg: number
}

export interface FmPreset {
  algo: number
  fb: number
  pan: number
  ams: number
  pms: number
  ops: [FmOperator, FmOperator, FmOperator, FmOperator]
}

export interface StyleInfo {
  name: string
  preset: FmPreset
}

export interface PresetsResponse {
  styles: StyleInfo[]
  ranges: Record<string, number>
}

export interface ProjectSummary {
  name: string
  updated_at: string
  size: number
}

export interface Project {
  name: string
  ymgl: string
  ui?: Record<string, unknown>
}

export interface HealthResponse {
  ok: boolean
  version: string
  bymbench: string
  render: boolean
  web_built: boolean
  projects_dir: string
}

export class ApiRequestError extends Error {
  constructor(
    public status: number,
    public errors: ApiError[],
  ) {
    super(errors.map((e) => (e.line ? `${e.line}:${e.col}: ` : '') + e.message).join('\n'))
  }
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(path, init)
  if (!res.ok) {
    let errors: ApiError[] = [{ line: 0, col: 0, code: 'http', message: `HTTP ${res.status}` }]
    try {
      const body = await res.json()
      if (Array.isArray(body.errors)) errors = body.errors
    } catch {
      // keep the generic HTTP error
    }
    throw new ApiRequestError(res.status, errors)
  }
  return (await res.json()) as T
}

function postJSON(body: unknown): RequestInit {
  return {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  }
}

export const api = {
  health: () => request<HealthResponse>('/api/health'),

  compile: (ymgl: string) => request<CompileResponse>('/api/compile', postJSON({ ymgl })),

  /** Returns a playable WAV blob for the given source. */
  render: async (source: { ymgl?: string; bym?: string }): Promise<Blob> => {
    const res = await fetch('/api/render', postJSON(source))
    if (!res.ok) {
      const body = await res.json().catch(() => null)
      throw new ApiRequestError(res.status, body?.errors ?? [
        { line: 0, col: 0, code: 'http', message: `HTTP ${res.status}` },
      ])
    }
    return res.blob()
  },

  presets: () => request<PresetsResponse>('/api/presets'),

  listProjects: () => request<{ projects: ProjectSummary[] }>('/api/projects'),

  getProject: (name: string) => request<Project>(`/api/projects/${encodeURIComponent(name)}`),

  createProject: (project: Project) =>
    request<Project>('/api/projects', postJSON(project)),

  saveProject: (name: string, ymgl: string, ui?: Record<string, unknown>) =>
    request<Project>(`/api/projects/${encodeURIComponent(name)}`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ ymgl, ui: ui ?? {} }),
    }),

  deleteProject: async (name: string): Promise<void> => {
    const res = await fetch(`/api/projects/${encodeURIComponent(name)}`, { method: 'DELETE' })
    if (!res.ok && res.status !== 404) throw new Error(`delete failed: HTTP ${res.status}`)
  },

  exportUrl: (name: string, fmt: 'ymgl' | 'ymas' | 'bym' | 'wav') =>
    `/api/export/${encodeURIComponent(name)}?fmt=${fmt}`,

  listExamples: () => request<{ examples: string[] }>('/api/examples'),

  exampleText: async (name: string): Promise<string> => {
    const res = await fetch(`/api/examples/${encodeURIComponent(name)}`)
    if (!res.ok) throw new ApiRequestError(res.status, [
      { line: 0, col: 0, code: 'http', message: `example not found: ${name}` },
    ])
    return res.text()
  },
}
