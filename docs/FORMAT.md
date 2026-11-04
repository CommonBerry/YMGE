# FORMAT — `.ymgl`, `.ymas` e `.bym`

**Versão do documento:** 1.0 (F1 — congelado)
**Versão dos formatos:** `format 1` / `.bym` versão `1`
**Data:** 2026-11-02

Este documento é o contrato dos três formatos do ecossistema. Qualquer
implementação (`ymglc`, `ymas`, `libbym`, `bymdump`) deve segui-lo. Mudanças
incompatíveis exigem nova versão de formato.

---

## 1. Convenções gerais

- **Texto:** UTF-8, sem BOM. Aceita `\n` e `\r\n`.
- **Números:** decimal (`120`) ou hexadecimal (`0x7F`), sem sinal.
- **Identificadores:** `[A-Za-z_][A-Za-z0-9_]*`, case-sensitive.
- **Bytecode:** little-endian explícito em todos os campos multibyte.
- **Determinismo:** a mesma entrada produz sempre os mesmos bytes.
- **Pipeline:**

```
.ymgl ──► ymglc ──► .ymas ──► ymas ──► .bym ──► libbym
                     ▲                    │
                     └──── bymdump ───────┘
```

`ymglc` **nunca** emite bytes de `.bym`; ele emite `.ymas`. O `ymas` é a única
implementação do encoding. `ymglc --bym` chama o assembler in-process.

---

## 2. `.ymgl` — linguagem de alto nível

### 2.1 Gramática

```ebnf
file          = { block } ;
block         = metadata | instruments | track | play ;

metadata      = "metadata" "{" { meta_attr } "}" ;
meta_attr     = "title" ":" STRING ","
              | "bpm" ":" NUMBER ","
              | "ticks_per_beat" ":" NUMBER ","
              | "loop" ":" BOOL "," ;

instruments   = "instruments" "{" { instrument } "}" ;
instrument    = IDENT ":" "{" ( style | explicit_preset ) "}" ;
style         = "style" ":" STRING "," ;
explicit_preset = "algo" ":" NUMBER ","
                "fb" ":" NUMBER ","
                [ "pan" ":" NUMBER "," ]
                [ "ams" ":" NUMBER "," ]
                [ "pms" ":" NUMBER "," ]
                operator operator operator operator ;
operator      = ( "op1" | "op2" | "op3" | "op4" ) ":" "{"
                "dt" ":" NUMBER "," "mul" ":" NUMBER ","
                "tl" ":" NUMBER "," "ar" ":" NUMBER ","
                "d1r" ":" NUMBER "," "d2r" ":" NUMBER ","
                "sl" ":" NUMBER "," "rr" ":" NUMBER ","
                "ssg" ":" NUMBER "," "}" "," ;

track         = "track" IDENT "{" { channel } "}" ;
channel       = "ch" DIGIT "{" "instrument" ":" IDENT ","
                             "notes" ":" STRING "," "}" ;

play          = "play" "{" { play_stmt } "}" ;
play_stmt     = ( "run" | "loop" ) ":" IDENT ;

BOOL          = "true" | "false" ;
DIGIT         = "1" | "2" | "3" | "4" | "5" | "6" ;
```

Vírgulas finais são opcionais. Comentários: `//` até o fim da linha.

### 2.2 Blocos

| Bloco | Obrigatório | Semântica |
|---|---|---|
| `metadata` | sim, exatamente 1 | título, `bpm`, `ticks_per_beat`, `loop` |
| `instruments` | sim, exatamente 1 | nome → `style` do catálogo ou preset FM explícito |
| `track` | sim, ≥ 1 | conjunto de canais tocados em paralelo |
| `play` | sim, exatamente 1 | ordem de execução e loop |

- `bpm`: 1–65535. `ticks_per_beat`: 1–255. `loop`: padrão `false`.
- `title` é informativo; não entra no `.bym`.
- `style` é resolvido pelo `ymglc` para um `.preset` explícito (ver F6).
  `style` desconhecido = erro de compilação.
- Um instrumento explícito declara `algo`, `fb` e `op1`–`op4`; `pan` tem
  padrão `3` (estéreo) e `ams`/`pms` têm padrão `0`. Os campos têm as mesmas
  faixas e semântica de um bloco `.preset` em `.ymas`.
