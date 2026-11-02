# ADR 0003 — Áudio em tempo real com zero alocação

**Status:** aceito
**Data:** 2026-11-02

## Contexto

O `libbym` roda dentro do callback de áudio da engine do jogo, uma thread com
prazo rígido. Alocação, locks ou I/O nesse caminho causam glitches e, em
plataformas com GC ou allocator lento, travadas imprevisíveis.

## Decisão

- Toda alocação, parsing de `std::string` e I/O acontecem em `Engine::create()`
  e no carregamento do `.bym`.
- `render(int16_t*, uint32_t)` não aloca, não trava, não lança exceções e não
  faz I/O.
- Buffers internos são `std::array` de tamanho fixo, definidos em tempo de
  compilação. O chunking interno usa um tamanho fixo (ex.: 512 frames).
- O estado da VM é feito de structs POD; nenhum ponteiro para dados mutáveis
  externos.
- Nenhuma exceção atravessa a fronteira pública; erros são retornados por
  código/struct.

## Consequências

- O loader pode ser mais lento e verboso, porque valida tudo antes de liberar a
  engine para o áudio.
- O tamanho máximo de uma música e de um buffer fica limitado por constantes do
  header; documentado em `FORMAT.md`.
- Um teste com allocator instrumentado (F4) prova a ausência de alocação no
  `render`, e o benchmark da F8 registra o custo por amostra.
