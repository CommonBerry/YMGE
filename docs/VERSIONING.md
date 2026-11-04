# Versionamento

YMGE tem **três versões independentes**. Confundi-las é a principal fonte de
incompatibilidade, então cada uma tem uma regra própria.

| Versão | Onde aparece | Valor atual | Fonte da verdade |
|---|---|---|---|
| Release (ferramentas + `libbym`) | `ymglc --version`, `ymas --version`, `bym::version()` | `0.1.0` | `compiler/internal/version/VERSION` |
| Formato `.ymas` | diretiva `.format N` | `1` | `docs/FORMAT.md` |
| Formato `.bym` | byte 4 do header + magic | `1` / `BYM1` | `include/bym/format.hpp`, `compiler/internal/bym` |

O arquivo `compiler/internal/version/VERSION` é lido pelo CMake (para
`libbym`) e embutido pelo Go (`//go:embed`), então as duas metades do toolchain
nunca divergem. Para lançar uma versão, edite **apenas** esse arquivo e
atualize o `CHANGELOG.md`.

---

## 1. Versão de release (SemVer)

`MAJOR.MINOR.PATCH`, conforme [SemVer 2.0.0](https://semver.org/):

- **PATCH** — correção de bug sem mudança de formato nem de comportamento
  observável. Correções de áudio que mudam o PCM intencionalmente também sobem
  PATCH, com os goldens regenerados.
- **MINOR** — funcionalidade nova e compatível: novos presets/styles, novos
  mnemônicos que arquivos antigos não usam, melhorias de ferramentas.
- **MAJOR** — quebra de API C++, mudança de semântica de execução ou mudança
  incompatível de formato.

Enquanto a versão for `0.x`, a API ainda é considerada instável: um MINOR pode
conter mudanças de API, mas **nunca** muda o formato sem subir a versão de
formato correspondente.

---

## 2. Formato `.ymas`

- A primeira diretiva é `.format N`; o `ymas` rejeita versões que não conhece.
- Adições compatíveis (por exemplo, um novo mnemônico opcional) **não** mudam
  `N`: arquivos antigos continuam montando e arquivos novos falham em
  assemblers antigos com erro claro.
- Mudança na sintaxe existente, na semântica de tempo ou nos operandos exige
  `N+1`. O assembler mantém o caminho da versão anterior quando a mudança for
  grande o suficiente para justificar suporte duplo.

## 3. Formato `.bym`

- Magic `BYM1`, `version = 1`, header little-endian de 36 bytes.
- `libbym` 0.1.x aceita **somente** `version 1` e rejeita 0, 2, 255 e qualquer
  outro valor com `LoadError::version`.
- Adicionar um preset ou style não muda o formato: presets são dados.
- Novo opcode, mudança de layout, de offsets ou de semântica exige `version 2`
  **e** novo magic (`BYM2`). O loader antigo continua disponível para jogos já
  publicados; o novo loader pode aceitar as duas versões durante a transição.
- Campos multibyte são sempre little-endian, independentemente do host.

## 4. Matriz de compatibilidade

| Release | `.ymas` | `.bym` | `libbym` lê |
|---|---|---|---|
| `0.1.x` | `1` | `1` (`BYM1`) | `1` |
| `0.2.x` (planejado) | `1` | `1` (`BYM1`) | `1` |
| `1.0.0` (futuro) | `1` | `1` (`BYM1`) | `1` |

Uma release `0.2` que introduza um opcode novo deve subir o formato para
`BYM2`; a tabela acima só vale enquanto o formato não mudar.

---

## 5. Como preparar uma release

1. Edite `compiler/internal/version/VERSION`.
2. Atualize `CHANGELOG.md` com a data e a lista de mudanças.
3. Rode o checklist de [`docs/RELEASE.md`](docs/RELEASE.md).
4. Gere o pacote com `scripts/package.sh`.
5. Crie a tag anotada `vX.Y.Z` no commit da release.
