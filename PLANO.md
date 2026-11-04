# Plano de Desenvolvimento — Ecossistema YMGL / YMAS / BYM

**Projeto:** YMGE (monorepo do ecossistema)
**Documento mestre:** `AGENTS.md`
**Status:** rascunho v0.2 — inclui `.ymas` como formato intermediário
**Última atualização:** 2026-11-02

---

## 1. Visão

Permitir que desenvolvedores de jogos **sem conhecimento musical** criem trilhas
retrô para o **YM2612** (Sega Genesis / Mega Drive) a partir de texto simples
(`.ymgl`), com um nível técnico intermediário de assembly legível (`.ymas`) e um
bytecode minúsculo (`.bym`) executado em tempo real pela `libbym` + `ymfm`.

```
 .ymgl (alto nível) ──► ymglc ──► .ymas (assembly) ──► ymas ──► .bym ──► assets
                                     ▲                              │
                                     └──── bymdump (round-trip) ────┘
                                                                    ▼
                                              libbym (C++20) + ymfm (7.67 MHz)
                                                                    │
                                                                    ▼
                                              PCM int16 estéreo (callback)
```

Três camadas, cada uma com um papel claro:

| Camada | Formato | Público | Papel |
|---|---|---|---|
| Alto nível | `.ymgl` | dev de jogo sem música | timelines, estilos, loop |
| Técnico | `.ymas` | dev avançado / debug | assembly legível e editável |
| Execução | `.bym` | runtime | bytecode compacto e validável |

O **`.ymas` é a linguagem técnica real do projeto**: o `ymglc` nada mais é do que
um gerador de `.ymas`. Quem precisa de controle total pode ignorar o `.ymgl` e
escrever `.ymas` diretamente. O único contrato com o runtime continua sendo o
`.bym` — versionado, validável e independente de endianness.

---

## 2. Baseline (estado atual)

| Área | Estado | Gap |
|---|---|---|
| Build | `CMakeLists.txt` com lib `bym`, `bymplay`, `bymbench` e `ctest`; `bymdump` no módulo Go | falta `install`/empacotamento (F9) |
| Código | `main.cpp` template removido | sem parser, sem assembler, sem runtime |
| Emulador | `ymfm` vendorizado e tocando (F0) | falta a ponte completa na `libbym` (F5) |
| Especificação | apenas conceitual no `AGENTS.md` | fechar `.ymgl`, `.ymas` e `.bym` (F1) |
| Testes / CI | `ctest` + `scripts/ci.sh` (smoke WAV) | pirâmide completa na F2–F8 |
| Git | repositório inicializado, sem commits | identidade e primeiro commit |

Conclusão: **F0 concluída** — build limpo com warnings-as-errors, `ymfm` emitindo
440 Hz em WAV (verificado por autocorrelação) e baseline de CPU registrado em
`docs/AUDIO.md` (~0,54 % de um core por canal a 53 267 Hz).

---

## 3. Arquitetura alvo

### 3.1 Componentes

| Componente | Linguagem | Entrega | Onde roda |
|---|---|---|---|
| `ymglc` | Go (≥1.22) | frontend `.ymgl` → `.ymas` | máquina do dev / build (offline) |
| `ymas` | Go (≥1.22) | assembler `.ymas` → `.bym` | máquina do dev / build (offline) |
| `libbym` | C++20 | lib estática + headers | engine do jogo (runtime) |
| `bymplay` | C++20 | CLI de playback/WAV | dev/QA |
| `bymdump` | Go | disassembler `.bym` → `.ymas` | dev/QA |
| `ymfm` | C++ (vendorizado) | emulador YM2612 | embutido na `libbym` |

### 3.2 Fronteiras

- **Ferramentas de build (`ymglc`/`ymas`):** podem alocar, usar stdlib e falhar com
  mensagens ricas (linha/coluna). Não conhecem a engine do jogo.
- **Runtime:** API pequena, sem exceções atravessando fronteira, **zero alocação,
  zero lock, zero I/O** no caminho de renderização.
- **Formatos de texto (`.ymgl`, `.ymas`):** UTF-8, determinísticos, sem dependência
  de plataforma. O `.ymas` é autossuficiente (presets explícitos).
- **Formato binário (`.bym`):** little-endian explícito, offsets absolutos validados,
  magic + versão, sem dependência de ABI/compilador.

