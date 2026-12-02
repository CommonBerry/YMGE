// YM2612 FM helpers: carrier masks (mirrors compiler/internal/bym/preset.go,
// which mirrors ymfm's s_algorithm_ops), field ranges from docs/FORMAT.md,
// and the connection diagrams used by the instrument editor.

import type { FmOperator, FmPreset } from '../api/client'

/** Bit i set = operator (i+1) is a carrier (reaches the output). */
export const CARRIER_MASKS = [0x8, 0x8, 0x8, 0x8, 0xa, 0xe, 0xe, 0xf] as const

export function isCarrier(algo: number, opIndex: number): boolean {
  return (CARRIER_MASKS[algo] & (1 << opIndex)) !== 0
}

export const ALGO_NAMES = [
  'OP1→OP2→OP3→OP4',
  '(OP1+OP2)→OP3→OP4',
  '(OP1+(OP2→OP3))→OP4',
  '((OP1→OP2)+OP3)→OP4',
  '(OP1→OP2)+(OP3→OP4)',
  'OP1→OP2, OP1→OP3, OP1→OP4',
  '(OP1→OP2)+OP3+OP4',
  'OP1+OP2+OP3+OP4',
] as const

export const FM_RANGES: Record<string, number> = {
  algo: 7, fb: 7, pan: 3, ams: 3, pms: 7,
  dt: 7, mul: 15, tl: 127, ar: 31, d1r: 31, d2r: 31, sl: 15, rr: 15, ssg: 15,
}

export function clamp(value: number, max: number): number {
  return Math.max(0, Math.min(max, Math.round(value) || 0))
}

/** Clamps every field to its hardware range (used before compile/audition). */
export function clampPreset(preset: FmPreset): FmPreset {
  return {
    algo: clamp(preset.algo, 7),
    fb: clamp(preset.fb, 7),
    pan: clamp(preset.pan, 3),
    ams: clamp(preset.ams, 3),
    pms: clamp(preset.pms, 7),
    ops: preset.ops.map((op) => ({
      dt: clamp(op.dt, 7), mul: clamp(op.mul, 15), tl: clamp(op.tl, 127),
      ar: clamp(op.ar, 31), d1r: clamp(op.d1r, 31), d2r: clamp(op.d2r, 31),
      sl: clamp(op.sl, 15), rr: clamp(op.rr, 15), ssg: clamp(op.ssg, 15),
    })) as FmPreset['ops'],
  }
}

/** True when at least one carrier is audible (mirrors bym.Preset.Validate). */
export function hasAudibleCarrier(preset: FmPreset): boolean {
  return preset.ops.some((op, i) => isCarrier(preset.algo, i) && op.tl < 127)
}

export function defaultOperator(): FmOperator {
  return { dt: 0, mul: 1, tl: 127, ar: 31, d1r: 0, d2r: 0, sl: 0, rr: 15, ssg: 0 }
}

// --- algorithm diagrams -----------------------------------------------------
// Each diagram is a small directed graph: numbered circles (operators) and
// arrows (modulation). Coordinates on a 96x56 viewBox.

export interface DiagramNode {
  op: number // 1..4
  x: number
  y: number
}
export interface DiagramEdge {
  from: number
  to: number // op number, or 0 = output
}
export interface AlgorithmDiagram {
  nodes: DiagramNode[]
  edges: DiagramEdge[]
  out: { x: number; y: number } // output arrow origin anchor (op -> OUT)
}

const ROW_Y = [8, 24, 40, 56]