- `style` e campos explícitos não podem ser misturados no mesmo instrumento.

### 2.3 Timeline

Cada canal tem uma string de timeline. Um token = **1 tick**:

| Token | Semântica |
|---|---|
| `C4`, `C#4`, `Db4` | note-on no tick; nota dura até o próximo evento do canal |
| `-` | sustenta (tie): não emite evento, apenas avança 1 tick |
| `.` | rest: note-off no tick (silêncio), e avança 1 tick |
| `\|` | barra: ignorada, não consome tick |

- Tokens separados por espaço/tab. `|` pode aparecer em qualquer posição.
- Todos os canais de um mesmo `track` devem ter o **mesmo número de ticks**
  (barras não contam). Diferença = erro `E_TIMELINE_LENGTH`.
- Notas válidas: `C0`–`G6` (ver `docs/NOTES.md`). Fora da faixa = erro.
- Ao final da timeline de um canal, o `ymglc` emite um `rest` para liberar a
  última nota (se houver).

### 2.4 `play`

- `run:` toca o track uma vez, na ordem em que aparece. Pode repetir.
- `loop:` pode aparecer **no máximo uma vez** e deve ser o último statement.
  O ponto de loop é o início do track indicado.
- Se `metadata.loop = true` e não houver `loop:`, o loop volta ao início do
  arquivo.
- Se houver `loop:`, a flag de loop é ligada mesmo com `metadata.loop = false`.
- Track inexistente = erro `E_UNKNOWN_TRACK`.

### 2.5 Exemplo

```yaml
metadata {
  title: "Demo"
  bpm: 140
  ticks_per_beat: 4
  loop: true
}

instruments {
  bass: { style: "heavy_bass" }
  lead: { style: "bright_lead" }
  // Um patch explícito dispensa o catálogo de styles.
  // Os campos do operador são todos obrigatórios.
  custom: {
    algo: 0, fb: 3, pan: 3,
    op1: { dt: 0, mul: 1, tl: 32, ar: 31, d1r: 8, d2r: 4, sl: 3, rr: 8, ssg: 0 },
    op2: { dt: 0, mul: 2, tl: 24, ar: 31, d1r: 8, d2r: 4, sl: 3, rr: 8, ssg: 0 },
    op3: { dt: 0, mul: 3, tl: 16, ar: 31, d1r: 8, d2r: 4, sl: 3, rr: 8, ssg: 0 },
    op4: { dt: 0, mul: 1, tl:  0, ar: 31, d1r: 8, d2r: 4, sl: 3, rr: 8, ssg: 0 }
  }
}

track main {
  ch1 { instrument: bass, notes: "C2 - - - G1 - - - | A#1 - - - C2 - - -" }
  ch2 { instrument: lead, notes: "C4 . E4 . G4 - - - | F4 . A4 . C5 - - -" }
  ch3 { instrument: custom, notes: "C3 - - - G3 - - - | A#3 - - - C4 - - -" }
}

track drums {
  ch6 { instrument: bass, notes: "C2 . . . C2 . . . | C2 . . . C2 . . ." }
}

play {
  run: main
  loop: drums
}
```

### 2.6 Regras de tradução para `.ymas`

1. Emitir `.format 1`, `.bpm`, `.ticks_per_beat`.
2. `.loop on` se `metadata.loop` ou se houver `loop:`; senão `.loop off`.
3. `.loop_point` = label do track de `loop:`; se ausente, o `.entry`.
4. `.channels` = maior canal usado em todos os tracks.
5. Emitir um `.preset` por imagem de preset distinta, na ordem da primeira
   declaração no bloco `instruments`; `style` é expandido e aliases iguais são
   deduplicados.
6. Emitir os tracks na ordem de `play`. Para cada track, fundir os canais por
   tick: no tick `t`, emitir os eventos de todos os canais (com `ch`/`ins`
   quando necessário) e depois `wait` para cobrir o intervalo até o próximo
   evento. Ticks sem eventos são comprimidos em um único `wait N`.
7. O `ymglc` emite `.ymas` comentado e legível (nomes de track/canal nos
   comentários).

---

## 3. `.ymas` — YM Assembly

### 3.1 Léxico