### 3.3 API pública proposta (`include/bym/engine.hpp`)

```cpp
namespace bym {

// Carregamento/validação: pode alocar. O buffer do arquivo precisa
// permanecer vivo e imutável durante toda a vida da Engine.
struct LoadResult { bool ok; const char* error; };

LoadResult load(const uint8_t* data, size_t size) noexcept;

class Engine {
public:
    // Setup: alocação permitida aqui (e somente aqui).
    static std::unique_ptr<Engine> create(const uint8_t* bym_data,
                                          size_t bym_size,
                                          uint32_t sample_rate);

    // Caminho quente: realtime-safe.
    void render(int16_t* interleaved_stereo, uint32_t frames) noexcept;
    void reset() noexcept;
    void set_loop(bool enabled) noexcept;
    bool finished() const noexcept;
};

} // namespace bym
```

Opcional (v0.2, mas desenhado desde já): fachada **C ABI** estável para engines
não-C++ (Unity, Godot, C#).

### 3.4 Pipeline de compilação

```
.ymgl ──► [lexer → parser → AST → sema] ──► IR de eventos ──► [emit] ──► .ymas
                                                                         │
.ymas ──► [lexer → parser] ──► AST ──► [2 passadas] ──► [encode] ──► .bym ┘
```

| Etapa | Ferramenta | Responsabilidade |
|---|---|---|
| Frontend | `ymglc` | gramática amigável, timelines, `style` → preset explícito, merge por tick, labels de loop |
| Assembler | `ymas` | diretivas, mnemônicos, labels, presets, encoding e header `.bym` |
| Conveniência | `ymglc --bym` | roda o assembler in-process (sem arquivo temporário) |

O `ymglc` **nunca emite bytes diretamente**: ele emite `.ymas`. O caminho
`ymglc --bym` é apenas uma conveniência que chama o mesmo assembler. Isso garante
uma única implementação do encoding e permite o round-trip `.bym ↔ .ymas`.

---

## 4. Decisões de arquitetura (propostas)

| ID | Decisão | Justificativa | Alternativa descartada |
|---|---|---|---|
| D1 | Monorepo com dois toolchains (`compiler/` Go + raiz C++/CMake) | contratos evoluem juntos; CI único | dois repositórios |
| D2 | `ymglc` **e** `ymas` em Go | parser/CLI rápidos de iterar, binário único, testes table-driven | C++ (uma toolchain só) |
| D3 | `libbym` em C++20 puro | exigência do `AGENTS.md` e integração com engines | C |
| D4 | `ymfm` vendorizado com commit pinado | build offline/reprodutível | `FetchContent` da master |
| D5 | Bytecode executado **em streaming** na thread de áudio | atende “lido sequencialmente”, memória mínima | pré-decodificar tudo em eventos |
| D6 | Resolução temporal = **tick** fixo (`bpm` + `ticks_per_beat`); waits comprimem silêncio | modelo simples e determinístico | amostras por evento |
| D7 | `.bym` **little-endian**, campos de largura fixa, offsets absolutos | portabilidade x86_64/ARM e validação fácil | serialização nativa |
| D8 | Presets FM viajam **dentro do `.bym`**; `style` é expandido para preset explícito no `.ymas` | runtime data-driven; `.ymas` autossuficiente | `style` resolvido no runtime |
| D9 | Um único stream global com opcode “canal ativo” (0x01–0x06) | segue o `AGENTS.md`; simples de decodificar | N streams paralelos |
| D10 | `libbym` gera na taxa nativa do chip e **reamostra internamente** (fixed-point) | entrega 44.1/48 kHz ao jogo sem exigir reamostragem da engine | exigir taxa nativa |
| D11 | Sem `new`/`malloc`/`vector::resize`/lock/throw após `create()` | regra de ouro de áudio em tempo real | alocar por chunk |
| D12 | Nota = ID de 8 bits (0x10–0x5F) + LUT `constexpr` `(block, fnum)` no runtime | escrita direta de registradores, zero cálculo no hot path | calcular frequência em tempo real |
| D13 | `.ymas` é um **formato de 1ª classe** (entrada e saída), não um dump interno | dev avançado escreve à mão; debug; round-trip com `bymdump` | IR binário interno |
| D14 | Duas CLIs (`ymglc`, `ymas`) + conveniência `ymglc --bym` | composição, testabilidade e boa UX | um binário monolítico |
| D15 | `.ymas` autossuficiente: presets sempre explícitos (sem catálogo externo) | legível, editável, reproduzível fora do repo | `style=` no assembly |
| D16 | `0x0A` (raw register write) como escape hatch | poder técnico sem abandonar o bytecode | só operações de alto nível |

---

## 5. Contratos de formato (rascunho v0.1 — a fechar na F1)

### 5.1 `.ymgl` — linguagem de alto nível

```ebnf
file        = { block } ;
block       = metadata | instruments | track | play ;
metadata    = "metadata" "{" { meta_attr } "}" ;
instruments = "instruments" "{" { preset_def } "}" ;
track       = "track" IDENT "{" { channel_def } "}" ;
channel_def = "ch" DIGIT "{" "instrument" ":" IDENT "," "notes" ":" STRING "}" ;
play        = "play" "{" { play_stmt } "}" ;
play_stmt   = ("run" | "loop") ":" IDENT ;
```

Tokens de timeline: `C#4` (nota), `-` (sustenta/tie), `.` (pausa), `|` (barra, ignorado).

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
  kick: { style: "kick" }
}

