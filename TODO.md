# TO-DO — YMGL / YMAS / BYM

**Plano de referência:** `PLANO.md`
**Versão:** v0.2 — inclui o assembler `.ymas`; fases renumeradas em relação à v0.1
**Legenda:** `P0` bloqueante · `P1` essencial para o v0.1 · `P2` desejável · `S/M/L` tamanho
**Como usar:** marque os itens conforme conclui; não renumere IDs (são referência estável).

## Próximos 3 passos

- [x] Executar **T0.1–T0.8** (repo + build + `ymfm` fazendo som)
- [x] Confirmar as decisões em aberto da seção 12 do `PLANO.md` (`.ymas`, estéreo, `reg`)
- [x] Fechar **T1.1–T1.10** (`docs/FORMAT.md` + `docs/NOTES.md` + exemplos + tag `format-v0.1`)
- [x] Implementar **F3** (`ymas`: `.ymas` → `.bym`)
- [x] Implementar **F2** (`ymglc`: `.ymgl` → `.ymas`)
- [x] Implementar **F3** (`ymas`: `.ymas` → `.bym`)
- [x] Implementar **F4** (`libbym`) — loader, VM, timing, loop, zero alocação
- [x] Implementar **F5** (ponte `ymfm` + reamostragem + testes de áudio)
- [x] Implementar **F7** (`bymplay`, `bymdump`, round-trip, scripts e quickstart)

## Bloqueios de decisão (antes da F1)

- [x] `.ymas` com os mnemônicos propostos (`ch`, `ins`, `note`, `wait`, `reg`, `end`) + `vol`
- [x] `reg` (escrita crua) entra no v0.1
- [x] `.include`/macros ficam para o v0.2
- [x] Estéreo: panning por canal (via registrador `0xB4`)
- [x] `ymglc` emite `.ymas` comentado/legível

---

## F0 — Fundação

**Objetivo:** repositório versionado, build organizado e `ymfm` comprovadamente emitindo áudio.

- [x] **T0.1** `git init`, `.gitignore` (`cmake-build-*`, `.idea/`, binários) — `P0` `S`
- [x] **T0.2** Reestruturar `CMakeLists.txt`: lib `bym` (STATIC), `bymplay`, `bymdump`, `enable_testing()` — `P0` `M`
- [x] **T0.3** Substituir `main.cpp` template por `tools/bymplay/main.cpp` — `P0` `S`
- [x] **T0.4** Vendorizar `ymfm` em `third_party/ymfm` (commit pinado + licença + target CMake) — `P0` `M`
- [x] **T0.5** Smoke test: `bymplay --tone` gera 1 s de áudio do `ymfm` em WAV — `P0` `M`
- [x] **T0.6** Definir orçamento de performance e medir baseline de CPU — `P1` `S`
- [x] **T0.7** Script `scripts/ci.sh` (configure + build + `ctest` + smoke) — `P2` `M`
- [x] **T0.8** Criar `docs/` e registrar ADRs iniciais (0001–0003) — `P1` `S`

**Saída:** `cmake --build` limpo, WAV audível gerado, targets separados.

---

## F1 — Especificação dos 3 formatos

**Objetivo:** congelar `.ymgl`, `.ymas` e `.bym` antes de implementar em paralelo.

- [x] **T1.1** `docs/FORMAT.md`: gramática `.ymgl` (EBNF + tokens de timeline) — `P0` `M`
- [x] **T1.2** `docs/FORMAT.md`: `.ymas` (diretivas, mnemônicos, labels, presets, regras) — `P0` `L`
- [x] **T1.3** `docs/FORMAT.md`: layout `.bym` (header 36 B, seções, offsets, endianness, versão) — `P0` `M`
- [x] **T1.4** Definir semântica temporal (tick, BPM, resolução, note-on/off 0 tick, `wait`, pausa) — `P0` `S`
- [x] **T1.5** Definir faixa de 80 notas e LUT `(block, fnum)`; gerar tabela de referência — `P0` `M`
- [x] **T1.6** Definir blob de preset (32 bytes) e packing dos campos `.ymas` → registradores — `P0` `M`
- [x] **T1.7** Definir limites e erros de validação (tamanho, canais, presets, labels, offsets) — `P0` `S`
- [x] **T1.8** Atualizar `AGENTS.md` com o fluxo `.ymgl → .ymas → .bym` — `P0` `S`
- [x] **T1.9** Escrever 2 `.ymas` à mão (`hello`, `raw` com `reg`) e validar o encoding mentalmente — `P1` `M`
- [x] **T1.10** Revisão cruzada e tag `format-v0.1` — `P1` `S`