- Uma instrução ou diretiva por linha; blocos `.preset`/`opN` podem ocupar
  várias linhas.
- Comentários: `;` ou `#` até o fim da linha. Um `#` é comentário quando inicia
  um token; em `C#4` ele faz parte da nota.
- Labels: `nome:` em linha própria, case-sensitive.
- Diretivas começam com `.`; diretivas e mnemônicos são case-insensitive.
- Números em decimal ou hexadecimal (`0x7F`).
- Notas: `C#4`, `Db4`, `A4` etc. (case-insensitive).
- Vírgulas são separadores opcionais.

Estrutura do arquivo:

```
<diretivas e presets>          ; seção de cabeçalho
<labels e instruções>          ; seção de código
```

Nenhuma diretiva ou `.preset` pode aparecer depois da primeira instrução.

### 3.2 Diretivas

| Diretiva | Obrigatória | Semântica |
|---|---|---|
| `.format 1` | sim | deve ser a primeira linha significativa |
| `.bpm N` | sim | 1–65535 |
| `.ticks_per_beat N` | sim | 1–255 |
| `.loop on\|off` | não | padrão `off` |
| `.loop_point LABEL` | se loop ≠ entry | destino do `end`; padrão = `.entry` |
| `.entry LABEL` | não | início da execução; padrão = primeira instrução |
| `.channels N` | não | 1–6; valida os canais usados |
| `.preset NOME { ... }` | não | define um preset FM; IDs na ordem de declaração (0–63) |

Reservados para v0.2: `.include`, `.db`, macros.

### 3.3 Mnemônicos

| Mnemônico | Bytes | Consome tempo? | Semântica |
|---|---|---|---|
| `ch 1..6` | `0x01`–`0x06` | não | seleciona o canal ativo |
| `ins NOME\|ID` | `0x07` + id | não | aplica o preset no canal ativo |
| `vol 0..127` | `0x08` + v | não | atenua os portadores do canal ativo |
| `reg REG, VAL` | `0x0A` + reg LE16 + val | não | escrita crua no YM2612 |
| `note NOTA` | `0x10`–`0x5F` | **não** | note-on no canal ativo |
| `rest` | `0x00` | **não** | note-off no canal ativo |
| `wait 1..126` | `0x81`–`0xFE` | N ticks | avança o relógio |
| `end` | `0xFF` | — | fim (ou salto de loop) |

- `note` e `rest` **não** avançam o relógio; toda duração vem de `wait`. Isso
  permite emitir eventos de vários canais no mesmo tick.
- `ins` grava imediatamente todos os registradores do preset no canal ativo.
- `vol` grava `TL = min(127, TL_do_preset + atenuação)` nos portadores do
  algoritmo do preset ativo. A atenuação é **por canal** e persiste até o
  próximo `vol`; um `ins` posterior reaplica o preset já somando a atenuação.
- Estado por canal: canal ativo, preset ativo (0–63), atenuação (0–127) e nota
  atual. `ch` apenas troca o canal ativo; o estado dos outros canais permanece.
- `reg` usa o espaço lógico de 16 bits do YM2612: `0x000`–`0x0FF` = banco baixo
  (canais 1–3), `0x100`–`0x1FF` = banco alto (canais 4–6). O valor é o
  registrador já deslocado; o autor é responsável pelo canal.
- `note` exige `ch` e `ins` previamente definidos (`E_NO_CHANNEL`,
  `E_NO_PRESET`).
- `end` deve ser a última instrução do arquivo e aparecer exatamente uma vez.

### 3.4 Bloco de preset

```
.preset bass {
  algo 0..7
  fb   0..7
  pan  0..3
  ams  0..3
  pms  0..7
  op1 { dt 0..7, mul 0..15, tl 0..127, ar 0..31,
        d1r 0..31, d2r 0..31, sl 0..15, rr 0..15, ssg 0..15 }
  op2 { ... }
  op3 { ... }
  op4 { ... }
}
```

Todos os campos são obrigatórios, exceto `pan` (padrão `3`), `ams` e `pms`
(padrão `0`). `op1`–`op4` são obrigatórios. Nomes duplicados = erro.

### 3.5 Labels e duas passadas

