// Human-scale editor zoom limits. Fit and saved UI state use the same bounds
// as wheel zoom so no path can collapse the piano roll into unusable pixels.

export const MIN_ZOOM_X = 0.25
export const MAX_ZOOM_X = 32
export const MIN_ROW_HEIGHT = 4
export const MAX_ROW_HEIGHT = 24
export const DEFAULT_ZOOM_X = 12
export const DEFAULT_ROW_HEIGHT = 16

export function clampZoomX(value: number): number {
  if (!Number.isFinite(value)) return DEFAULT_ZOOM_X
  return Math.max(MIN_ZOOM_X, Math.min(MAX_ZOOM_X, value))
}

export function clampRowHeight(value: number): number {
  if (!Number.isFinite(value)) return DEFAULT_ROW_HEIGHT
  return Math.max(MIN_ROW_HEIGHT, Math.min(MAX_ROW_HEIGHT, Math.round(value)))
}