**Saída:** `FORMAT.md` congelado; nenhuma implementação depende de suposições.

---

## F2 — Frontend `ymglc` (`.ymgl` → `.ymas`)

**Objetivo:** linguagem amigável vira assembly legível, determinístico e com bons erros.

- [x] **T2.1** `compiler/go.mod`, `cmd/ymglc`, flags `-o`, `--bym`, `--check`, `--dump` — `P0` `S`
- [x] **T2.2** Lexer `.ymgl`: tokens, strings, números, notas, comentários, linha/coluna — `P0` `M`
- [x] **T2.3** AST + parser de `metadata`, `instruments`, `track <nome>`, `play` — `P0` `L`
- [x] **T2.4** Validação semântica: referências, canais 1–6, instrumentos, BPM, timelines — `P0` `M`
- [x] **T2.5** Expansão de timelines em eventos por canal (nota/pausa/sustain/barra) — `P0` `M`
- [x] **T2.6** Merge de canais/trilhas por tick + compressão em waits — `P0` `L`
- [x] **T2.7** Resolver `style` → preset explícito (bloco `.preset` com valores crus) — `P0` `M`
- [x] **T2.8** Emissor `.ymas`: diretivas, labels, `ch/ins/note/rest/wait/end`, comentários — `P0` `L`
- [x] **T2.9** Conveniência `--bym`: chamar o assembler in-process (depende de T3.10) — `P1` `M`
- [x] **T2.10** Erros com linha/coluna e exit codes distintos — `P1` `S`
- [x] **T2.11** Testes unitários table-driven (lexer/parser/sema/emit) — `P0` `L`
- [x] **T2.12** Goldens `.ymgl` → `.ymas` (diff textual) — `P0` `M`
- [x] **T2.13** Garantir determinismo (ordem de mapas, sem timestamps) — `P1` `S`
- [x] **T2.14** Garantir que todo `.ymas` emitido monta sem edição manual — `P0` `M`

**Saída:** `ymglc examples/demo.ymgl -o demo.ymas` funciona; goldens verdes.

---

## F3 — Assembler `ymas` (`.ymas` → `.bym`)

**Objetivo:** assembly técnico vira bytecode válido, com labels, presets e round-trip.

- [x] **T3.1** `cmd/ymas`, flags `-o`, `--dump`, `--check`, `--version` — `P0` `S`
- [x] **T3.2** Lexer `.ymas`: comentários, strings, números dec/hex, labels, notas — `P0` `M`
- [x] **T3.3** Parser de diretivas, mnemônicos e blocos `.preset`/`opN` — `P0` `L`
- [x] **T3.4** Packing dos campos de preset → blob de 32 bytes — `P0` `M`
- [x] **T3.5** Duas passadas: calcular offsets de labels e do stream — `P0` `L`
- [x] **T3.6** Encoding de opcodes + header LE + tabela de presets + offsets — `P0` `L`
- [x] **T3.7** Validar `.entry`, `.loop_point`, `.channels`, nota/preset/wait — `P0` `M`
- [x] **T3.8** Implementar `reg` (escape hatch `0x0A`) — `P1` `S`
- [x] **T3.9** Erros com linha/coluna e exit codes distintos — `P1` `S`
- [x] **T3.10** Pacote interno `bym` como **fonte única** do encoding (usado por `ymas` e `ymglc --bym`) — `P0` `M`
- [x] **T3.11** Testes unitários table-driven (lexer/parser/assembler) — `P0` `L`
- [x] **T3.12** Goldens `.ymas` → `.bym` byte-a-byte — `P0` `M`
- [x] **T3.13** Determinismo e rejeição clara de entradas inválidas — `P0` `S`
- [x] **T3.14** Testar `ins` por nome e por ID; presets duplicados — `P1` `S`
- [ ] **T3.15** Implementar `.db` (bytes crus) como escape hatch — `P2` `S`

**Saída:** `ymas demo.ymas -o demo.bym` funciona; goldens e round-trip verdes.

---

## F4 — Runtime `libbym`

**Objetivo:** carregar, validar e executar `.bym` com timing correto e zero alocação no render.