- Label = `nome:` em linha própria; aponta para o offset da próxima instrução.
- A primeira passada calcula tamanhos e offsets; a segunda emite.
- `.entry` e `.loop_point` devem apontar para um offset de instrução válido.
- Um label sem instrução seguinte = erro `E_LABEL_TARGET`.

### 3.6 Exemplo

```ymas
; hello.ymas — exemplo escrito à mão
.format 1
.bpm 120
.ticks_per_beat 4
.loop off
.channels 1

.preset lead {
  algo 0
  fb 0
  pan 3
  op1 { dt 0, mul 1, tl 127, ar 31, d1r 0, d2r 0, sl 0, rr 15, ssg 0 }
  op2 { dt 0, mul 1, tl 127, ar 31, d1r 0, d2r 0, sl 0, rr 15, ssg 0 }
  op3 { dt 0, mul 1, tl 127, ar 31, d1r 0, d2r 0, sl 0, rr 15, ssg 0 }
  op4 { dt 0, mul 1, tl   0, ar 31, d1r 0, d2r 0, sl 0, rr 15, ssg 0 }
}

.entry start
start:
  ch 1
  ins lead
  note A4
  wait 4
  rest
  wait 4
  note A4
  wait 4
  end
```

### 3.7 Escape hatch `reg`

```ymas
  reg 0x022, 0x08   ; LFO on (banco baixo, registrador 0x22)
  reg 0x1B4, 0xC0   ; pan L+R do canal 4 (banco alto, registrador 0xB4)
```

`reg` é avançado: pode quebrar invariantes do preset e do canal. O `bymdump`
reemite `reg` exatamente como veio.

---

## 4. `.bym` — bytecode

### 4.1 Header (36 bytes)

| Offset | Tam. | Campo | Regra |
|---|---|---|---|
| 0 | 4 | magic | `"BYM1"` |
| 4 | 1 | version | `1` |
| 5 | 1 | flags | bit 0 = loop; demais 0 |
| 6 | 1 | channel_count | 1–6 |
| 7 | 1 | ticks_per_beat | 1–255 |
| 8 | 2 | bpm | LE, 1–65535 |
| 10 | 1 | preset_count | 0–64 |
| 11 | 1 | reservado | 0 |
| 12 | 4 | loop_offset | LE, absoluto; 0 = sem loop |
| 16 | 4 | entry_offset | LE, absoluto |
| 20 | 4 | code_offset | LE, absoluto |
| 24 | 4 | code_size | LE, > 0 |
| 28 | 4 | preset_offset | LE, absoluto |
| 32 | 4 | file_size | LE, tamanho total |

### 4.2 Seções

```
offset 0                      header (36 bytes)
offset 36                     tabela de presets (preset_count × 32)
offset 36 + 32*preset_count   stream de código (code_size bytes)
offset file_size              fim
```

- `preset_offset` deve ser exatamente `36`.
- `code_offset` deve ser exatamente `36 + 32 × preset_count`.
- `file_size` deve ser exatamente o tamanho real do arquivo.
- Não há padding entre seções.

### 4.3 Opcodes

| Opcode | Operandos | Semântica | Tempo |
|---|---|---|---|
| `0x00` | — | rest (note-off do canal ativo) | 0 |
| `0x01`–`0x06` | — | seleciona canal 1–6 | 0 |
| `0x07` | 1 byte | seleciona/aplica preset ID | 0 |
| `0x08` | 1 byte | volume/atenuação (0–127) | 0 |
| `0x09` | — | reservado | — |
| `0x0A` | 2 bytes LE + 1 byte | escrita crua: registrador, valor | 0 |
| `0x0B`–`0x0F` | — | reservado | — |
| `0x10`–`0x5F` | — | note-on (ID de nota) | 0 |
| `0x80` | — | reservado | — |
| `0x81`–`0xFE` | — | espera `N = byte − 0x80` ticks (1–126) | N |
| `0xFF` | — | fim; se flag loop, salta para `loop_offset` | — |

- O stream deve terminar exatamente no `0xFF` e `code_size` deve cobrir todos
  os bytes emitidos.
- `entry_offset` e `loop_offset` devem apontar para o início de uma instrução
  (não para um operando).
- `loop_offset` deve ser `0` quando a flag de loop está desligada e diferente de
  `0` quando está ligada.

### 4.4 Semântica de execução

