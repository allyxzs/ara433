<div align="center">
  <img src="assets/logo.svg" width="820" alt="ARA 433 — Inventário">
  <p><strong>🗄️ Cada componente, com sua ficha.</strong></p>
  <p>SBOM local em Go (só biblioteca padrão): inventaria os componentes de um projeto
  a partir dos manifestos e lockfiles que já estão no disco — versão, licença declarada,
  origem direta/transitiva quando o arquivo permite saber — e aponta o que está
  sem licença declarada ou sem versão fixa. Sem rede, sem registro consultado.</p>
  <p>
    <img alt="Go 1.22" src="https://img.shields.io/badge/Go-1.22-00ADD8">
    <img alt="Testes" src="https://img.shields.io/badge/testes-24%2F24-brightgreen">
    <img alt="Porta" src="https://img.shields.io/badge/web-127.0.0.1%3A4330-6b472a">
    <img alt="Licença MIT" src="https://img.shields.io/badge/licen%C3%A7a-MIT-blue">
  </p>
  <img src="assets/demo.gif" width="820" alt="Demo do ARA 433 Inventário: armário de fichário de museu com gavetas de madeira e puxadores de latão; a gaveta do npm abre, fichas pautadas com número de tombo sobem e recebem o carimbo de procedência">
</div>

## O que é

O **Inventário** é o ARA 433 da família 4xx (ferramentas de dev locais e privadas).
Ele responde, com fichas: **o que entrou neste projeto, em que versão, com que licença
declarada e por qual porta** (direto, transitivo ou origem desconhecida)? É inventário
e procedência — diferente do ARA 402, que pesa a árvore e caça duplicatas.

A interface é um **arquivo de museu**: armário de madeira com cornija, placa de latão
gravada, etiqueta de prateleira presa com percevejos e **gavetas de fichário** com
porta-etiqueta e puxador de latão — uma por ecossistema, mais a do acervo todo.
Abrir uma gaveta mostra as **fichas pautadas** dos componentes, cada uma com
**número de tombo** (`433.014`), margem vermelha e **carimbo rotacionado**:
verde `PROCEDÊNCIA OK`, vermelho `SEM LICENÇA`, âmbar `SEM VERSÃO FIXA`.
A consulta é uma papeleta pautada: escreva a pasta, carimbe `INVENTARIAR`,
busque na gaveta, filtre só pendências e baixe o SBOM.

## Valores reais da demo

A demo é uma **coleção-exemplo embutida e determinística** (manifestos sintéticos
que passam pelos mesmos parsers do scan real): os mesmos números em qualquer máquina.
São as âncoras conferidas pelos testes e pelo gráfico:

| Medida | Valor |
| --- | --- |
| Componentes fichados | **19** (npm 8 · Go 3 · PyPI 4 · Cargo 4) |
| Origem | **10 diretos · 5 transitivos · 4 de origem desconhecida** (Cargo) |
| Licença declarada | **7/19** (só o lock do npm declara; 12 sem licença no arquivo) |
| Versão fixa | **17/19** (flask `>=3.0` e pacote-sem-versao ficam de fora) |
| Fichas completas (licença + versão fixa) | **36,84%** |
| Arquivos lidos | `package.json`, `package-lock.json`, `go.mod`, `requirements.txt`, `Cargo.lock` |
| Veredito | “Acervo inventariado, mas a procedência pede conferência ficha a ficha.” |

![Print do arquivo de museu da demo](assets/print.png)

![Gráfico gerado da demo](assets/grafico.svg)

## Como rodar

Requer **Go 1.22+**. Nada para instalar além disso (zero dependências: só a
biblioteca padrão).

```sh
./bin/ara433 demo                  # inventário da coleção-exemplo embutida
./bin/ara433 demo --json           # idem, relatório em JSON
./bin/ara433 demo --sbom           # idem, documento SBOM em JSON
./bin/ara433 scan ~/meu-projeto    # inventaria os manifestos locais da pasta
./bin/ara433 scan . --sbom         # SBOM do projeto atual, pronto para arquivar
./bin/ara433 serve                 # arquivo de museu em http://127.0.0.1:4330
./bin/ara433 grafico               # regenera assets/grafico.svg
./bin/ara433 help                  # ajuda
```

Na primeira chamada o lançador `bin/ara433` compila o binário (cache em
`bin/.ara433-bin`, fora do Git) e executa a partir do seu diretório atual,
então caminhos relativos de `scan` funcionam como esperado.