- [x] **T4.1** Headers públicos `include/bym/{format,engine,notes}.hpp` — `P0` `S`
- [x] **T4.2** Loader/validador: magic, versão, bounds, offsets, `file_size`, opcodes — `P0` `M`
- [x] **T4.3** VM: PC, canal ativo, preset ativo, volume, rest, wait, loop, EOF — `P0` `L`
- [x] **T4.4** Relógio 32.32: ticks → amostras sem drift, loop sem resetar tempo — `P0` `M`
- [x] **T4.5** LUT `constexpr` nota → `(block, fnum)` + key-on/key-off — `P0` `M`
- [x] **T4.6** Aplicação de preset com offset de canal (`0x00`/`0x100`) — `P0` `M`
- [x] **T4.7** Volume/atenuação nos operadores portadores (máscara por algoritmo) — `P0` `M`
- [x] **T4.8** Suporte ao opcode `0x0A` (raw register write) — `P1` `S`
- [x] **T4.9** `Engine`: `create/reset/render/set_loop/finished`, buffers pré-alocados — `P0` `L`
- [x] **T4.10** Testes: trace de registradores, timing, loop, arquivos malformados — `P0` `L`
- [x] **T4.11** Teste de zero alocação no `render` (allocator instrumentado/valgrind) — `P0` `M`
- [x] **T4.12** Fuzz do loader (truncado/aleatório) sem crash — `P1` `M`
- [x] **T4.13** Benchmark de render (frames/s, % de CPU) — `P1` `S`
- [ ] **T4.14** Fachada C ABI (`bym_*`) — `P2` `M`

**Saída:** `.bym` toca do início ao fim e em loop; render realtime-safe comprovado.

---

## F5 — Integração `ymfm` e áudio

**Objetivo:** PCM int16 estéreo contínuo na taxa alvo, com registradores no instante certo.

- [x] **T5.1** Wrapper `Chip` (`ym2612`, clock `7670453`) + `ymfm_interface` — `P0` `M`
- [x] **T5.2** Escrita de registradores segmentada nos limites de tick — `P0` `M`
- [x] **T5.3** Conversão da saída do chip para `int16` estéreo (headroom/clipping) — `P0` `M`
- [x] **T5.4** Decidir e implementar estéreo/panning (mono duplicado ou pan por canal) — `P1` `M`
- [x] **T5.5** Reamostrador fixed-point 53 267 Hz → 44 100/48 000 Hz — `P0` `M`
- [x] **T5.6** Testes de taxa/qualidade (sem alias audível) e continuidade (sem estalo) — `P1` `M`
- [x] **T5.7** Medir CPU por 1 s de áudio em 48 kHz — `P1` `S`
- [ ] **T5.8** Validação auditiva (“hello beep” + primeiro `.ymgl` real) — `P1` `S`

**Saída:** áudio estável e afinado; orçamento de CPU dentro da meta.

---

## F6 — Instrumentos e presets

**Objetivo:** catálogo FM utilizável por quem não entende de síntese.

- [x] **T6.1** Catálogo inicial (baixo, lead, pad, órgão, kick, snare, hat, metal) — `P0` `L`
- [x] **T6.2** Validador de patch (faixas de registradores, operadores, algoritmo) — `P1` `M`
- [x] **T6.3** `ymglc`: `style` → bloco `.preset` explícito, dedupe — `P0` `M`
- [x] **T6.4** Presets explícitos no `.ymgl` (`algo`, `fb`, `ops`) — `P2` `M`
- [x] **T6.5** Regressão sonora por hash de amostras — `P1` `S`
- [x] **T6.6** Testar os presets em músicas de exemplo — `P1` `M`

**Saída:** ≥ 8 presets aprovados; `style` funcionando de ponta a ponta.

---

## F7 — Ferramentas e fluxo de trabalho

**Objetivo:** ciclo escrever → compilar → montar → ouvir → depurar rápido.

- [x] **T7.1** `bymplay`: tocar `.bym` (ALSA/miniaudio) — `P1` `M`
- [x] **T7.2** `bymplay --wav`: render offline (taxa, duração, repetições de loop) — `P0` `M`
- [x] **T7.3** `bymdump`: disassembler `.bym` → `.ymas` legível — `P1` `L`
- [x] **T7.4** Teste de round-trip `.bym → .ymas → .bym` byte-idêntico — `P0` `M`
- [x] **T7.5** `ymglc --check` (só valida) e `--dump` (AST/eventos) — `P2` `S`
- [x] **T7.6** Scripts/tarefas (`scripts/build.sh`, `test.sh`, `render.sh`) — `P1` `S`
- [x] **T7.7** `docs/QUICKSTART.md` com os dois caminhos (`.ymgl` e `.ymas`) — `P1` `M`