1. O PC começa em `entry_offset`.
2. Instruções de tempo 0 são executadas até encontrar `wait` ou `end`.
3. `wait N` adiciona `N` ticks ao relógio; a execução retoma no próximo tick.
4. `0xFF`:
   - com loop: faz key-off em todos os canais e salta para `loop_offset`;
   - sem loop: faz key-off em todos os canais e marca `finished`.
5. O relógio é absoluto (32.32) e **não** reinicia no loop, evitando drift.
   A implementação pode usar resto racional exato (matematicamente equivalente
   e sem arredondamento cumulativo).

### 4.5 Validação obrigatória no loader

- magic, versão, `file_size`, `code_size`, `preset_count`, `channel_count`,
  `ticks_per_beat`, `bpm`;
- offsets exatos e sem sobreposição;
- `entry_offset` e `loop_offset` em limites de instrução;
- opcodes conhecidos e operandos completos;
- `ins` com ID < `preset_count`;
- `vol` ≤ 127;
- stream termina em `0xFF`;
- limite de tamanho: arquivo ≤ 16 MiB, código ≤ 4 MiB.

Qualquer falha = rejeição com erro; o loader não tenta “consertar” o arquivo.

---

## 5. Preset FM (blob de 32 bytes)

Imagens **cruas** de registradores, sempre na ordem dos operadores 1–4:

| Bytes | Registradores | Conteúdo |
|---|---|---|
| 0–3 | `0x30/34/38/3C` | `(dt << 4) \| mul` |
| 4–7 | `0x40/44/48/4C` | `tl` |
| 8–11 | `0x50/54/58/5C` | `ar` |
| 12–15 | `0x60/64/68/6C` | `d1r` |
| 16–19 | `0x70/74/78/7C` | `d2r` |
| 20–23 | `0x80/84/88/8C` | `(sl << 4) \| rr` |
| 24–27 | `0x90/94/98/9C` | `ssg` (bits 3–0) |
| 28 | `0xB0` | `(fb << 3) \| algo` |
| 29 | `0xB4` | `(pan << 6) \| (ams << 4) \| pms` |
| 30–31 | — | reservado (0) |

Aplicação no runtime: somar `0x000` (canais 1–3) ou `0x100` (canais 4–6) ao
registrador base. O preset é aplicado por `ins`, sem key-on/key-off.

---

## 6. Semântica temporal

- `tick = 60 / (bpm × ticks_per_beat)` segundos.
- `note`/`rest` custam 0 ticks; `wait N` custa N ticks.
- O `.ymgl` funde os canais por tick e comprime intervalos vazios em `wait`.
- O `.ymas` é explícito: cada `wait` é escrito pelo autor ou pelo `ymglc`.
- O relógio usa acumulador 32.32 (ou resto racional exato); ticks fracionários
  não geram drift.
- Loop não reinicia o relógio: só reposiciona o PC.

### 6.1 Exemplo de timeline → bytecode

Timeline do canal 1 (`ticks_per_beat = 4`): `"C4 - - . E4 - - -"`

```
tick 0  note C4      (0x49)
tick 3  rest         (0x00)
tick 4  note E4      (0x4C)
tick 8  rest         (0x00)   ; fim da timeline
```

Stream emitido (um canal):

```
07 <preset>   ; ins
01            ; ch 1
49            ; note C4 @ tick 0
83            ; wait 3 -> tick 3
00            ; rest @ tick 3
81            ; wait 1 -> tick 4
4C            ; note E4 @ tick 4
84            ; wait 4 -> tick 8
00            ; rest @ tick 8 (libera a nota)
FF            ; end
```

Note que `rest` e `note` não avançam o relógio: o `wait` entre eles é
obrigatório. Sem o `81`, o `rest` e o `note E4` ocorreriam ambos no tick 3.

---

## 7. Notas

Ver `docs/NOTES.md`: 80 notas (`0x10`–`0x5F`), C0–G6, com LUT `(block, fnum)`
gerada por fórmula inteira. O byte `0x00` é `rest`, nunca nota.

---

## 8. Limites e erros

### 8.1 Limites do v0.1