track main {
  ch1 { instrument: bass, notes: "C2 - - - G1 - - - | A#1 - - - C2 - - -" }
  ch2 { instrument: lead, notes: "C4 . E4 . G4 - - - | F4 . A4 . C5 - - -" }
}

track drums {
  ch6 { instrument: kick, notes: "C2 . . . C2 . . ." }
}

play {
  run: main
  loop: drums
}
```

O `ymglc` traduz esse arquivo para `.ymas`, expandindo cada `style` em um bloco
`.preset` explícito, fundindo as timelines por tick e criando labels para o loop.

### 5.2 `.ymas` — YM Assembly (formato intermediário)

Texto puro, linha a linha, legível e editável. É a saída do `ymglc`, a entrada do
`ymas` e uma linguagem de entrada de primeira classe.

**Regras léxicas**

- Uma instrução ou diretiva por linha; blocos `.preset`/`opN` podem ocupar várias linhas.
- Comentários: `;` ou `#` até o fim da linha.
- Labels e nomes de preset são case-sensitive; mnemônicos e diretivas são case-insensitive.
- Diretivas começam com `.`; labels ocupam uma linha própria no formato `nome:`.
- Números em decimal ou hexadecimal (`0x7F`).
- Notas no formato `C#4`, `Db4` etc. (case-insensitive).
- Vírgulas são separadores opcionais.

**Diretivas**

| Diretiva | Obrigatória | Semântica |
|---|---|---|
| `.format 1` | sim | versão do formato; deve ser a primeira diretiva |
| `.bpm N` | sim | andamento (1–65535) |
| `.ticks_per_beat N` | sim | resolução (1–255) |
| `.loop on\|off` | não | liga o loop (default `off`) |
| `.loop_point LABEL` | se loop | destino do `end`; default = `.entry` |
| `.entry LABEL` | não | início da execução; default = primeira instrução |
| `.channels N` | não | valida canais usados (default derivado do maior `ch`) |
| `.preset NOME { ... }` | não | define um preset FM; IDs na ordem de declaração |
| `.db b1, b2, ...` | não | bytes crus (escape hatch; P2) |

**Mnemônicos**

| Mnemônico | Bytecode | Consome tempo? |
|---|---|---|
| `ch 1..6` | `0x01`–`0x06` | não |
| `ins NOME` (ou ID) | `0x07` + preset ID | não |
| `vol 0..127` | `0x08` + atenuação | não |
| `note C#4` | `0x10`–`0x5F` (ID da nota) | **não** (0 ticks) |
| `rest` | `0x00` | **não** (0 ticks) |
| `wait 1..126` | `0x81`–`0xFE` | N ticks |
| `reg 0xNNN, 0xVV` | `0x0A` + registrador LE16 + valor | não |
| `end` | `0xFF` | — |

**Bloco de preset**

```
.preset bass {
  algo 4
  fb 6
  pan 3
  ams 0
  pms 0
  op1 { dt 0, mul 3, tl 20, ar 31, d1r 10, d2r 4, sl 2, rr 8, ssg 0 }
  op2 { dt 0, mul 1, tl 28, ar 31, d1r 12, d2r 6, sl 3, rr 9, ssg 0 }
  op3 { dt 0, mul 2, tl 16, ar 31, d1r 9,  d2r 3, sl 2, rr 7, ssg 0 }
  op4 { dt 0, mul 1, tl 10, ar 31, d1r 8,  d2r 2, sl 1, rr 6, ssg 0 }
}
```

