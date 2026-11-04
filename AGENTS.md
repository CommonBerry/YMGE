# YMGL & BYM Audio Ecosystem — Agent System Prompt & Guidelines

Este documento serve como a **diretriz e contexto mestre** para agentes de IA (LLMs) que auxiliam no desenvolvimento do ecossistema de áudio **YMGL/BYM**. Ele define os escopos dos componentes, os formatos de arquivo e os padrões de codificação estritos que devem ser seguidos de forma autônoma.

---

## 🚀 1. Visão Geral do Sistema

O objetivo deste projeto é permitir que desenvolvedores de jogos sem conhecimento musical criem trilhas sonoras retrô para o chip **YM2612** (Sega Genesis / Mega Drive) usando sintaxe amigável de programação.

O ecossistema é dividido em três formatos e quatro ferramentas:
1. **`.ymgl` (Yamaha Music Generation Language):** Linguagem de script baseada em texto (estilo YAML/JSON + Timelines) para humanos escreverem músicas.
2. **`.ymas` (YM Assembly):** Linguagem técnica intermediária, legível e editável, que descreve diretamente canais, presets, notas e esperas. É o contrato técnico real do projeto.
3. **`ymglc` (Frontend):** CLI que lê `.ymgl` e gera `.ymas`. Nunca emite bytes de `.bym`.
4. **`ymas` (Assembler):** CLI que lê `.ymas` e gera o binário estático e minúsculo `.bym`.
5. **`libbym` (Runtime Engine):** Biblioteca nativa em **C++20** que roda dentro da engine do jogo, decodifica o `.bym` em tempo real e alimenta o emulador **ymfm (MAME)** para renderizar o áudio Stereo (16-bit, PCM).

O fluxo é `.ymgl → .ymas → .bym → libbym`. Quem precisa de controle total
escreve `.ymas` diretamente, sem passar pelo `.ymgl`. O contrato com o runtime
é sempre o `.bym`.

---

## 🛠️ 2. Componentes e Tecnologias

Seu trabalho como Agente deve respeitar estritamente as tecnologias escolhidas para cada escopo:

* **Compilador (`ymglc`):** Pode ser desenvolvido em Go para performance e facilidade de manutenção
* **Core / Runtime (`libbym`):** Deve ser **C++ Puro** (C++20).
    * **Proibido:** Alocações dinâmicas de memória (`std::vector::resize`, `new`, `malloc`) dentro do loop de renderização crítica de áudio.
    * **Emulador Embutido:** `ymfm` (da equipe do MAME), configurado com o clock original do chip YM2612 (**7,67 MHz** / `7670453` Hz).

---

## 📄 3. Especificação dos Formatos (Contratos Globais)

### 3.1. Sintaxe do Arquivo `.ymgl`
O parser do compilador deve aceitar a seguinte estrutura macro de texto:
* **`metadata {}`**: Configurações globais (BPM/Tempo, Título).
* **`instruments {}`**: Aliases de canais baseados em strings de estilos pré-definidos (ex: `@baixo: { style: "heavy_bass" }`).
* **`track <nome> {}`**: Agrupamento de canais. Dentro de cada canal, as notas e pausas são declaradas como strings simulando uma *timeline* (ex: `"C3 - - - G3 . . ."`).
* **`play {}`**: Bloco controlador de fluxo usando comandos de execução únicos (`run:`) ou infinitos (`loop:`).

### 3.2. Sintaxe do Arquivo `.ymas`
O `.ymas` é a linguagem técnica de primeira classe. Estrutura:
* **Diretivas de cabeçalho:** `.format 1`, `.bpm`, `.ticks_per_beat`, `.loop`,
  `.loop_point`, `.entry`, `.channels`.
* **`.preset NOME { ... }`**: preset FM explícito (`algo`, `fb`, `pan`, `ams`,
  `pms`, `op1`–`op4` com `dt`, `mul`, `tl`, `ar`, `d1r`, `d2r`, `sl`, `rr`, `ssg`).
