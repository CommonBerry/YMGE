# Áudio — emulador, reamostragem e orçamento

**Fase:** F5 (áudio integrado) · F8 (QA e benchmark final) · F9 (release v0.1.0)
**Data:** 2026-11-02 (medições F5) · 2026-11-04 (benchmark F8 e release)
**Hardware de referência:** x86_64, GCC 16.2, build `Release` (`-O3` via CMake), Ninja.

## 1. Clock e taxa nativa

| Parâmetro | Valor |
|---|---|
| Master clock do YM2612 | `7 670 453` Hz |
| Prescale interno (`DEFAULT_PRESCALE`) | `6` |
| Divisor de amostra | `clock / 144` |
| Taxa nativa de saída | `53 267,0347…` Hz |
| Saída do `ymfm` (`OUTPUTS`) | `2` canais (L/R), `int32` por amostra |

A taxa nativa **não** é 44 100 nem 48 000 Hz. O `libbym` reamostra
internamente (F5) para a taxa pedida pela engine.

## 2. Baseline medido (F0)

Comando:

```sh
./build/bymplay --tone -o /tmp/bench.wav --seconds 60
```

Um único canal FM (4 operadores, algoritmo 0, apenas o operador 4 como portador),
440 Hz, sem reamostragem:

| Medida | Valor |
|---|---|
| Áudio renderizado | 60 s (3 196 020 amostras estéreo) |
| Tempo de parede | 0,32 s (média de 3 execuções) |
| Fator de tempo real | ~186× |
| CPU de um core | **~0,54 %** |
| Pico de amostra crua (`ymfm`) | 5 860 |
| Pico após ganho `5` | 29 300 (sem clipping) |

O ganho `5` pertence apenas ao smoke test do `bymplay`; a `libbym` usa ganho
unitário (seção 5).

## 3. Orçamento alvo e medições (F5)

Medido com `bymbench`, build `Release`, 1 s de áudio por execução, 7 execuções
(melhor caso reportado):

| Cenário | Meta | Medido | Status |
|---|---|---|---|
| 1 canal FM, 48 kHz | ≤ 5 % de um core | 0,69 % (145,9× tempo real) | ✅ |
| 3 canais FM, 48 kHz | ≤ 5 % de um core | 0,75 % (132,9× tempo real) | ✅ |
| 6 canais FM, 48 kHz | ≤ 5 % de um core | 1,03 % (97,3× tempo real) | ✅ |
| 6 canais FM, 44,1 kHz | ≤ 5 % de um core | 1,03 % (97,2× tempo real) | ✅ |
| Pico de memória por instância | ≤ 64 KiB (sem o arquivo) | ~20 KiB de estado fixo | ✅ |

Comandos:

```sh
# six.ymas: seis canais FM simultâneos (pior caso)
(cd compiler && go run ./cmd/ymas ../examples/six.ymas -o /tmp/six.bym)
./build/bymbench --rate 48000 --seconds 1 --repeat 7 /tmp/six.bym
./build/bymbench --rate 44100 --seconds 1 --repeat 7 /tmp/six.bym
```

O reamostrador de 97 taps domina o custo fixo; 6 canais FM adicionam pouco
porque o `ymfm` já interpola a soma dos seis canais em uma única saída estéreo.

## 4. Regras de tempo real (reafirmadas)

No caminho de `render()` é proibido:

- `new`, `malloc`, `std::vector::resize`, `std::string`;
- `mutex`, `condition_variable`, qualquer lock;
- exceções (`throw`/`try`);
- I/O de arquivo, `printf`, `iostream`;
- alocação implícita (por exemplo `std::function` com captura).

Toda alocação acontece em `create()`. O estado da VM, do chip e do reamostrador
é composto de structs POD e buffers `std::array` de tamanho fixo. O teste
`bym_alloc` instrumenta `operator new` e confirma zero alocações em
`render`/`reset`/`set_loop`/`finished`.

## 5. Ganho e clipping

O `ymfm` normaliza internamente a soma dos seis canais para a faixa `int16`
(`(sum * 128) * 64 / (6 * 65)`). A `libbym` portanto usa **ganho unitário**
(`kOutputGain = 1`) e apenas satura por segurança.