Faixas: `algo 0–7`, `fb 0–7`, `pan 0–3`, `ams 0–3`, `pms 0–7`,
`dt 0–7`, `mul 0–15`, `tl 0–127`, `ar 0–31`, `d1r 0–31`, `d2r 0–31`,
`sl 0–15`, `rr 0–15`, `ssg 0–15`.

**Exemplo completo**

```ymas
; demo.ymas — gerado por ymglc ou escrito à mão
.format 1
.bpm 140
.ticks_per_beat 4
.loop on
.loop_point drums
.channels 6

.preset bass {
  algo 4
  fb 6
  pan 3
  ams 0
  pms 0
  op1 { dt 0, mul 3, tl 20, ar 31, d1r 10, d2r 4, sl 2, rr 8, ssg 0 }
  op2 { dt 0, mul 1, tl 28, ar 31, d1r 12, d2r 6, sl 3, rr 9, ssg 0 }
  op3 { dt 0, mul 2, tl 16, ar 31, d1r 9,  d2r 3, sl 2, rr 7, ssg 0 }
  op4 { dt 0, mul 1, tl 10, ar 31, d1r 8,  d2r 2, sl 1, rr 6, ssg 0 }
}

.entry start

start:
  ch 1
  ins bass
  note C2
  wait 3
  note G1
  wait 3
  ; ... resto da trilha

drums:
  ch 6
  ins bass
  note C2
  wait 3
  note C2
  wait 3
  reg 0x022, 0x08   ; escape hatch: liga o LFO diretamente no chip
  end
```

**Regras do assembler**

- Duas passadas: a primeira calcula tamanhos/offsets de labels; a segunda emite.
- Preset IDs são atribuídos na ordem de declaração (0–63).
- `ins` aceita nome ou ID numérico.
- `.loop on` sem `.loop_point` usa `.entry` como destino.
- `note`/`rest` custam **0 ticks**; `wait N` adiciona N ticks. Isso permite
  eventos de vários canais no mesmo tick (polifonia).
- Nota fora da faixa, preset inexistente, label indefinido, operando inválido ou
  diretiva desconhecida = erro com linha/coluna.
- O arquivo é determinístico: mesma entrada → mesmos bytes.

### 5.3 Layout `.bym`

Header de 36 bytes:

| Offset | Tam. | Campo |
|---|---|---|
| 0 | 4 | magic `"BYM1"` |
| 4 | 1 | versão do formato (`1`) |
| 5 | 1 | flags (bit 0 = loop) |
| 6 | 1 | `channel_count` (1–6) |
| 7 | 1 | `ticks_per_beat` |
| 8 | 2 | `bpm` (LE) |
| 10 | 1 | `preset_count` |
| 11 | 1 | reservado (0) |
| 12 | 4 | `loop_offset` (absoluto; 0 = sem loop) |
| 16 | 4 | `entry_offset` (absoluto) |
| 20 | 4 | `code_offset` |
| 24 | 4 | `code_size` |
| 28 | 4 | `preset_offset` |
| 32 | 4 | `file_size` |

Seções: header (36 bytes), tabela de presets em `preset_offset = 36`
(`preset_count × 32` bytes) e stream de código em
`code_offset = 36 + 32 × preset_count`. Sem padding.

| Opcode | Semântica | Consome tempo? |
|---|---|---|
| `0x01`–`0x06` | seleciona canal 1–6 | não |
| `0x07` + byte | seleciona/aplica instrumento (preset ID) | não |
| `0x08` + byte | volume/atenuação (TL dos portadores) | não |
| `0x09` | reservado | — |
| `0x0A` + registrador LE16 + val | escrita direta no YM2612 (escape hatch) | não |
| `0x0B`–`0x0F` | reservado | — |
| `0x10`–`0x5F` | note-on (80 IDs, C0–G6) | não (0 ticks) |
| `0x00` | note-off / rest | não (0 ticks) |
| `0x80` | reservado | — |
| `0x81`–`0xFE` | espera `N = byte - 0x80` ticks (1–126) | N |
| `0xFF` | fim; se flag loop, salta para `loop_offset` | — |

