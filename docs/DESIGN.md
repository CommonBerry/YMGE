# OSMIUM ENGINE — DESIGN LANGUAGE SPECIFICATION
**Document ID:** `OSM-UI-SPEC-001`  
**Status:** Normative / Strict Enforcement  
**Scope:** Core Editor, YMGE (Sound Ecosystem), and all Official & Community Extension Interfaces.

---

## 1. DESIGN PHILOSOPHY
The Osmium Engine visual system is defined as **Precision 16-Bit Industrial**. It merges the ergonomic rigor of modern professional digital audio workstations (DAWs) and engineering suites with the structural discipline of 16-bit hardware architecture.

### 1.1 Core Tenets
1. **Zero Fantasy / Zero Skeuomorphism:** Interfaces shall not imitate toy plastics, CRT scanlines, faux wood panels, or novelty retro ornamentation. Nostalgia is strictly forbidden as a decorative layer.
2. **Structural 16-Bit DNA:** The 16-bit identity is expressed exclusively through rigid grid alignment, integer pixel-snapping, high information density, and discrete color quantization.
3. **Data Primacy:** Chromatic saturation is reserved strictly for active telemetry, metering, state indicators, and selection focus. Chrome and layout containers must remain strictly achromatic and low-fatigue to prevent color cast bias during pixel-art editing.
4. **Deterministic Layout:** Every interface across the core application and external modules must adhere to identical spatial metrics, typography rules, and interaction patterns.

---

## 2. SPATIAL SYSTEM & GEOMETRY

### 2.1 Base Grid & Pixel Snapping
* **Base Unit:** `4px` (`1u`). All margins, paddings, gaps, and container dimensions must be strict integer multiples of `4px` (`4px`, `8px`, `12px`, `16px`, `24px`, `32px`).
* **Sub-Unit Hairlines:** Structural dividers, focus rings, and hairline borders are strictly `1px`.
* **Coordinate Alignment:** All visual primitives (lines, rectangles, glyphs, waveforms) must align to integer screen coordinates. Sub-pixel positioning and fractional UI scaling are prohibited.

### 2.2 Corner Geometry
* **Standard Radius:** `0px` (sharp 90-degree corners).
* **Alternative Chamfer:** `2px` 45-degree corner cut (permitted only on primary modal dialogs and standalone floating tool windows).
* **Prohibition:** Smooth anti-aliased curved corners are strictly forbidden across all components.

### 2.3 Elevation & Depth
Depth is communicated via luminance stepping and `1px` structural borders—never via drop shadows or Gaussian blurs.
* **Level 0 (Canvas / Viewport Backdrop):** Lowest luminance (`#111112`).
* **Level 1 (Docking Panels / Toolbars):** Base surface (`#18181A`).
* **Level 2 (Interactive Controls / Headers):** Elevated surface (`#212124`).
* **Level 3 (Active Modals / Dropdowns):** Highest surface (`#2A2A2E`) with a mandatory `1px` outer border (`#3E3E42`).
* **Tactile Micro-Highlight:** Raised interactive buttons must feature a `1px` top inner highlight (`#FFFFFF` at `6%` opacity) and a `1px` bottom inner shadow (`#000000` at `35%` opacity). On active press, these values invert and inner content shifts `+1px` downward on the vertical axis.

---

## 3. COLOR SPECIFICATION
The interface enforces a strict, quantized palette built upon an achromatic charcoal-graphite foundation paired with high-visibility instrumentation accents. Arbitrary color values outside this specification are prohibited.

### 3.1 Neutral Surface & Structural Palette

| Semantic Role | Hex | RGB | Usage |
| :--- | :--- | :--- | :--- |
| **Surface Void** | `#0C0C0D` | `12, 12, 13` | Oscilloscopes, waveform displays, hex editors, sequence grids |
| **Surface Canvas** | `#111112` | `17, 17, 18` | Main application background, empty dock space |
| **Surface Panel** | `#18181A` | `24, 24, 26` | Standard panel background, inspector containers |
| **Surface Control** | `#212124` | `33, 33, 36` | Default button face, inactive tabs, table headers |
| **Surface Elevated** | `#2A2A2E` | `42, 42, 46` | Hovered controls, floating menus, active tab surface |
| **Border Subtle** | `#262629` | `38, 38, 41` | Internal grid lines, table row dividers |
| **Border Strong** | `#3A3A3E` | `58, 58, 62` | Panel boundaries, input outlines, structural separators |

### 3.2 Typography & Iconography Palette

| Semantic Role | Hex | RGB | Usage |
| :--- | :--- | :--- | :--- |
| **Ink Primary** | `#E4E4E7` | `228, 228, 231` | Primary labels, active parameter values, titles |
| **Ink Secondary** | `#94949B` | `148, 148, 155` | Parameter names, inactive tabs, axis labels |
| **Ink Muted** | `#5A5A60` | `90, 90, 96` | Disabled controls, measurement units (`Hz`, `dB`, `ms`), placeholders |
| **Ink Inverse** | `#0C0C0D` | `12, 12, 13` | Text rendered over high-luminance accent badges |

