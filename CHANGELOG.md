# Changelog — ARA 433 Inventário

## 1.0.0 — 2026-12-14

- Nascimento do ARA 433, o arquivo de museu da família 4xx: SBOM local em Go
  (só biblioteca padrão), slogan “cada componente, com sua ficha”.
- Inventário a partir do subconjunto documentado de manifestos/lockfiles
  locais: `package.json`, `package-lock.json` (v1/v2/v3), `go.mod`,
  `requirements.txt` e `Cargo.lock` — somente leitura, sem rede.
- Fichas com número de tombo, versão (fixa ou especificação), licença
  declarada quando o arquivo a declara, origem direto/transitivo/
  desconhecido e flags `sem-licenca`, `sem-versao-fixa`, `sem-versao`.
- Fusão manifesto + lockfile numa ficha só; versões duplicadas preservadas.
- SBOM em JSON em formato próprio (`ARA433-SBOM 1.0`, inspirado em
  CycloneDX sem prometer conformidade), determinístico.
- CLI `demo`/`scan <pasta>`/`serve`/`grafico`/`help` com `--json` e `--sbom`;
  API JSON com 200/400/404/405 em `127.0.0.1:4330`.
- Interface de arquivo de museu: armário de madeira, gavetas de fichário com
  puxadores de latão, fichas pautadas com tombo, carimbo de procedência
  rotacionado e etiqueta de prateleira. Fontes do sistema, sem CDN.
- Demo embutida determinística (coleção-exemplo): 19 componentes,
  10 diretos · 5 transitivos · 4 desconhecidos, licença 7/19,
  versão fixa 17/19, fichas completas 36,84%.
- 24 testes (núcleo, parsers, API, gráfico byte a byte), CI em
  ubuntu-24.04 com setup-go, assets 820×460 e gráfico gerado pelo código.
