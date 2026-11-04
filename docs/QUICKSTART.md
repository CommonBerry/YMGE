# QUICKSTART — do texto ao áudio

Este guia mostra o ciclo completo **escrever → compilar → montar → ouvir →
depurar** em uma máquina limpa, pelos dois caminhos de autoria:

```
.ymgl ──ymglc──► .ymas ──ymas──► .bym ──libbym/bymplay──► alto-falante ou WAV
                     ▲
                     └──────── bymdump ──────── .bym
```

O contrato com o runtime é sempre o `.bym`. Quem quer controle total escreve
`.ymas` diretamente e pula o `ymglc`.

---

## 1. Requisitos

- CMake ≥ 3.20 e compilador C++20 (GCC ou Clang)
- Go ≥ 1.22 (para `ymglc`, `ymas` e `bymdump`)
- ALSA (`libasound2-dev`) para tocar ao vivo; sem ela, use `--wav`

Opcional: Ninja (`-G Ninja`) para builds mais rápidos.

---

## 2. Build em um comando

```sh
./scripts/build.sh
```

O script compila as ferramentas Go e o runtime C++ no diretório `build/`:

```
build/ymglc     .ymgl -> .ymas (e .bym com --bym)
build/ymas      .ymas -> .bym
build/bymdump   .bym  -> .ymas legível
build/bymplay   toca .bym ao vivo ou gera WAV
build/bymbench  mede CPU e gera WAV
build/libbym.a  runtime para embutir no jogo
```

Variáveis úteis: `BUILD_DIR` (padrão `build/`) e `BUILD_TYPE` (padrão
`Release`).

### Pacote SDK

Para distribuir o runtime e as ferramentas sem o código-fonte:

```sh
./scripts/package.sh
# dist/ymge-0.1.0-linux-x86_64.tar.gz
```

The archive is relocatable and contains `bin/`, `lib/libbym.a`,
`lib/libymfm.a`, `include/bym/`, `examples/`, `docs/`, `README.md`,
`CHANGELOG.md`, `VERSION`, `LICENSE`, `LICENSE-THE-XENONS-RUINS.md` e
`LICENSE-ymfm.txt`.
Um projeto externo compila com:

```sh
c++ -std=c++20 -I/pacote/include jogo.cpp \
    -L/pacote/lib -lbym -lymfm -o jogo
```

O script empacota a plataforma atual (rode-o em Linux, macOS e Windows para
gerar cada arquivo). Os binários Go também podem ser cross-compilados
separadamente com `GOOS`/`GOARCH`; o runtime C++ precisa ser compilado
nativamente. A matriz de plataformas e o checklist completo estão em
[`RELEASE.md`](RELEASE.md).

---

## 3. Caminho A — música em `.ymgl`

Crie `minha-musica.ymgl`:

```yaml
metadata {
  title: "Minha Música"
  bpm: 140
  ticks_per_beat: 4
  loop: true
}

instruments {
  bass: { style: "heavy_bass" }
  lead: { style: "bright_lead" }
}

track main {
  ch1 { instrument: bass, notes: "C2 - - - G1 - - - | A#1 - - - C2 - - -" }
  ch2 { instrument: lead, notes: "C4 . E4 . G4 - - - | F4 . A4 . C5 - - -" }
}

play {
  loop: main
}
```

Valide, compile e ouça:

```sh
./build/ymglc --check minha-musica.ymgl
./build/ymglc --bym minha-musica.ymgl -o minha-musica.bym

# Ao vivo (Ctrl+C para parar; arquivos com loop tocam para sempre)
./build/bymplay minha-musica.bym

# Ou renderize para WAV
./build/bymplay --wav minha-musica.wav minha-musica.bym
```

`--wav` sem `--seconds` renderiza **uma passagem** do início ao fim, mesmo que
o arquivo tenha flag de loop. Para renderizar um trecho em loop:

```sh
./build/bymplay --wav trecho.wav --seconds 30 --loop minha-musica.bym
```

Para inspecionar o `.ymas` gerado:

```sh
./build/ymglc minha-musica.ymgl --dump | less
```

### Script de render

```sh
./scripts/render.sh minha-musica.ymgl
# gera sandbox/out/minha-musica.bym e sandbox/out/minha-musica.wav

./scripts/render.sh --seconds 60 --loop -o /tmp/trecho.wav minha-musica.ymgl
```

---