| Arquivo | Canais | Pico 48 kHz | Pico 44,1 kHz | Clipping |
|---|---|---|---|---|
| `hello.bym` | 1 | 5 821 | 5 825 | 0 |
| `raw.bym` | 3 | 5 727 | 5 740 | 0 |
| `six.ymas` (6 notas simultâneas) | 6 | 28 909 | 28 897 | 0 |

Mesmo com seis canais em fase o pico fica abaixo de `32767`; nenhum buffer de
teste apresentou amostras saturadas.

## 6. Nota sobre a fórmula de frequência

`fnum = freq × 144 × 2²⁰ / (clock × 2^(block−1))`, com `fnum` de 11 bits
(0–2047) e `block` de 3 bits (0–7). Para A4 = 440 Hz: `block = 4`,
`fnum = 1082` (`0x43A`). Um erro inicial usou `fnum = 541`, que produz A3
(220 Hz) — corrigido e verificado por autocorrelação (440,2 Hz).

A LUT canônica de 80 notas (`C0`–`G6`) da F1 é gerada por fórmula inteira,
escolhendo o maior `fnum ≤ 2047` para melhor resolução.

## 7. Runtime `libbym` (F4)

O loader (`src/format.cpp`) valida o `.bym` sem alocar e devolve uma
`FileView` não proprietária. A `Engine` só aceita arquivos validados; o buffer
do arquivo precisa sobreviver à instância.

A VM (`src/vm.cpp`) executa as instruções de tempo zero até um `wait` ou `end`:

- `ch` só troca o canal ativo; preset e atenuação são estado por canal;
- `ins` grava os 28 registradores de operador e os dois registradores de canal
  (`0xB0`/`0xB4`), somando a atenuação apenas nos portadores do algoritmo;
- `vol` reescreve o `TL` dos portadores do preset ativo;
- `note` escreve `0xA4` (latch), `0xA0` (aplica) e o key-on em `0x28`;
- `rest` faz key-off do canal ativo;
- `reg` passa o registrador lógico de 16 bits direto para o sink.

### 7.1 Relógio sem drift

`tick = 60 / (bpm × ticks_per_beat)`. Para evitar erro acumulado, o Player
carrega o resto racional da divisão:

```
samples_per_tick = sample_rate × 60 / (bpm × ticks_per_beat)
```

A cada `wait N`, o resto anterior é somado a `N × numerador` e dividido pelo
denominador. O quociente avança a posição absoluta em amostras e o resto fica
para o próximo tick. Não há arredondamento cumulativo nem reset de tempo no
loop: o relógio só reposiciona o PC. O render segmenta a geração de áudio nos
limites exatos de cada evento.

## 8. Backend `ymfm` e reamostragem (F5)

`src/chip.cpp` implementa `detail::Chip`, que é ao mesmo tempo `RegisterSink` e
`AudioSource`:

- mantém um `ymfm::ym2612` com clock `7 670 453` Hz;
- traduz o registrador lógico `0x000..0x0FF` para a porta A (`write(0, reg)` +
  `write(1, value)`) e `0x100..0x1FF` para a porta B (`write(2, reg)` +
  `write(3, value)`);
- gera amostras nativas em blocos e as reamostra para a taxa da engine;
- preserva o estéreo real do `ymfm`: `output_data.data[0]` é esquerda e
  `data[1]` é direita. O byte `pan` do preset (índice 29) é escrito em `0xB4`,
  cujos bits 7 e 6 habilitam L/R. Não há duplicação de mono.

O `Player` chama `audio.generate` em segmentos delimitados pelos eventos, de
modo que cada escrita de registrador acontece na amostra exata do tick. Depois
de `finished()` o chip continua gerando para preservar a cauda de release.

### 8.1 Reamostrador

Passo racional exato, em ponto fixo 32.32:

```
step = (clock << 32) / (144 × output_rate)
```

A posição de saída é mantida como parte inteira (`input_index_`) mais fração de
32 bits (`phase_`), sem erro acumulado. O filtro é um FIR polifásico:

| Parâmetro | Valor |
|---|---|
| Taps | 97 (`kHalf = 48`) |
| Fases da tabela | 64 |
| Janela | Blackman |
| Coeficientes | `int16`, Q14, ganho DC unitário |
| Corte | `min(20 kHz, 0,45 × output_rate)` |
| Corte normalizado | `c = min(1, 2 × corte / taxa_nativa)` |

O buffer circular guarda 256 amostras nativas por canal; o tamanho do bloco é
derivado de `step`. Assim o FIR nunca lê fora do buffer e nenhum bloco aloca
memória. A janela de 97 taps produz uma transição de ~2 kHz em torno do corte:
a resposta medida é plana até ~19 kHz (−0,2 dB) e o stopband fica em ≈ −75 dB
acima de ~22 kHz na saída de 48 kHz.

### 8.2 DC blocker

O modelo de descontinuidade do DAC do `ymfm` deixa um viés DC persistente
(~450 LSB). Um high-pass de um polo em ~5 Hz remove esse viés sem tocar no
grave musical:

```
out[n] = in[n] - in[n-1] + pole * out[n-1]
```

`pole` é Q30; o feedback é arredondado (`+ 2^29` antes do shift) para evitar um
offset de truncamento de ~700 LSB. A primeira amostra é "primada" com o viés
corrente, evitando um estalo de partida.

## 9. Testes de áudio

`tests/cpp/audio_test.cpp` cobre:

- não-silêncio e pico dentro de `int16` em 44,1, 48 e 53 267 Hz (taxa nativa);
- fundamental de A4 ≈ 440 Hz por cruzamentos de zero (±5 Hz);
- continuidade bit-exata entre render em bloco único e em blocos irregulares
  (`1, 7, 64, 1000, 4096, …`) e na matriz de potências de dois
  (`64, 128, 256, 512, 1024, 2048, 4096`);
- loop de 30 s sem drift: o mesmo trecho renderizado em blocos de 64 e de
  4096 amostras tem hash idêntico e `finished()` continua falso;
- panning: preset só-esquerda e só-direita com razão de energia > 10:1;
- ausência de clipping e média DC pequena.

`tests/cpp/golden_audio_test.cpp` fecha a cadeia ponta a ponta: os `.bym`
gerados a partir de `examples/*.ymgl` são renderizados por 3 s a 48 kHz e o
hash FNV-1a do PCM é comparado com `tests/golden/pcm.txt`. O lado Go
(`TestGoldenChain`) garante que `.ymgl → .ymas → .bym` continua byte-idêntico.
Regenere os dois lados com `scripts/update-goldens.sh`.

`bym_vm` verifica o trace de registradores e que a `Engine` deixa de ser muda;
`bym_alloc` garante zero alocação no caminho quente, inclusive em 20 s de loop
contínuo. A suíte completa passa também sob ASan/UBSan
(`scripts/sanitize.sh`) e os parsers/loader têm alvos de fuzz nativos
(`scripts/fuzz.sh`).

## 10. Benchmark final (F8)

**Comando:**

```sh
./build/bymbench --rate R --seconds 60 --repeat 5 \
  tests/golden/the-xenons-ruins.bym
```

Build `Release` (`-O3`), GCC 16.2, x86_64. A peça completa tem 4 837 bytes,
6 canais, 13 presets e 91,45 s por passagem; o benchmark mede os primeiros
60 s de cada execução.

| Taxa | Melhor tempo | Tempo real | CPU de um core | Amostras/s |
|---|---|---|---|---|
| 44 100 Hz | 849,2 ms | 70,7× | 1,42 % | 3 048 536 |
| 48 000 Hz | 864,1 ms | 69,4× | 1,44 % | 3 292 274 |
| 53 267 Hz (nativa) | 863,2 ms | 69,5× | 1,44 % | 3 655 177 |

O custo é dominado pelo reamostrador de 97 taps e fica praticamente constante
entre as três taxas (variação < 2 %): a geração nativa do `ymfm` acontece
sempre em 53 267 Hz e o FIR trabalha por amostra de saída. A meta de
**≤ 5 % de um core** é cumprida com folga de ~3,5× no pior caso (6 canais FM,
peça completa).

O `--wav` do `bymplay` para a peça inteira (91,45 s) fica em ~66× tempo real;
a diferença para o `bymbench` é o custo de escrita do WAV e a passagem única
sem aquecimento.
