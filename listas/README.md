# Listas de domínios

Cada lista é um CSV com o cabeçalho `domain,sector,source`. Linhas que começam com `#`
são comentários e documentam a origem da lista; o coletor as ignora.

## Conjuntos de dados

Esta tabela vai para a seção de Metodologia do artigo (F3).

| Arquivo | Setor | Fonte | Obtido em (UTC) | Antes da limpeza | Depois da limpeza |
|---|---|---|---|---|---|
| `isp-peeringdb.csv` | `isp` (provedores de acesso) | PeeringDB, API pública | 2026-11-24 00:19 | 2.579 redes | 2.455 sites únicos |
| `gov-municipal.csv` | `gov-municipal` (prefeituras) | IBGE (lista de municípios) + verificação no DNS | 2026-11-24 21:51 | 5.571 municípios | 5.234 domínios |
| `gov-federal.csv` | `gov-federal` (registro nacional `.gov.br`) | Domínios Gov.br (cópia de 2018) − lista oficial de cancelados + DNS | 2026-11-24 21:51 | 1.594 domínios | 792 domínios |
| `bank-bcb.csv` | `bank` (bancos) | Banco Central, "Relação de Instituições em Funcionamento no País" + DNS | 2026-11-25 14:16 | 153 instituições | 121 domínios |
| `fintech-bcb.csv` | `fintech` (pagamento, SCD, SEP) | Banco Central, mesma fonte + DNS | 2026-11-25 14:16 | 342 instituições | 216 domínios |
| `test-sample.csv` | vários | escolha manual, **só para testar o coletor (F2)** | 2026-11-23 | 20 | 20 |

## `gov-municipal.csv` e `gov-federal.csv` — governo

Gerador: `listas/tools/govbr` (`cd listas/tools/govbr && go run .`, cerca de 10 min por causa das consultas DNS).
Os dados de origem são abertos e ficam versionados em `raw/`:
- `ibge-municipios.json`
- `govbr-dominios-2018.csv`
- `govbr-dominios-cancelados.csv`

### Prefeituras (`gov-municipal`)
- **Fonte:** lista oficial de municípios do IBGE (API `servicodados.ibge.gov.br`, 5.571 localidades).
- **Regra:**
  - o nome provável é `<cidade>.<uf>.gov.br`, com o nome da cidade sem acentos, espaços nem pontuação (ex.: Águas de Lindóia → `aguasdelindoia.sp.gov.br`); se não existir, tenta a forma com hífen;
  - o domínio fica na lista se ele ou o `www.` correspondente **existe no DNS**.
- **Por que DNS, e não logs de certificados (CT):** o crt.sh corta consultas grandes. Em 24/11/2026, `adamantina.sp.gov.br` tinha 9 certificados válidos, mas não apareceu na consulta `%.sp.gov.br`. Ele também falha às vezes e não acha nomes que só têm certificado no `www.`.
- **Cuidados automáticos e manuais:**
  - **zona com curinga:** o gerador testa um nome aleatório em cada `<uf>.gov.br`. O DF responde qualquer nome, então foi pulado. O DF também não tem prefeitura (Brasília é governada pelo GDF);
  - **colisões de nome:** a cidade de Saúde (BA) foi excluída porque `saude.ba.gov.br` é a Secretaria da Saúde da Bahia (SESAB), conferido pelo título da página em 24/11/2026. Outras coincidências (União-PI, Esperança-PB, Vitória-ES etc.) são cidades de verdade.
- **Resultado:**
  - 5.234 de 5.571 (94%);
  - 295 sem domínio no padrão, 40 com erro de DNS, 1 pulado (DF), 1 colisão;
  - das capitais conferidas, só o Rio de Janeiro ficou de fora.
- **Limitações (declarar no artigo):**
  - prefeituras com outro padrão de endereço (`.com.br`, `pm<cidade>`, `prefeitura.<uf>.gov.br` etc.) ficam fora: são os 6% restantes;
  - o domínio pode existir no DNS e não ter site (o coletor registra como `UNREACHABLE`);
  - o nome pode pertencer a outro órgão: as colisões foram procuradas só contra palavras comuns de órgãos.