### 5.4 Semântica temporal

- `tick = 60 / (bpm × ticks_per_beat)` segundos.
- `note`/`rest` custam **0 ticks**; só `wait N` avança o relógio.
- O frontend `.ymgl` **funde as timelines dos canais por tick**, emitindo os
  eventos de todos os canais de um tick e comprimindo ticks vazios em um único
  `wait`.
- Loop não reinicia o relógio: só reposiciona o PC, evitando drift.
- O `.ymas` é explícito: o autor controla cada `wait`; não há duração implícita.

### 5.5 Notas

- 80 IDs, **C0–G6** (índice 0 em `0x10`), documentados em `docs/NOTES.md`.
- LUT canônica `(block, fnum)` escolhendo o **maior `fnum ≤ 2047`** (melhor resolução),
  gerada por fórmula inteira para `clock = 7670453` Hz. A4 = block 4, fnum 1082.
- Nota fora da faixa = erro de compilação/montagem com linha/coluna.

### 5.6 Presets FM

Blob de 32 bytes com **imagens cruas de registradores**, na ordem:

| Bytes | Registrador(es) | Conteúdo |
|---|---|---|
| 0–3 | `0x30/34/38/3C` | DT/MUL dos operadores 1–4 |
| 4–7 | `0x40/44/48/4C` | TL |
| 8–11 | `0x50/54/58/5C` | AR |
| 12–15 | `0x60/64/68/6C` | D1R |
| 16–19 | `0x70/74/78/7C` | D2R |
| 20–23 | `0x80/84/88/8C` | SL/RR |
| 24–27 | `0x90/94/98/9C` | SSG-EG |
| 28 | `0xB0` | FB/ALG |
| 29 | `0xB4` | PAN/AMS/PMS |
| 30–31 | — | reservado |

- O runtime aplica o blob somando o offset do canal (`0x00` para ch1–3, `0x100` para ch4–6).
- `ymglc` deduplica presets idênticos e expande `style` → bloco `.preset` explícito.
- O catálogo de estilos vive no compilador Go; o `.ymas` e o `.bym` não dependem dele.

---

## 6. Fases e marcos

| Fase | Foco | Entregável | Esforço | Depende de |
|---|---|---|---|---|
| **F0** | Fundação | build + `ymfm` emitindo som | 1–2 d | — |
| **F1** | Especificação | `docs/FORMAT.md` dos 3 formatos | 3–4 d | F0 |
| **F2** | Frontend `.ymgl` | `ymglc`: `.ymgl` → `.ymas` | 5–7 d | F1 |
| **F3** | Assembler `.ymas` | `ymas`: `.ymas` → `.bym` | 4–6 d | F1 |
| **F4** | Runtime | `libbym` (loader + VM + timing) | 6–9 d | F1, F3 |
| **F5** | Áudio | ponte `ymfm` + reamostragem | 3–5 d | F0, F4 |
| **F6** | Instrumentos | catálogo + expansão de `style` | 3–5 d | F2 |
| **F7** | Ferramentas | `bymplay`, `bymdump`, round-trip | 3–4 d | F3, F4 |
| **F8** | QA | fuzz, sanitizers, benchmarks | 3–5 d | F2–F7 |
| **F9** | Release | SDK/documentação v0.1 | 2–4 d | F8 |

**Total:** ~30–46 dias de desenvolvimento.
Em tempo integral com paralelismo parcial: ~7–10 semanas. Em meio período: ~15–22 semanas.

### Critérios de saída por fase

- **F0:** `cmake --build` produz `bymplay`; um teste gera 1 s de áudio audível do
  `ymfm` em WAV; warnings de compilador limpos.
- **F1:** `FORMAT.md` com `.ymgl`, `.ymas`, `.bym`, endianness, limites e exemplos;
  um `.ymas` escrito à mão monta; tag `format-v0.1`.
- **F2:** `ymglc demo.ymgl -o demo.ymas` funciona; saída determinística; erros com
  linha/coluna; o `.ymas` gerado monta sem ajustes.
- **F3:** `ymas demo.ymas -o demo.bym` funciona com labels, presets e `reg`;
  goldens byte-a-byte; `bymdump` + `ymas` reproduzem o `.bym` original.
- **F4:** carrega `.bym`, executa, faz loop e rejeita arquivos malformados;
  nenhuma alocação no `render` (comprovada por teste).
