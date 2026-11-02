# ADR 0001 — Pipeline de três formatos

**Status:** aceito
**Data:** 2026-11-02

## Contexto

O projeto precisa atender dois públicos: desenvolvedores de jogos sem
conhecimento musical (que querem escrever timelines simples) e desenvolvedores
avançados (que querem controle técnico sobre o YM2612). Um único formato de
entrada obrigaria um dos dois a trabalhar em um nível errado de abstração.

## Decisão

Adotar três formatos em camadas:

```
.ymgl (alto nível) ──► ymglc ──► .ymas (assembly) ──► ymas ──► .bym (bytecode)
```

- `.ymgl` é a linguagem amigável, com `metadata`, `instruments`, `track` e
  `play`.
- `.ymas` é a linguagem técnica real do projeto: texto legível e editável,
  diretivas, mnemônicos, labels e presets explícitos. É entrada de primeira
  classe e também saída (`bymdump`).
- `.bym` é o único contrato com o runtime.

O `ymglc` **não emite bytes**: ele emite `.ymas`. O `ymas` é a única
implementação do encoding. `ymglc --bym` é apenas uma conveniência que chama o
assembler in-process.

## Consequências

- Um dev avançado pode ignorar o `.ymgl` e escrever `.ymas` diretamente.
- O round-trip `.bym → .ymas → .bym` é possível e vira teste obrigatório.
- Há dois parsers a manter, mas ambos compartilham o pacote de encoding e a
  tabela de notas, evitando divergência.
- O `.ymas` é autossuficiente: nenhum catálogo externo é necessário no runtime.