| Item | Limite |
|---|---|
| Canais | 6 |
| Presets | 64 |
| Notas | 80 (C0–G6) |
| BPM | 1–65535 |
| Ticks por beat | 1–255 |
| `wait` por instrução | 126 ticks |
| Tamanho do `.bym` | 16 MiB |
| Tamanho do código | 4 MiB |
| Labels | sem limite prático; ≤ 65535 recomendado |

### 8.2 Códigos de erro

**Assembler (`ymas`/`ymglc`)**

| Código | Situação |
|---|---|
| `E_LEX` | caractere inválido |
| `E_SYNTAX` | linha malformada |
| `E_DIRECTIVE_ORDER` | `.format` não é a primeira diretiva |
| `E_MISSING_DIRECTIVE` | `.bpm`/`.ticks_per_beat` ausente |
| `E_DUPLICATE_DIRECTIVE` | diretiva repetida |
| `E_RANGE` | número fora da faixa |
| `E_NOTE_RANGE` | nota fora de C0–G6 |
| `E_UNKNOWN_PRESET` | preset não declarado |
| `E_DUPLICATE_PRESET` | nome de preset repetido |
| `E_PRESET_LIMIT` | mais de 64 presets |
| `E_PRESET` | preset semanticamente inválido (patch silencioso) |
| `E_UNKNOWN_LABEL` | label não definido |
| `E_DUPLICATE_LABEL` | label repetido |
| `E_LABEL_TARGET` | label sem instrução seguinte |
| `E_ENTRY` | `.entry` inválido |
| `E_LOOP_POINT` | `.loop_point` inválido |
| `E_CHANNEL` | canal fora de 1–6 |
| `E_NO_CHANNEL` | `note`/`rest`/`ins`/`vol` sem `ch` |
| `E_NO_PRESET` | `note`/`vol` sem preset |
| `E_END` | `end` ausente, repetido ou não final |
| `E_TIMELINE_LENGTH` | canais do track com tamanhos diferentes |
| `E_UNKNOWN_TRACK` | `play` referencia track inexistente |
| `E_UNKNOWN_STYLE` | `style` fora do catálogo |

**Loader (`libbym`)**

| Código | Situação |
|---|---|
| `E_MAGIC` | magic inválido |
| `E_VERSION` | versão desconhecida |
| `E_SIZE` | `file_size`/`code_size` inválido |
| `E_OFFSET` | offset fora do arquivo ou desalinhado |
| `E_COUNT` | contagem fora da faixa |
| `E_FLAGS` | flag desconhecida |
| `E_OPCODE` | opcode desconhecido/reservado |
| `E_OPERAND` | operando ausente/fora da faixa |
| `E_ENTRY` | `entry_offset` inválido |
| `E_LOOP` | `loop_offset` inválido |

### 8.3 Exit codes das CLIs

| Código | Significado |
|---|---|
| 0 | sucesso |
| 1 | erro de uso (flags) |
| 2 | erro de entrada (parse/validação) |
| 3 | erro interno |

---

## 9. Versionamento

YMGE separa a versão da **release** (`0.1.0`) das versões dos **formatos**.
A política completa está em [`VERSIONING.md`](VERSIONING.md).

- `.ymas` declara `format 1`; `ymas` rejeita versões que não conhece.
- `.bym` tem `version = 1` e magic `BYM1`.
- `libbym` 0.1.x aceita somente `version 1` e rejeita 0, 2, 255 e qualquer
  outro valor com `LoadError::version`.
- A versão da release vem de `compiler/internal/version/VERSION`, lida pelo
  CMake (`libbym`) e embutida pelo Go (`ymglc`/`ymas`/`bymdump`).
- Adições compatíveis (ex.: novos presets) não mudam a versão de formato.
- Mudança de layout, opcode ou semântica exige `version 2` e novo magic
  (`BYM2`), mantendo o loader antigo disponível.

---

## 10. Checklist de conformidade

- [x] `.ymas` escrito à mão monta sem edição.
- [x] `.ymgl` compila para `.ymas` que monta sem edição.
- [x] `.bym → .ymas → .bym` é byte-idêntico.
- [x] Campos multibyte são little-endian em x86_64 e ARM.
- [x] Loader rejeita offsets, opcodes e versões inválidos.
- [x] `note`/`rest` custam 0 ticks; só `wait` avança o relógio.
- [x] Nenhuma alocação no `render()`.
