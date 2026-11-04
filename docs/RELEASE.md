# Checklist de release

Use este roteiro para publicar uma versão do YMGE. Ele assume uma árvore
limpa e a identidade Git configurada.

## 1. Pré-requisitos

- [ ] `compiler/internal/version/VERSION` contém a versão alvo (`X.Y.Z`).
- [ ] `CHANGELOG.md` tem a seção `[X.Y.Z]` com data e mudanças.
- [ ] `docs/VERSIONING.md` foi revisado se o formato mudou.
- [x] `LICENSE` (MIT), `LICENSE-THE-XENONS-RUINS.md` (Source Available) e
      `third_party/ymfm/LICENSE` (BSD-3-Clause) existem e estão referenciados
      no README.
- [ ] `git status` está limpo.

## 2. Qualidade

```sh
# Go + CTest + exemplos
./scripts/test.sh

# Warnings-as-errors, go test -race e ASan/UBSan
./scripts/ci.sh

# Fuzz curto (aumente FUZZTIME para uma varredura longa)
FUZZTIME=30s ./scripts/fuzz.sh
```

- [ ] `go vet` e `gofmt -l .` limpos.
- [ ] CTest 100% (10 testes no v0.1.0).
- [ ] Sanitizers sem erros nem leaks.
- [ ] Fuzz sem crash e sem achados novos.
- [ ] Goldens inalterados (ou diff revisado e intencional).

## 3. Compatibilidade e áudio

```sh
# Round-trip byte-idêntico
(cd compiler && go test ./... -run 'RoundTrip|Golden')

# Matriz de taxas e buffers, loop de 30 s e zero-alloc
ctest --test-dir build -R 'bym_audio|bym_alloc|bym_golden' --output-on-failure

# Benchmark final (registrar em docs/AUDIO.md se mudar)
./build/bymbench --rate 48000 --seconds 60 --repeat 5 \
  tests/golden/the-xenons-ruins.bym
```

- [ ] `.bym → .ymas → .bym` byte-idêntico para todos os exemplos.
- [ ] Loader rejeita versões, offsets e opcodes inválidos.
- [ ] 30 s de loop sem drift; 20 s de loop com zero alocações.
- [ ] CPU ≤ 5 % de um core por instância a 48 kHz.

## 4. Pacote SDK

```sh
./scripts/package.sh
```

- [ ] `dist/ymge-X.Y.Z-<os>-<arch>.tar.gz` criado.
- [ ] O pacote contém `bin/`, `lib/libbym.a`, `lib/libymfm.a`,
      `include/bym/`, `examples/`, `docs/`, `README.md`, `CHANGELOG.md`,
      `VERSION`, `LICENSE`, `LICENSE-THE-XENONS-RUINS.md` e
      `LICENSE-ymfm.txt`.
- [ ] `bin/ymglc --version`, `bin/ymas --version` e `bin/bymdump --version`
      imprimem `X.Y.Z`.
- [ ] Um programa externo compila e linka só com o pacote:

```sh
STAGE=dist/ymge-X.Y.Z-<os>-<arch>
cat > /tmp/sdk_smoke.cpp <<'EOF'
#include <cstdint>
#include <cstdio>
#include "bym/engine.hpp"
#include "bym/version.hpp"

int main ()
{
  std::printf ("libbym %s\n", bym::version ());
  return 0;
}
EOF
c++ -std=c++20 -I"$STAGE/include" /tmp/sdk_smoke.cpp \
    -L"$STAGE/lib" -lbym -lymfm -o /tmp/sdk_smoke
/tmp/sdk_smoke
```

- [ ] O smoke test imprime a versão correta.
- [ ] `bymplay --wav` do pacote gera um WAV válido a partir de um exemplo.

## 5. Matriz de plataformas

O runtime C++ é nativo; rode o checklist em cada plataforma (ou use um
toolchain cruzado correspondente). Os binários Go podem ser cross-compilados
com `GOOS`/`GOARCH`.

| Plataforma | Arquitetura | Como gerar |
|---|---|---|
| Linux | x86_64, arm64 | `./scripts/package.sh` |
| macOS | arm64, x86_64 | `./scripts/package.sh` |
| Windows | x86_64 | `./scripts/package.sh` em MSYS2/MinGW |

- [ ] Linux x86_64
- [ ] Linux arm64 (se houver hardware/CI)
- [ ] macOS arm64 (se houver hardware/CI)
- [ ] Windows x86_64 (se houver hardware/CI)

## 6. Tag e publicação

```sh
git add -A
git commit -m "release: vX.Y.Z"
git tag -a vX.Y.Z -m "YMGE vX.Y.Z"
git show vX.Y.Z --stat
```

- [ ] Commit da release criado.
- [ ] Tag anotada `vX.Y.Z` aponta para esse commit.
- [ ] `dist/*.tar.gz` anexado à release (se houver remote).
- [ ] `git push origin master --tags` (quando houver remote).
- [ ] Anúncio com link para `QUICKSTART` e `CHANGELOG`.