Atalhos pelo `Makefile` (com TABs, como manda o figurino):
`make test`, `make demo`, `make serve`, `make grafico`, `make assets`, `make check`.

## O subconjunto lido (documentado, sem chute)

O scan procura estes arquivos na pasta indicada e em subpastas rasas
(profundidade ≤ 3), fora de `node_modules/`, `vendor/` e pastas ocultas:

| Arquivo | O que entra na ficha |
| --- | --- |
| `package.json` | `dependencies`/`devDependencies`/`optional`/`peer` como **diretos**; especificação `^`/`~` = sem versão fixa |
| `package-lock.json` | `packages` (v2/v3) e `dependencies` legado (v1): versão resolvida, licença declarada; direto × transitivo cruzando com o `package.json` |
| `go.mod` | `require` em bloco ou linha; `// indirect` = **transitivo** |
| `requirements.txt` | cada linha como **direto**; `==x.y.z` = fixa, `>=`/sem especificação = não fixa; opções e comentários ignorados |
| `Cargo.lock` | `[[package]]` nome/versão; origem **desconhecida** (quem é direto mora no `Cargo.toml`, fora do subconjunto) |

Manifesto e lockfile do mesmo componente são **fundidos numa ficha só**
(a versão resolvida e a licença do lock vencem a especificação do manifesto).
Versões resolvidas distintas do mesmo nome viram fichas separadas — duplicata
de verdade não é escondida.

## O SBOM

`--sbom` (ou `GET /api/sbom`, ou o botão `BAIXAR SBOM ↓`) gera um documento JSON
em **formato próprio, inspirado em CycloneDX, sem prometer conformidade** com a
especificação: `bomFormat: "ARA433-SBOM"`, `specVersion: "1.0"`, número de série
`urn:ara433:<projeto>`, componentes com `bom-ref` pelo tombo, licenças declaradas,
escopo (direto/transitivo/desconhecido), versão fixa ou não, arquivo-fonte e flags
(`sem-licenca`, `sem-versao-fixa`, `sem-versao`). É determinístico — sem relógio:
o mesmo inventário gera o mesmo documento, byte a byte.

## API

Servidor só em `127.0.0.1:4330`, fontes do sistema, sem CDN:

| Rota | Método | Resposta |
| --- | --- | --- |
| `/` | GET | o arquivo de museu |
| `/api/health` | GET | `{"ok":true,...}` |
| `/api/demo` | GET | relatório da coleção-exemplo |
| `/api/sbom` | GET | SBOM da demo; `?path=<pasta>` para uma pasta local |
| `/api/scan` | POST `{"path":"..."}` | relatório da pasta |

Erros em JSON com status honestos: `400` (JSON inválido, `path` ausente, pasta sem
manifesto do subconjunto), `404` (rota desconhecida), `405` (método errado).

## Privacidade

Tudo roda nesta máquina. O scan **só lê** os manifestos locais da pasta indicada:
nenhum registro (npm, PyPI, crates.io, proxy do Go) é consultado, nenhuma rede é
acessada e nada é escrito na pasta inventariada. O servidor escuta apenas em
`127.0.0.1`.

## Limitações (ditas na ficha)

- **Licença só onde o arquivo declara.** `go.mod`, `requirements.txt` e `Cargo.lock`
  não declaram licença, então essas fichas nascem `sem-licenca` — é ausência no
  arquivo, **não** prova de que o componente não tenha licença. Conferir a licença
  real exigiria ler o código-fonte de cada dependência ou consultar um registro,
  e este agente não faz nenhum dos dois.
- **Origem do Cargo é desconhecida** sem o `Cargo.toml` (fora do subconjunto);
  idem para `package-lock.json` sem o `package.json` ao lado.
- Fora do subconjunto nesta versão: `Cargo.toml`, `pyproject.toml`, `Pipfile.lock`,
  `yarn.lock`, `pnpm-lock.yaml`, `composer.json`, `Gemfile.lock`, `pom.xml` etc.
  Pasta sem nenhum dos cinco arquivos suportados devolve erro claro, não inventário vazio.
- Não há análise de vulnerabilidades, de código-fonte nem de licenças transitivas
  declaradas fora dos manifestos — é inventário do que os arquivos dizem.

## Testes

24 testes em Go (núcleo, parsers, fusão manifesto+lock, demo-âncora, SBOM,
scan em pasta real, API 200/400/404/405 e gráfico byte a byte):

```sh
make test    # go vet + go test ./... -count=1
make check   # testes + gráfico idêntico ao versionado + demo
```

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