### Registro nacional (`gov-federal`)
- **Fonte:** conjunto "Domínios Gov.br" (Secretaria de Governo Digital, a partir do Registro.br).
  - A versão no [dados.gov.br](https://dados.gov.br/dados/conjuntos-dados/dominios-gov-br) exige chave de API e indica atualização em 2022.
  - Por isso foi usada a cópia pública do repositório [GovBrasil/Sites](https://github.com/GovBrasil/Sites), com **datas até novembro de 2018**.
- **Limpeza:**
  - retirados 359 domínios da **lista oficial de cancelados** (unificação dos sites federais no `www.gov.br`);
  - mantidos só os que existem no DNS (ou o `www.`);
  - **acrescentado `gov.br`**, porque o portal unificado `www.gov.br` hospeda hoje a maioria dos órgãos federais.
- **Resultado:** 792 domínios (196 não existem mais e 248 têm DNS quebrado ou sem resposta).
  - Numa amostra de 25 que ficaram fora: 2 `NXDOMAIN`, 9 sem endereço, 4 `SERVFAIL` e 10 sem resposta.
- **Limitações:**
  - a lista é de 2018: órgãos criados depois **não entram**;
  - o registro `.gov.br` de 2º nível inclui também empresas públicas e alguns órgãos não federais;
  - **pendente:** tentar obter a versão atual no dados.gov.br, que pede cadastro para ter a chave da API.

## `bank-bcb.csv` e `fintech-bcb.csv` — bancos e fintechs

Gerador: `listas/tools/bcb` (`cd listas/tools/bcb && go run .`, menos de 1 min).

- **Fonte:** Banco Central do Brasil, conjunto [Relação de Instituições em Funcionamento no País](https://dadosabertos.bcb.gov.br/dataset/relacao-de-instituicoes-em-funcionamento-no-pais), pela API pública Olinda `Instituicoes_em_funcionamento/v1`. Metadados atualizados em 11/11/2026.
- **Licença:** ODbL (Open Data Commons Open Database License), conferida no portal em 25/11/2026. Ela permite versionar os dados com atribuição. As listas derivadas também ficam sob a ODbL.
- **Recortes:**
  - `bank`: todo o recurso `SedesBancoComMultCE` (153 sedes): bancos múltiplos, comerciais, de câmbio, filiais estrangeiras, Caixa e Banco do Brasil;
  - `fintech`: do recurso `SedesSociedades`, só instituições de pagamento (194), sociedades de crédito direto (137) e de empréstimo entre pessoas (11). Corretoras, DTVMs e financeiras tradicionais ficam fora.
- **Regra (um domínio por instituição):**
  1. o site declarado no campo `SITIO_NA_INTERNET`, reduzido ao nome do host e sem `www.` (ex.: `HTTPS://WWW.SAFRA.COM.BR/CHAT-OUVIDORIA.HTM` → `safra.com.br`);
  2. se o declarado for de terceiros (WhatsApp, `bit.ly`, `rebrand.ly`) ou não existir no DNS, entra o domínio do tipo "Dominio próprio" do recurso oficial `DominiosVerificados` para o mesmo CNPJ (o de menos partes primeiro e, no empate, em ordem alfabética);
  3. fica o primeiro candidato que existe no DNS (ele ou o `www.`).
  - Instituições com o mesmo site viram uma linha só. A coluna `source` diz a origem e guarda todas as raízes de CNPJ (ex.: `itau.com.br` → `bcb-declared:60394079 60701190 60872504 61182408`). `bcb-verified` marca os domínios que vieram do `DominiosVerificados`.
- **Resultado:**
  - bancos: 133 de 153 instituições com domínio, **121 domínios** (1 veio do `DominiosVerificados`); 20 sem domínio;
  - fintechs: 226 de 342 com domínio, **216 domínios** (14 instituições pelo `DominiosVerificados`); 116 sem domínio, quase todas porque **não declaram site**;
  - 4 domínios estão nas duas listas, porque banco e fintech são do mesmo grupo: `itau.com.br`, `safra.com.br`, `pagseguro.vc` e `afinz.com.br`.
- **Bancos que ficaram fora (25/11/2026):**
  - site declarado de terceiros e sem domínio verificado: Banco PAN (`bit.ly`), C6 e C6 Consignado (WhatsApp), Omni (`rebrand.ly`);
  - site declarado sem endereço no DNS: Itaú Veículos (`bancofiat.com.br`, marca antiga), Mizuho (`mizuhobank.com`), Banco B3 (`www2.bmfbovespa.com.br`), Rodobens, Caterpillar; DNS quebrado (`SERVFAIL`): Luso Brasileiro;
  - sem site declarado nem verificado: 10 (ex.: Senff, Traton, State Street, Bradesco BERJ).
- **Reprodutibilidade:** as respostas da API ficam versionadas em `raw/` (`bcb-sedes-bancos.json`, `bcb-sedes-sociedades.json`, `bcb-dominios-verificados.json`). A base muda com frequência (entre duas execuções seguidas em 25/11/2026, uma fintech passou a declarar site), então para o artigo vale o snapshot da data acima.
- **Limitações (declarar no artigo):**
  - o site é **autodeclarado** ao Banco Central e às vezes é estrangeiro (24 dos 121 domínios de bancos não são `.br`, ex.: `icbc.com.cn`, `goldmansachs.com`) ou de marca antiga;
  - alguns declarados são domínios curtos de links da própria instituição (`intergo.app` do Inter, `pagseguro.vc`, `xp.inc`). Ficaram, porque são da instituição: em 25/11/2026, `intergo.app` estava no mesmo provedor (CloudFront) que `bancointer.com.br`;
  - um terço das fintechs fica fora por não declarar site: viés para as que se apresentam com site próprio;
  - cooperativas de crédito (recurso `SedesCooperativas`) ficam fora: **trabalho futuro**.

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