/** Diagrams for the 8 YM2612 algorithms, laid out left-to-right. */
export const ALGO_DIAGRAMS: AlgorithmDiagram[] = [
  // 0: OP1 -> OP2 -> OP3 -> OP4
  {
    nodes: [
      { op: 1, x: 4, y: 20 }, { op: 2, x: 28, y: 20 },
      { op: 3, x: 52, y: 20 }, { op: 4, x: 76, y: 20 },
    ],
    edges: [
      { from: 1, to: 2 }, { from: 2, to: 3 }, { from: 3, to: 4 }, { from: 4, to: 0 },
    ],
    out: { x: 96, y: 28 },
  },
  // 1: (OP1 + OP2) -> OP3 -> OP4
  {
    nodes: [
      { op: 1, x: 4, y: 8 }, { op: 2, x: 4, y: 32 },
      { op: 3, x: 40, y: 20 }, { op: 4, x: 76, y: 20 },
    ],
    edges: [
      { from: 1, to: 3 }, { from: 2, to: 3 }, { from: 3, to: 4 }, { from: 4, to: 0 },
    ],
    out: { x: 96, y: 28 },
  },
  // 2: (OP1 + (OP2 -> OP3)) -> OP4
  {
    nodes: [
      { op: 1, x: 4, y: 32 }, { op: 2, x: 4, y: 8 },
      { op: 3, x: 40, y: 8 }, { op: 4, x: 76, y: 20 },
    ],
    edges: [
      { from: 2, to: 3 }, { from: 1, to: 4 }, { from: 3, to: 4 }, { from: 4, to: 0 },
    ],
    out: { x: 96, y: 28 },
  },
  // 3: ((OP1 -> OP2) + OP3) -> OP4
  {
    nodes: [
      { op: 1, x: 4, y: 8 }, { op: 2, x: 40, y: 8 },
      { op: 3, x: 40, y: 32 }, { op: 4, x: 76, y: 20 },
    ],
    edges: [
      { from: 1, to: 2 }, { from: 2, to: 4 }, { from: 3, to: 4 }, { from: 4, to: 0 },
    ],
    out: { x: 96, y: 28 },
  },
  // 4: (OP1 -> OP2) + (OP3 -> OP4)
  {
    nodes: [
      { op: 1, x: 4, y: 8 }, { op: 2, x: 40, y: 8 },
      { op: 3, x: 4, y: 32 }, { op: 4, x: 40, y: 32 },
    ],
    edges: [
      { from: 1, to: 2 }, { from: 3, to: 4 },
      { from: 2, to: 0 }, { from: 4, to: 0 },
    ],
    out: { x: 80, y: 28 },
  },
  // 5: OP1 -> OP2, OP1 -> OP3, OP1 -> OP4
  {
    nodes: [
      { op: 1, x: 4, y: 20 }, { op: 2, x: 44, y: 4 },
      { op: 3, x: 44, y: 20 }, { op: 4, x: 44, y: 36 },
    ],
    edges: [
      { from: 1, to: 2 }, { from: 1, to: 3 }, { from: 1, to: 4 },
      { from: 2, to: 0 }, { from: 3, to: 0 }, { from: 4, to: 0 },
    ],
    out: { x: 80, y: 28 },
  },
  // 6: (OP1 -> OP2) + OP3 + OP4
  {
    nodes: [
      { op: 1, x: 4, y: 4 }, { op: 2, x: 44, y: 4 },
      { op: 3, x: 44, y: 20 }, { op: 4, x: 44, y: 36 },
    ],
    edges: [
      { from: 1, to: 2 }, { from: 2, to: 0 }, { from: 3, to: 0 }, { from: 4, to: 0 },
    ],
    out: { x: 80, y: 28 },
  },
  // 7: OP1 + OP2 + OP3 + OP4
  {
    nodes: [
      { op: 1, x: 4, y: 4 }, { op: 2, x: 4, y: 20 },
      { op: 3, x: 4, y: 36 }, { op: 4, x: 4, y: 52 },
    ],
    edges: [
      { from: 1, to: 0 }, { from: 2, to: 0 }, { from: 3, to: 0 }, { from: 4, to: 0 },
    ],
    out: { x: 60, y: 28 },
  },
]

export { ROW_Y }
