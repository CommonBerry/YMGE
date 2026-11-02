# ADR 0002 — `ymfm` vendorizado e pinado

**Status:** aceito
**Data:** 2026-11-02

## Contexto

O runtime precisa de um emulador de YM2612 fiel. As opções eram submódulo git,
`FetchContent` da branch principal ou cópia vendorizada.

## Decisão

Vendorizar o `ymfm` em `third_party/ymfm`, com o commit
`81aec25ccbb98f4873a255f7551ac4dadac59b4a` registrado em
`third_party/ymfm/UPSTREAM.txt`, junto com `LICENSE` e `README.md` originais.

O build compila o `ymfm` como target `STATIC` próprio, com `-w` e includes
marcados como `SYSTEM`, para que warnings de terceiros não poluam o build do
projeto.

## Consequências

- Build reproduzível e offline; nenhuma dependência de rede no CI.
- Atualizações são explícitas: trocar a cópia e o `UPSTREAM.txt` no mesmo
  commit, rodando os goldens de áudio.
- O repositório carrega o código de terceiros (tamanho aceitável: apenas `src/`).
- Licença e atribuição preservadas no próprio diretório.