- **F5:** áudio contínuo em 44.1/48 kHz, sem estalos, taxa correta, CPU medida.
- **F6:** ≥ 8 presets úteis (baixo, lead, pad, kick, snare, hat…), `style` expandido
  no `.ymas` e regressão sonora por hash.
- **F7:** `bymplay --wav` renderiza; `bymdump` gera `.ymas` legível; round-trip
  `.bym → .ymas → .bym` byte-idêntico.
- **F8:** fuzz sem crash, ASan/UBSan limpos, benchmarks registrados.
- **F9:** pacote + docs + tag `v0.1`.

### Caminho crítico

```
F0 ─► F1 ─┬─► F2 (ymglc) ──────────────┐
          └─► F3 (ymas) ─► F4 (libbym) ─┴─► F5 (áudio) ─► F8 ─► F9
                                   │
                                   └─► F7 (ferramentas/round-trip)

F6 (presets) ─► F2
```

F2 e F3 são independentes depois de F1 (ambos compartilham o pacote de encoding
e a tabela de notas). F7 pode começar assim que o assembler e o loader existirem.

---

## 7. Estratégia de testes

1. **Unitários Go — frontend:** lexer/parser/sema do `.ymgl`, timelines, merge por tick.
2. **Unitários Go — assembler:** diretivas, mnemônicos, labels, presets, operandos.
3. **Goldens `.ymgl` → `.ymas`:** diff textual (determinismo e legibilidade).
4. **Goldens `.ymas` → `.bym`:** comparação byte-a-byte.
5. **Round-trip:** `.bym → .ymas` (bymdump) `→ .bym` byte-idêntico.
6. **Equivalência:** `.ymgl` compilado vs `.ymas` escrito à mão equivalente.
7. **Goldens `.bym` → PCM:** hash das primeiras N amostras (reamostrador inteiro).
8. **Unitários C++:** loader, limites, offsets, opcodes desconhecidos, loop, timing.
9. **Fuzz:** parser `.ymgl`, parser `.ymas` e loader `.bym`.
10. **Real-time safety:** allocator instrumentado/valgrind no `render`; proibido
    lock/syscall/throw.
11. **Sanitizers:** ASan + UBSan em CI.
12. **Endianness:** teste de emissão/leitura com campos explícitos little-endian.
13. **Benchmark:** 60 s de áudio em 44.1/48 kHz, medir % de CPU e pico de memória.

---

## 8. Performance e tempo real

- Clock do chip fixo: **7 670 453 Hz**.
- Taxa nativa do YM2612: ~53 267 Hz (clock/144) → reamostrar para a taxa alvo.
- Orçamento alvo de render: **≤ 5% de um core** por instância a 48 kHz (medir, ajustar).
- Proibido no `render`: `new`, `malloc`, `std::vector::resize`, `std::string`,
  `mutex`, `iostream`, exceções, I/O de arquivo.
- Buffers internos pré-alocados em `create()`; chunking interno fixo (ex.: 512 frames).
- Estado do VM em structs POD; sem ponteiros para dados mutáveis externos.

---

## 9. Riscos e mitigações

| Risco | Impacto | Mitigação |
|---|---|---|
| Precisão de timing do `ymfm` (registradores no meio do chunk) | estalos/desafinação | segmentar `generate()` nos limites de tick; testes de timing |
| Reamostragem 53 267 → 48 000 | alias/ruído | reamostrador inteiro (linear/polifásico) + teste espectral |
| Alocação acidental no hot path | glitch em jogo | allocator instrumentado + revisão + benchmark |
| Drift em loop longo | música “atrasa” | relógio absoluto em 32.32; nunca resetar no loop |
| Divergência compilador↔runtime | áudio errado | `.bym` versionado + goldens + validador estrito |
| Duas linguagens de entrada (`.ymgl`/`.ymas`) | custo de manutenção | encoding único compartilhado; round-trip obrigatório; goldens |
| Gramática ambígua (timeline em string) | erros confusos | lexer dedicado + mensagens com coluna |
| Estéreo | o `ymfm` já entrega 2 saídas; panning via `0xB4` | fechar no `FORMAT.md` (F1) |
| Escopo crescer (DAC, PCM, portamento) | atraso | v0.1 só FM; backlog explícito |

---

## 10. Estrutura de diretórios proposta