**Saída:** fluxo completo documentado e reproduzível em uma máquina limpa.

---

## F8 — QA, robustez e performance

**Objetivo:** confiança para o runtime rodar dentro de um jogo.

- [x] **T8.1** Goldens ponta a ponta `.ymgl → .ymas → .bym → hash PCM` — `P0` `M`
- [x] **T8.2** Fuzz contínuo (parser `.ymgl`, parser `.ymas`, loader `.bym`) — `P1` `M`
- [x] **T8.3** ASan/UBSan no CI + varredura de warnings — `P0` `M`
- [x] **T8.4** Teste de endianness (emissão/leitura com campos LE explícitos) — `P1` `S`
- [x] **T8.5** Rejeição clara de `.bym` de versão futura/antiga — `P1` `S`
- [x] **T8.6** Matriz de taxas (44 100/48 000/nativa) e buffers (64–4096) — `P1` `M`
- [x] **T8.7** Teste de longa duração/loop infinito (sem drift, sem vazamento) — `P1` `M`
- [x] **T8.8** Benchmark final e registro do orçamento no `docs/AUDIO.md` — `P1` `S`

**Saída:** zero crash em fuzz, sanitizers limpos, números de performance registrados.

---

## F9 — Release v0.1 / SDK

- [x] **T9.1** Versionamento semântico do formato, do `.ymas` e da lib — `P1` `S`
- [x] **T9.2** Empacotamento: `ymglc`/`ymas` (Linux/macOS/Windows), `libbym` estática + headers — `P1` `M`
- [x] **T9.3** README + QUICKSTART + FORMAT + AUDIO — `P0` `M`
- [x] **T9.4** Exemplos oficiais (mínimo 3, incluindo um `.ymas` manual) — `P1` `M`
- [x] **T9.5** Checklist de release, changelog e tag `v0.1.0` — `P1` `S`
- [x] **T9.6** Roadmap v0.2 — `P2` `S`

**Saída:** um dev externo consegue usar o SDK seguindo apenas a documentação.

---

## Backlog pós-v0.1

- [ ] `.include` e macros no `.ymas`
- [ ] Nota com `block`/`fnum` explícitos (microtonal/detune)
- [ ] Portamento, vibrato, arpejo e detune
- [ ] LFO / AMS / PMS por instrumento
- [ ] Canal 6 em modo DAC + samples PCM
- [ ] `call/ret` no bytecode (reuso de trechos, arquivos menores)
- [ ] Compressão opcional do `.bym`
- [ ] Música com múltiplos movimentos / troca de faixa em runtime
- [ ] Fachada C ABI e bindings (Godot/Unity)
- [ ] Editor web de `.ymgl`/`.ymas` com preview
- [ ] Ferramenta de importação de patches (`.tfi`, `.vgi`, `.dmp`)

---

## Critérios de aceite do v0.1

- [x] `ymglc` compila os exemplos sem warnings, com saída determinística
- [x] Todo `.ymas` emitido pelo `ymglc` monta sem edição manual
- [x] Um `.ymas` escrito à mão (com `reg`) monta e toca
- [x] `bymdump` + `ymas` reproduzem o `.bym` byte-a-byte
- [x] `libbym` renderiza 60 s de áudio sem alocação, lock ou estalo
- [x] Loop infinito sem drift perceptível
- [x] CPU ≤ 5% de um core por instância a 48 kHz (medido)
- [x] Loader rejeita 100% dos casos do corpus de fuzz
- [x] ASan/UBSan limpos e CI verde
- [x] Documentação permite uso ponta a ponta sem contato com os autores

---

## Riscos ativos (acompanhar semanalmente)

- [x] Validar segmentação de `ymfm` por tick (risco de estalo) — dono: F5
- [x] Validar reamostragem 53 267 → 48 000 (risco de alias) — dono: F5
- [x] Confirmar zero-alloc no render em build Release — dono: F4
- [x] Evitar drift compilador↔runtime via goldens — dono: F2/F3/F8
- [x] Evitar divergência entre `ymglc` e `ymas` (encoding único) — dono: F3
- [x] Fechar decisões de estéreo/panning antes de F6 — dono: F1
