# THE XENON'S RUINS — Main Theme

> **Licença:** os materiais desta composição são **Source Available** e não
> estão cobertos pela licença MIT do restante do YMGE. O uso é permitido
> apenas dentro do projeto YMGE; não é permitido reutilizar a composição em
> outros projetos nem em forks. Veja
> [`LICENSE-THE-XENONS-RUINS.md`](../LICENSE-THE-XENONS-RUINS.md).

Composição original para o chip **YM2612** (Sega Mega Drive / Genesis), escrita
em `.ymgl` e entregue no pipeline do projeto:

```
examples/the-xenons-ruins.ymgl
        │  ymglc
        ▼
     .ymas  (presets explícitos, autossuficiente)
        │  ymas
        ▼
     .bym   (bytecode para libbym)
```

O arquivo-fonte é [`examples/the-xenons-ruins.ymgl`](../examples/the-xenons-ruins.ymgl).
Este documento registra as decisões musicais e técnicas da peça.

---

## 1. Ficha da composição

| Item | Valor |
|---|---|
| Título | **The Xenon's Ruins - Main Theme** |
| Tom | **D maior**, com coloração de E maior (II) e C maior (♭VII) |
| Tempo | **138 BPM** |
| Métrica | **4/4** |
| Grade rítmica | `ticks_per_beat = 4` → 1 token = 1 semicolcheia, 16 ticks por compasso |
| Compassos | **52** (intro 8 + tema 8 + variação 8 + desenvolvimento 8 + vínculo 8 + clímax 8 + outro 4) |
| Duração total | ≈ **90,4 s** |
| Loop | `loop: theme` — a intro toca uma vez; o loop tem **44 compassos** (≈ 76,5 s) |
| Canais | **6 canais FM** (sem DAC) |
| Presets usados | **13** imagens de preset distintas |
| Tamanho do `.bym` | **4 837 bytes** |
| Pico renderizado | **24 433 / 32 767** (≈ 74,6% de fundo de escala) |
| Custo de CPU | ≈ **1,36% de um core** a 48 kHz (73,7× tempo real) |

A peça foi concebida desde o início para seis vozes FM. Não há camadas,
_samples_ ou efeitos externos: tudo o que soa vem de operadores FM do YM2612.

---

## 2. Estrutura e harmonia

| Seção | Compassos | Progressão | Função dramática |
|---|---:|---|---|
| **Intro** | 1–8 | Bm – Bm – Gmaj7 – Gmaj7 – D – D – Asus4 – A | Mistério, espaço, primeira visão da tecnologia Xenon; pads, arpejo esparso, drone de baixo e rufar de caixa |
| **Tema** | 9–16 | D – E – C#m7 – F#m – Bm – Gmaj7 – Em7 – A | Identidade da franquia; melodia principal sobre base completa |
| **Variação** | 17–24 | D – E – C#m7 – F#m – Bm – Gmaj7 – Em7 – A7 | O tema ganha peso com segundo lead uma oitava abaixo e bumbo |
| **Desenvolvimento** | 25–32 | Em7 – A7 – D – Bm7 – Em7 – A7 – Cmaj7 – A7 | Sequência e energia; arpejo em semicolcheias e coloração de ♭VII (C maior) |
| **Vínculo** | 33–40 | Gmaj7 – Bm7 – Em7 – A – Gmaj7 – F#m7 – Bm7 – A | Heiwa e Hasu: momento warmer e reflexivo, sem percussão, três pads e lead suave |
| **Clímax** | 41–48 | D – E – C#m7 – F#m – Bm – Gmaj7 – Em7 – A7 | Retorno do tema com arranjo completo e harmonia em sextas |
| **Outro** | 49–52 | D – Gmaj7 – A – D | Resolução; repete o motivo inicial e pousa em D |

O centro tonal é **D maior**. A peça evita a cadência heroica previsível:
o **E maior** no segundo compasso do tema funciona como dominante secundária
(II), puxando a música para frente, e o **Cmaj7** no desenvolvimento abre uma
janela de wonder/mistério (♭VII) sem escurecer a atmosfera.

---

## 3. Estrutura melódica

O motivo-assinatura aparece nos primeiros quatro compassos do tema:

```
F#4  A4  D5   C#5  B4  A4
```

