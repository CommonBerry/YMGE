# Áudio — baseline e orçamento

**Fase:** F0 (fundação)
**Data:** 2026-11-02
**Hardware de referência:** x86_64, GCC 16.2, build `Release` (`-O3` via CMake), Ninja.

## 1. Clock e taxa nativa

| Parâmetro | Valor |
|---|---|
| Master clock do YM2612 | `7 670 453` Hz |
| Prescale interno (`DEFAULT_PRESCALE`) | `6` |
| Divisor de amostra | `clock / 144` |
| Taxa nativa de saída | `53 267` Hz (arredondada) |
| Saída do `ymfm` (`OUTPUTS`) | `2` canais (L/R), `int32` por amostra |

A taxa nativa **não** é 44 100 nem 48 000 Hz. O `libbym` vai reamostrar
internamente (F5) para a taxa pedida pela engine; medir o custo do reamostrador
faz parte da F5.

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

Saída do `bymplay`:

```
render: 330.11 ms (181.8x realtime)
render: 318.74 ms (188.2x realtime)
render: 322.85 ms (185.8x realtime)
```

## 3. Orçamento alvo

| Cenário | Meta | Status F0 |
|---|---|---|
| 1 canal FM, taxa nativa | ≤ 1 % de um core | 0,54 % ✅ |
| 6 canais FM, taxa nativa | ≤ 5 % de um core (estimativa linear) | a medir na F4/F5 |
| 6 canais + reamostragem 48 kHz | ≤ 5 % de um core | a medir na F5 |
| Pico de memória por instância | ≤ 64 KiB (sem o buffer do arquivo) | a medir na F4 |

O custo escala aproximadamente com o número de canais ativos; o buffer de
renderização e o reamostrador adicionam overhead fixo. A meta de 5 % será
revisada com dados da F5.

## 4. Regras de tempo real (reafirmadas)

No caminho de `render()` é proibido:

- `new`, `malloc`, `std::vector::resize`, `std::string`;
- `mutex`, `condition_variable`, qualquer lock;
- exceções (`throw`/`try`);
- I/O de arquivo, `printf`, `iostream`;
- alocação implícita (por exemplo `std::function` com captura).

Toda alocação acontece em `create()`. O estado da VM é composto de structs POD e
buffers `std::array` de tamanho fixo.

## 5. Ganho e clipping

O `ymfm` entrega somas cruas que podem passar de `int16`. O `bymplay` usa
`kOutputGain = 5` no smoke test para caber em `int16` sem clipping. O ganho
definitivo será parte do mixer do `libbym` (F5), com headroom medido em música
real de 6 canais, não em um único tom.

## 6. Nota sobre a fórmula de frequência

`fnum = freq × 144 × 2²⁰ / (clock × 2^(block−1))`, com `fnum` de 11 bits
(0–2047) e `block` de 3 bits (0–7). Para A4 = 440 Hz: `block = 4`,
`fnum = 1082` (`0x43A`). Um erro inicial usou `fnum = 541`, que produz A3
(220 Hz) — corrigido e verificado por autocorrelação (440,2 Hz).

A LUT canônica de 80 notas (`C0`–`G6`) da F1 vai gerar `(block, fnum)` por
fórmula inteira, escolhendo o maior `fnum ≤ 2047` para melhor resolução.
