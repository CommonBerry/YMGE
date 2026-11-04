# Roadmap v0.2

O v0.1.0 fecha o ciclo `.ymgl → .ymas → .bym → libbym` com ferramentas,
goldens, fuzz, sanitizers e SDK. O v0.2 amplia **expressividade musical**,
**tamanho de arquivo** e **integração com engines**, sem quebrar o contrato
`.bym` v1 existente.

Prioridades: **P0** bloqueia o v0.2 · **P1** desejável · **P2** se houver tempo.

---

## 1. Linguagem de autoria (P0)

| Item | Descrição | Impacto |
|---|---|---|
| `.include` | incluir trechos `.ymas` reutilizáveis | organização de músicas grandes |
| Macros | `%define`/`%macro` com parâmetros | menos repetição de presets e padrões |
| Labels em `.ymgl` | nomear trechos e reutilizar em `run`/`loop` | fluxo musical mais claro |
| Diagnósticos | linha/coluna e sugestão de correção em erros | curva de aprendizado |

**Saída:** um `.ymas` grande pode ser dividido em arquivos e reutilizado sem
copiar e colar; erros apontam o token exato.

## 2. Expressividade musical (P0)

| Item | Descrição |
|---|---|
| Portamento | deslize de frequência entre notas |
| Vibrato | LFO de pitch por instrumento |
| Arpejo | troca rápida de notas dentro de um tick |
| Detune | desafinação por operador e por canal |
| `block`/`fnum` explícitos | microtonalidade e efeitos de frequência |
| LFO / AMS / PMS | profundidade de vibrato/tremolo no preset |

**Saída:** leads e pads com articulação; pelo menos um exemplo oficial usando
portamento e vibrato.

## 3. Timbre e samples (P1)

- Canal 6 em modo DAC com samples PCM (kick/snare/hat reais).
- Importação de patches `.tfi`, `.vgi` e `.dmp` para `.preset`.
- Banco de presets versionado e testado por hash de PCM.

**Saída:** bateria sampleada no canal 6 e um conversor de patch documentado.

## 4. Bytecode e runtime (P1)

- `call`/`ret` no `.bym` para reutilizar trechos (arquivos menores).
- Compressão opcional do `.bym` (retrocompatível: flag no header).
- Troca de faixa/movimento em runtime sem recriar a `Engine`.
- Facade C ABI (`bym_engine_create`, `bym_engine_render`, …).
- Bindings Godot 4 e Unity (via C ABI).

**Saída:** ABI C estável, exemplo de integração Godot e `.bym` menor em pelo
menos 20 % em músicas com repetição.

## 5. Ferramentas (P1/P2)

- Editor web de `.ymgl`/`.ymas` com preview no navegador (WASM).
- `bymplay --seek`, `--from`, `--to` e visualização de canais.
- `bymbench` com perfil por canal/registrador.
- CI público (GitHub Actions) para Linux, macOS e Windows.

**Saída:** editor online funcional e CI verde nas três plataformas.

## 6. SDK e distribuição (P1)

- `pkg-config` (`bym.pc`) e `find_package(bym)` no pacote.
- Pacotes `.deb`/`.rpm`/Homebrew (P2).
- Versionamento independente do formato documentado e testado.

**Saída:** um projeto externo consome `libbym` com duas linhas de CMake ou
`pkg-config`.

---

## Não-objetivos do v0.2

- Substituir o `ymfm` por um emulador próprio.
- Suportar chips além do YM2612 (YM2151, YM3812, …).
- Streaming de áudio em tempo real de samples externos.
- GUI nativa pesada; o foco continua em texto + CLI + SDK pequeno.

## Critérios de saída do v0.2

- [ ] `.include` e macros funcionam e estão documentados no `FORMAT.md`.
- [ ] Portamento, vibrato e arpejo com exemplo oficial.
- [ ] Canal 6 DAC com pelo menos um sample e teste de áudio.
- [ ] ABI C com exemplo de integração.
- [ ] Formato `.bym` v1 continua carregando arquivos do v0.1.0.
- [ ] CI nas três plataformas e pacote SDK publicado.
