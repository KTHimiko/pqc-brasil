# Listas de domínios

Cada lista é um CSV com o cabeçalho `domain,sector,source`. Linhas que começam com `#`
são comentários e documentam a origem da lista; o coletor as ignora.

## Conjuntos de dados

Esta tabela vai para a seção de Metodologia do artigo (F3).

| Arquivo | Setor | Fonte | Obtido em (UTC) | Antes da limpeza | Depois da limpeza |
|---|---|---|---|---|---|
| `isp-peeringdb.csv` | `isp` (provedores de acesso) | PeeringDB, API pública | 2026-11-24 00:19 | 2.579 redes | 2.455 sites únicos |
| `test-sample.csv` | vários | escolha manual, **só para testar o coletor (F2)** | 2026-11-23 | 20 | 20 |

## `isp-peeringdb.csv` — provedores regionais

- **Fonte:** [PeeringDB](https://www.peeringdb.com/), um banco de dados público em que as redes (ASNs)
  cadastram dados para interconexão, inclusive o site. Foi acessado pela API (`/api/org` e `/api/net`).
- **Filtro:**
  - organizações com país `BR` (4.109);
  - redes do tipo `Cable/DSL/ISP` (2.579);
  - campo `website` preenchido.
- **Limpeza:**
  - o site é reduzido ao nome do host, sem `www.` (o coletor tenta o `www.` sozinho);
  - 10 redes sem site foram descartadas;
  - 3 redes com site de terceiros foram descartadas (lista em `tools/peeringdb/main.go`: redes sociais, `he.net` etc.);
  - redes que declaram o mesmo site viram uma linha só. A coluna `source` guarda todos os ASNs (ex.: `peeringdb:AS263XXX AS264YYY`).
- **Resultado:** 2.455 sites únicos.
- **Reprodutibilidade:**
  - o recorte bruto filtrado está em `raw/peeringdb-isp-br.json`;
  - para gerar de novo: `cd listas/tools/peeringdb && go run .`. Atenção: o PeeringDB muda todo dia, então uma nova execução pode dar números diferentes. Para o artigo, vale o snapshot da data acima.
- **Limitações (declarar no artigo):**
  - só entram provedores **cadastrados no PeeringDB**, em geral os que trocam tráfego em pontos como o IX.br. São cerca de 2,5 mil de uma estimativa de 11,8 mil provedores (TIC Provedores 2024), com viés para provedores médios e maiores;
  - o tipo de rede e o site são **autodeclarados**;
  - o site declarado pode ser de um grupo ou de uma marca, e não de cada empresa.
- **Política de uso (AUP do PeeringDB, lida em 24/11/2026):**
  - O uso para fins operacionais da internet é permitido, e o termo inclui "Internet research and analysis". Isso cobre este TCC.
  - Mas os dados não podem ser reproduzidos nem repassados "em bloco" sem permissão. Uso comercial e de marketing é proibido.
  - Não há licença aberta nem exigência de citação.
  - **Por isso, `isp-peeringdb.csv` e `raw/` estão no `.gitignore`** e ficam só no disco do autor. Faça backup deles, porque o snapshot desta data é o que vale para o artigo.
  - **Pendente (autor):** pedir permissão ao PeeringDB para uso em pesquisa e para publicar a lista derivada junto com o artigo (F8). Até lá, o artigo publica só resultados agregados e o gerador, que permite a qualquer um refazer a lista.