* **Labels:** `nome:` em linha própria.
* **Mnemônicos:** `ch`, `ins`, `vol`, `note`, `rest`, `wait`, `reg`, `end`.
* **Tempo:** `note` e `rest` custam 0 ticks; todo avanço é explícito via
  `wait N` (1–126 ticks por instrução).

O `ymglc` expande `style` em `.preset` explícito e funde as timelines por tick.
O `.ymas` é autossuficiente: o assembler não consulta catálogo de estilos.

### 3.3. Estrutura Binária do Arquivo `.bym` (Bytecode)
O arquivo gerado deve ser o menor possível e lido sequencialmente em streaming.
Header de 36 bytes, little-endian, magic `"BYM1"`, versão `1`. Instruções base:
* `0x01` a `0x06`: Seleção/Troca de Canal Ativo do YM2612.
* `0x07` + id: aplica preset; `0x08` + atenuação: volume.
* `0x0A` + registrador LE16 + valor: escrita crua (escape hatch).
* `0x10` a `0x5F`: IDs de Notas Musicais mapeadas para os blocos de frequência (F-Numbers) do YM2612.
* `0x00`: Comando de pausa / silêncio (*Rest*).
* `0x81` a `0xFE`: Controle de Tempo Dinâmico (`0x80 + X` = Aguardar X ticks antes da próxima instrução). Evita o dump de bytes nulos em notas longas.
* `0xFF`: Marcador de fim de arquivo / Instrução de retorno para ponto de Loop.

Os três contratos completos estão em `docs/FORMAT.md`; a tabela de notas está
em `docs/NOTES.md`.

---

## 🤖 4. Instruções e Regras para o Agente

Ao receber tarefas para gerar, refatorar ou corrigir códigos deste projeto, você **deve** obedecer aos seguintes mandamentos:

### ⚠️ Regras de Ouro de Performance (Áudio em Tempo Real)
1. **Zero Garbage Collection / Zero Alloc:** O método `render_audio(int16_t* buffer, int num_samples)` será invocado milhares de vezes por segundo na Thread de Áudio prioritária do jogo. Nunca use `std::vector` dinâmico ou loops complexos de busca de strings dentro desse escopo. Use vetores pré-alocados de tamanho estático (`std::array`) no cabeçalho das classes.
2. **Abstração Baseada em Look-Up Tables (LUTs):** O chip YM2612 exige o envio de dois registradores para definir uma nota (`F-Number` e `Block/Oitava`). O compilador deve traduzir strings como `"C3"` em constantes numéricas brutas, ou o runtime deve usar tabelas estáticas `constexpr` indexadas pelo ID da nota para fazer a escrita direta nos registradores de forma imediata.

### 💻 Padrão de Injeção de Código
* **Nomes Claros:** Mantenha as nomenclaturas fiéis aos registradores originais do YM2612 caso precise interagir com os operadores FM (ex: `Key On/Off`, `Feedback`, `Algorithm`, `Detune`, `Total Level`).
* **C++ Moderno e Limpo:** Prefira passagem de parâmetros por referência constante (`const &`) e gerencie escopos com `std::unique_ptr` apenas na inicialização do sistema de áudio.

### 🧪 Diretrizes de Teste
* Sempre que alterar o compilador, certifique-se de que a saída binária gerada mantém a consistência de bytes (*Endianness Check*) para garantir que um jogo rodando em arquiteturas diferentes (x86_64, ARM, etc.) leia o `.bym` da mesma forma.

---

## 🎯 5. Próximos Passos Imediatos para Desenvolvimento

Caso o usuário solicite um avanço autônomo, priorize a árvore de tarefas abaixo:
1. ~~Fechar `docs/FORMAT.md` (F1)~~ — concluído.
2. ~~Implementar `ymglc` e `ymas` com fonte única de encoding~~ — concluído.
3. ~~Desenhar a ponte C++ entre o `.bym` e os `m_chip->write()` do `ymfm`~~ — concluído.
4. ~~Garantir round-trip `.bym ↔ .ymas` e zero alocação no `render()`~~ — concluído (F7).
5. Avançar **F8** (QA, robustez e performance): sanitizers, fuzz contínuo,
   endianness, matriz de taxas e benchmark final.

## 6. Code Design
Use a formatação de código do projeto GNU