```
YMGE/
├── AGENTS.md
├── PLANO.md
├── TODO.md
├── CMakeLists.txt
├── cmake/
├── include/bym/            # API pública (engine.hpp, format.hpp, notes.hpp)
├── src/                    # loader, vm, engine, ymfm_backend, resampler, presets
├── third_party/ymfm/       # vendorizado, commit pinado + licença
├── tools/
│   ├── bymplay/            # playback ALSA / WAV
│   └── bymbench/           # benchmark / WAV
├── compiler/               # módulo Go
│   ├── go.mod
│   ├── cmd/ymglc/          # .ymgl → .ymas
│   ├── cmd/ymas/           # .ymas → .bym
│   ├── cmd/bymdump/        # .bym → .ymas
│   └── internal/
│       ├── ymgl/           # lexer, parser, ast, sema, emit
│       ├── ymas/           # lexer, parser, ast, assembler
│       ├── bym/            # header, encoding (fonte única)
│       ├── notes/          # nome ↔ ID
│       └── presets/        # catálogo de estilos
├── examples/               # .ymgl e .ymas oficiais
├── tests/{golden,go,cpp}
└── docs/{FORMAT.md,QUICKSTART.md,AUDIO.md,adr/}
```

O `main.cpp` atual será substituído por `tools/bymplay/main.cpp` na F0.

---

## 11. Cronograma sugerido (9 semanas)

| Semana | Foco |
|---|---|
| 1 | F0 + início da F1 |
| 2 | F1 congelada + parser `.ymgl` (F2) + wrapper `ymfm` (F5) |
| 3 | emissor `.ymas` (F2) + lexer/parser `.ymas` (F3) |
| 4 | encoding/labels (F3) + loader/VM (F4) |
| 5 | timing/loop (F4) + ponte de áudio (F5) |
| 6 | presets/catálogo (F6) + integração `ymglc`→`ymas` |
| 7 | `bymplay`, `bymdump`, round-trip (F7) + QUICKSTART |
| 8 | fuzz, sanitizers, benchmarks (F8) |
| 9 | documentação, empacotamento, release v0.1 (F9) |

---

## 12. Decisões em aberto (confirmar antes da F1)

1. **Compilador em Go** (recomendado) ou C++ para toolchain única?
2. ~~**Estéreo:** panning por canal no wrapper ou mono duplicado no v0.1?~~
   **Resolvido na F0:** o `ymfm` expõe 2 saídas e o panning é feito pelo
   registrador `0xB4`; o panning por canal é o padrão.
3. **Reamostragem** interna (recomendado) ou exigir taxa nativa do chip?
4. **Presets no `.bym`** (recomendado) ou tabela embutida no runtime?
5. **Faixa de notas** C0–G6 (80 IDs) confirma a expectativa musical?
6. ~~**`ymfm`:** submódulo git ou cópia vendorizada?~~ **Resolvido na F0:**
   cópia vendorizada com commit pinado (ADR 0002).
7. **Repo:** criar no GitHub/GitLab já na F0 (CI) ou manter local por enquanto?
8. **Sintaxe do `.ymas`:** os mnemônicos propostos (`ch`, `ins`, `note`, `wait`,
   `reg`, `end`) atendem? Prefere algo mais “register-centric”?
9. **`reg` (escrita crua) no v0.1** (recomendado) ou só no v0.2?
10. **`.include` e macros no `.ymas`** ficam para o v0.2 (recomendado)?
11. **`ymglc` deve emitir `.ymas` comentado/legível** (recomendado) ou mínimo?

---

## 13. Definição de pronto do v0.1

Um usuário consegue, seguindo o `QUICKSTART.md`:

1. Escrever um `.ymgl` com metadata, instrumentos, duas trilhas e loop.
2. Rodar `ymglc song.ymgl -o song.ymas` e inspecionar/editar o assembly gerado.
3. Rodar `ymas song.ymas -o song.bym` (ou `ymglc song.ymgl --bym song.bym`).
4. Escrever uma trilha técnica diretamente em `.ymas`, sem passar pelo `.ymgl`.
5. Rodar `bymplay song.bym --wav song.wav` (ou tocar ao vivo) e ouvir a música.
6. Integrar `libbym` na engine chamando `create()` + `render()` no callback,
   com áudio estável, loopável e sem alocações no caminho quente.
7. Consultar `FORMAT.md` para entender cada linha do `.ymas` e cada byte do `.bym`.