## 4. Caminho B — música em `.ymas`

O `.ymas` é autossuficiente: presets explícitos, labels e esperas em ticks.
Crie `minha-musica.ymas`:

```ymas
.format 1
.bpm 140
.ticks_per_beat 4
.loop off
.channels 1

.preset lead {
  algo 0
  fb 4
  pan 3
  op1 { dt 0, mul 1, tl 127, ar 31, d1r 8, d2r 4, sl 2, rr 8, ssg 0 }
  op2 { dt 0, mul 1, tl 127, ar 31, d1r 8, d2r 4, sl 2, rr 8, ssg 0 }
  op3 { dt 0, mul 1, tl 127, ar 31, d1r 8, d2r 4, sl 2, rr 8, ssg 0 }
  op4 { dt 0, mul 1, tl 0,   ar 31, d1r 8, d2r 4, sl 2, rr 8, ssg 0 }
}

.entry start
start:
  ch 1
  ins lead
  note C4
  wait 4
  rest
  wait 2
  note E4
  wait 4
  rest
  wait 2
  note G4
  wait 8
  rest
  end
```

Valide, monte e toque:

```sh
./build/ymas --check minha-musica.ymas
./build/ymas minha-musica.ymas -o minha-musica.bym
./build/bymplay minha-musica.bym
```

Lembre da semântica temporal: `note` e `rest` custam **0 ticks**; todo avanço
é explícito com `wait N` (1–126). O contrato completo está em
[`FORMAT.md`](FORMAT.md).

---

## 5. Depurar com `bymdump` e round-trip

`bymdump` reconstrói um `.ymas` legível a partir do bytecode. É a forma mais
direta de ver o que o compilador realmente emitiu:

```sh
./build/bymdump minha-musica.bym | less

# Salvar e remontar
./build/bymdump minha-musica.bym -o /tmp/volta.ymas
./build/ymas /tmp/volta.ymas -o /tmp/volta.bym
cmp minha-musica.bym /tmp/volta.bym && echo "round-trip idêntico"
```

O round-trip `.bym → .ymas → .bym` é byte-idêntico para todos os exemplos do
repositório e é coberto por teste automatizado (`go test ./...`).

O `bymdump` também aceita `--check` para validar o cabeçalho e o stream sem
gerar texto.

---

## 6. Testes e CI local

```sh
./scripts/test.sh       # build + go test + ctest + valida exemplos
./scripts/ci.sh         # build com -Werror, -race e ASan/UBSan
./scripts/fuzz.sh       # fuzz dos parsers .ymgl/.ymas e do loader .bym
./scripts/sanitize.sh   # AddressSanitizer + UBSan isolados
./scripts/package.sh    # gera o pacote SDK em dist/

# Atalhos individuais
ctest --test-dir build --output-on-failure
(cd compiler && go test ./...)
./build/bymplay --tone -o /tmp/tone.wav --seconds 1
```

Os goldens de `tests/golden` cobrem a cadeia inteira: o Go compara os bytes
`.ymgl → .ymas → .bym` e o `bym_golden_test` compara o hash FNV-1a do PCM
renderizado. Depois de uma mudança intencional de formato ou áudio, regenere-os
com `./scripts/update-goldens.sh` e revise o diff.

---

## 7. Problemas comuns

| Sintoma | Causa / solução |
|---|---|
| `bymplay` diz que foi compilado sem ALSA | instale `libasound2-dev` e recompile; ou use `--wav` |
| `--loop with --wav requires --seconds N` | loop offline precisa de duração explícita |
| WAV de um arquivo com loop termina cedo | comportamento padrão: uma passagem; use `--seconds … --loop` |
| `note` sem som | confira `ch` e `ins` antes da nota e o `tl` dos operadores carregadores |
| `E_PRESET` ao montar | todos os operadores carregadores estão com `TL 127` (silêncio total) |
| `E_ENTRY` / `E_LOOP_POINT` | os offsets precisam apontar para o início de uma instrução |

---

## 8. Próximos passos

- [`FORMAT.md`](FORMAT.md): especificação de `.ymgl`, `.ymas` e `.bym`
- [`NOTES.md`](NOTES.md): tabela de notas e F-Numbers
- [`AUDIO.md`](AUDIO.md): emulador, reamostragem e orçamento de CPU
- [`../examples/`](../examples): músicas completas e `.ymas` escrito à mão