### 3.3 Functional & Telemetry Accents

| Semantic Role | Hex | RGB | Usage |
| :--- | :--- | :--- | :--- |
| **Accent Primary** | `#2D9CDB` | `45, 156, 219` | Active selection, focused input border, primary signal carriers |
| **Accent Secondary** | `#1D6FA3` | `29, 111, 163` | Selected row fill (at `25%` opacity), secondary highlights |
| **Signal Nominal** | `#27AE60` | `39, 174, 96` | Nominal audio levels (`-12dB` to `-6dB`), Solo state, active channel |
| **Signal Caution** | `#F2994A` | `242, 153, 74` | Peak warning (`-6dB` to `0dB`), signal modulators, unsaved/modified state |
| **Signal Critical** | `#EB5757` | `235, 87, 87` | Signal clipping (`>0dB`), Mute state, Record arm, fatal errors |

---

## 4. TYPOGRAPHY
All typography must render with crisp edge hinting. Blurred sub-pixel anti-aliasing on small sizes is prohibited.

### 4.1 Type Classifications
1. **UI Sans (Labels, Menus, Dialogs):** **Inter Variable**, self-hosted as WOFF2; a neutral geometric grotesque with high x-height and open apertures.
2. **Technical Monospace (Data, Hex, Registers, Timelines):** **JetBrains Mono Variable**, self-hosted as WOFF2, with strict tabular figure alignment and distinct glyph differentiation (`0` vs `O`, `1` vs `l` vs `I`). Both fonts are bundled locally so browser and WebKitGTK builds have identical metrics.

### 4.2 Type Scale (Strict)

| Role | Classification | Size | Line Height | Weight | Case & Tracking |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **Panel Header** | UI Sans | `11px` | `16px` | Bold (`700`) | `UPPERCASE`, `+0.05em` tracking |
| **Control Label** | UI Sans | `12px` | `16px` | Regular (`400`) | Sentence case, `0em` tracking |
| **Micro Label / Badge** | UI Sans | `10px` | `12px` | SemiBold (`600`) | `UPPERCASE`, `+0.04em` tracking |
| **Data / Numeric Input** | Monospace | `12px` | `16px` | Regular (`400`) | Tabular numerals |
| **Sequence / Hex Grid** | Monospace | `12px` | `14px` | Regular (`400`) | `UPPERCASE` hexadecimal |

---

## 5. ICONOGRAPHY & DATA VISUALIZATION

### 5.1 Icon System
* **Grid Size:** Strictly `16x16px` for standard toolbar and panel icons; `12x12px` for inline control chevrons and status badges.
* **Stroke Weight:** Uniform `1px` or `2px` orthogonal and 45-degree pixel-aligned paths.
* **Color Model:** Icons must be designed as 1-bit monochrome silhouettes and colored dynamically according to their semantic ink role. Multi-color raster icons are prohibited.

### 5.2 Telemetry, Meters & Waveforms
* **Segmented Metering:** Level meters (VU/Peak) must render as discrete `2px` or `3px` rectangular segments separated by `1px` Surface Void gaps—never as continuous smooth gradients.
* **Oscilloscopes & Envelopes:** Plotted over a Surface Void background with a `1px` dotted grid in Border Subtle. Waveform traces must use a solid `1px` or `2px` line in Accent Primary.
* **Signal Routing Diagrams:** Synthesis operators (`OP1`–`OP4`) are rendered as `20x20px` squares connected by `1px` orthogonal routing lines. Output carriers must be outlined or badged in Accent Primary; modulators in Signal Caution.

---

## 6. INTERACTION & INPUT CONTROLS

### 6.1 Control Dimensions
* **Standard Control Height:** `24px` (`6u`) for primary buttons, text inputs, and selection dropdowns.
* **Compact Control Height:** `20px` (`5u`) for dense inspector rows and sequence toolbars.
* **Header Bar Height:** `28px` (`7u`) for panel title bars and top-level menu bars.

### 6.2 Numeric Scrubbers (Drag-Values)
Rotary knobs are prohibited due to poor pointer ergonomics. All continuous or discrete numeric parameters must use **Numeric Scrubbers**:
* **Idle State:** Displays parameter label left-aligned (Ink Secondary) and tabular value right-aligned (Ink Primary) inside a `20px` Surface Void container with a `1px` Border Strong frame.
* **Drag State:** Clicking and dragging vertically adjusts the value at `1 unit per 2px` of pointer travel. Holding a modifier key engages fine-grain adjustment (`1 unit per 8px`).
* **Direct Entry:** Double-clicking converts the scrubber into an active text field for direct keyboard entry.

### 6.3 Focus & State Rules
* **Keyboard Focus:** Any focused input or active docking pane must display a continuous `1px` solid outline in Accent Primary.
* **Toggle States:** Binary states (e.g., `MUTE`, `SOLO`, `LFO`, channel selectors) must indicate active status via a solid background fill (Accent Primary or semantic signal color) paired with Ink Inverse typography.