É um arpejo ascendente de D maior (F#–A–D) seguido de descida por graus
conjuntos (C#–B–A). O ritmo — colcheia, colcheia, semínima, colcheia,
colcheia, semínima — dá o impulso de descoberta sem recorrer a fanfarras.

- **Compassos 9–12 (pergunta):** o motivo sobe até E5 e desce até A4.
- **Compassos 13–16 (resposta):** o motivo reaparece em Bm/Gmaj7/Em7 e
  termina em um salto ascendente A4–B4–C#5–D5–E5–F#5, que funciona como
  chamada para o loop.
- **Variação:** a melodia é dobrada uma oitava abaixo por um segundo lead,
  criando o timbre "dois leads" típico do Mega Drive.
- **Desenvolvimento:** o motivo é sequenciado sobre Em7–A7–D–Bm7; o
  Cmaj7 introduz C natural e prepara o retorno.
- **Vínculo:** a melodia desce e respira em notas longas (D5–B4–G4 etc.),
  com o órgão respondendo em terceras/quintas.
- **Clímax:** o tema retorna com uma segunda voz em sextas abaixo e arpejo
  em semicolcheias.
- **Outro:** o primeiro compasso do tema é reafirmado e a peça resolve em
  D5 sustentado.

### Relação com os protagonistas

- **Heiwa** (contido, preciso): melodia principal, fraseado claro, lead
  brilhante e centrado.
- **Hasu** (energia, calor): arpejos em movimento, órgão de apoio, percussão
  e a segunda voz que aparece na variação e no clímax.
- **A parceria:** a seção *Vínculo* coloca lead suave e órgão em diálogo,
  sem hierarquia; o clímax junta as duas vozes em sextas.

---

## 4. Instrumentos FM

O `ymglc` expande cada alias em um bloco `.preset` explícito. O `.ymas`
resultante é autossuficiente e não consulta o catálogo de estilos.

| Alias | Papel | Origem | Algoritmo | FB | Pan | Caráter |
|---|---|---|---:|---:|---|---|
| `lead` | Melodia principal | `bright_lead` | 0 | 4 | Centro | 4 operadores em série, brilho e ataque imediato |
| `warm_lead` | Melodia do vínculo | preset explícito | 0 | 3 | Centro | Ataque mais lento (AR 20–22) e modulação atenuada; mais doce |
| `organ` | Contracanto / guias harmônicos | `organ` | 7 | 0 | Centro | Aditivo, estável, bom para terceras e quintas |
| `arp_left` | Arpejo | preset explícito | 0 | 3 | Esquerda (2) | Pluck com carrier atenuado (TL 8) para ficar atrás do lead |
| `arp_right` | Arpejo | preset explícito | 0 | 3 | Direita (1) | Mesmo patch, pan oposto, para movimentação estéreo |
| `pad_left` | Pad | preset explícito | 4 | 2 | Esquerda (2) | Ataque lento, AMS/PMS 1, textura larga |
| `pad_right` | Pad | preset explícito | 4 | 2 | Direita (1) | Mesmo patch, pan oposto |
| `pad_center` | Pad | `pad` | 4 | 2 | Centro | Preenche a quinta do acorde no vínculo |
| `bass` | Baixo FM | `heavy_bass` | 4 | 6 | Centro | Fundamental + oitava/quinta, com pegada |
| `kick` | Bumbo | `kick` | 7 | 7 | Centro | Percussão FM grave |
| `snare` | Caixa / tom | `snare` | 7 | 7 | Centro | Usada também como kit híbrido (C2 = tom, C3 = caixa) |
| `hihat` | Chimbal | `hihat` | 7 | 7 | Centro | Pulso metálico de colcheias |
| `metal` | Acento metálico | `metal` | 7 | 5 | Centro | Sino/clangor para a intro e o acorde final |

As definições completas de `dt`, `mul`, `tl`, `ar`, `d1r`, `d2r`, `sl`, `rr`
e `ssg` estão no próprio `.ymgl` e no `.ymas` gerado. Todos os valores foram
validados contra as faixas de registrador do YM2612 (`E_RANGE` / `E_PRESET`).

---

## 5. Alocação de canais

| Seção | ch1 | ch2 | ch3 | ch4 | ch5 | ch6 |
|---|---|---|---|---|---|---|
| Intro | lead (entra no compasso 5) | pad L | arpejo R | pad R | baixo | caixa (rufo) |
| Tema | lead | órgão | arpejo L | pad R | baixo | chimbal |
| Variação | lead | lead (oitava abaixo) | arpejo R | pad L | baixo | bumbo |
| Desenvolvimento | lead | órgão (stabs) | arpejo L (16ths) | pad R | baixo | kit híbrido de caixa |
| Vínculo | warm_lead | órgão | pad L | pad R | baixo | pad centro |
| Clímax | lead | lead (sextas abaixo) | arpejo R (16ths) | pad R | baixo | bumbo |
| Outro | lead | órgão | arpejo R | pad R | baixo | metal |

Não há troca de instrumento dentro de um mesmo canal na mesma seção: cada
track tem uma função fixa por canal. Isso mantém o `.ymas` previsível e
facilita a depuração.

---

## 6. Percussão e DAC

A peça **não usa DAC**: o contrato atual do `.bym` não possui opcode de
sample, e o canal 6 é usado como canal FM de percussão. Isso mantém a
composição reproduzível apenas com os seis canais FM.

No desenvolvimento, o preset de caixa toca **C2** (tom grave, quase bumbo)
nas cabeças de tempo e **C3** (caixa) nos contratempos, criando um kit
híbrido em um único canal. No clímax, o bumbo assume o canal 6 para dar peso
sem tirar vozes da harmonia.

---

## 7. Loop e reprodução

```sh
# Gerar .ymas legível
./build/ymglc examples/the-xenons-ruins.ymgl -o /tmp/xenon.ymas

# Montar o .bym
./build/ymas /tmp/xenon.ymas -o /tmp/xenon.bym

# Ou em um passo
./build/ymglc --bym examples/the-xenons-ruins.ymgl -o /tmp/xenon.bym

# Renderizar 95 s com loop para WAV estéreo 16-bit
./build/bymbench --seconds 95 --repeat 1 --loop --wav /tmp/xenon.wav /tmp/xenon.bym
```

O ponto de loop é o label `theme` (compasso 9). A intro existe para a primeira
apresentação; em um jogo, o loop retorna direto ao tema principal, o que evita
repetir a introdução a cada ciclo.

---

## 8. Validação

- `ymglc --check examples/the-xenons-ruins.ymgl` → OK.
- `ymas --check` no `.ymas` gerado → OK.
- `.bym`: 4 837 bytes, 6 canais, 13 presets.
- Render de 95 s a 48 kHz: pico **24 433**, **73,7× tempo real**, **1,36%**
  de um core.
- RMS por seção (L/R), mostrando o arco dinâmico:

| Seção | RMS L | RMS R |
|---|---:|---:|
| Intro | 3 312 | 3 485 |
| Tema | 4 397 | 4 561 |
| Variação | 5 406 | 5 316 |
| Desenvolvimento | 4 438 | 4 534 |
| Vínculo | 5 033 | 4 965 |
| Clímax | 5 335 | 5 859 |
| Outro | 4 068 | 4 688 |

O pico abaixo de 25 000 deixa headroom para mixagem no jogo e para o
reamostrador do runtime.

---

## 9. Restrições respeitadas

- Seis canais FM, quatro operadores por canal, sem camadas externas.
- Nenhuma melodia copiada de Sonic ou de outra franquia; o motivo é original.
- Sem estética 8-bit: a instrumentação é FM, com envelopes, feedback e
  algoritmos do YM2612.
- Sem percussão sampleada, sem estética steampunk/clockwork.
- A peça é otimista e expansiva, mas mantém o mistério das ruínas Xenon.
- O arranjo não sobrecarrega as seis vozes: cada instrumento tem uma função.

---

## 10. Próximos passos musicais

- Auditar os timbres no emulador e ajustar TL/pan dos pads e do arp se
  necessário.
- Criar variações de zona (Seaside Domes, Crystal Caves, Old Machines) a
  partir do mesmo motivo.
- O round-trip `.bym → .ymas → .bym` desta peça já é validado pelo teste
  `TestRoundTripCompiledYmgl` e pode ser inspecionado com:
  `./build/bymdump xenon.bym -o volta.ymas && ./build/ymas volta.ymas -o volta.bym`.
