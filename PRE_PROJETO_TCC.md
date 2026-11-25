# Pré-projeto de TCC — Prontidão Pós-Quântica da Internet Brasileira

---

## 1. Título (provisório)

**"O Brasil está pronto para a era quântica? Um mapeamento da adoção de criptografia pós-quântica em serviços web brasileiros"**

## 2. Contexto e problema

- Computadores quânticos suficientemente grandes poderão quebrar a criptografia de chave pública usada hoje (RSA e curvas elípticas) na troca de chaves do TLS/HTTPS.
- Existe o ataque **"capture agora, decifre depois"**: um atacante grava hoje o tráfego cifrado e o decifra no futuro. Dados com vida longa (saúde, bancos, governo) já estão expostos a esse risco.
- Em 2024 o NIST padronizou o **ML-KEM (FIPS 203)**. Na internet, o uso real se dá pelo grupo híbrido **X25519MLKEM768** no TLS 1.3, que combina o algoritmo clássico com o pós-quântico.
- Estudos acadêmicos de 2026 já medem essa adoção no mundo e chegam a uma conclusão comum: **quem liga a criptografia pós-quântica é o provedor de infraestrutura (CDN/nuvem), não a organização dona do site**. No Reino Unido, saber o provedor prevê a adoção quase perfeitamente, enquanto saber o setor prevê pouco (Loizou; Ghadafi, 2026). Em 1 milhão de domínios, 93,9% das implantações pós-quânticas vêm de configurações gerenciadas por provedores (Wickramasinghe et al., 2026). Nos servidores operados pelas próprias organizações, a adoção cai para cerca de 9% (Haque et al., 2026).
- **Nenhum desses estudos mede o Brasil.** O "Mind the Gap" usa São Paulo apenas como ponto de onde partem as medições, e a análise por país dele não inclui o `.br`.
- Os únicos números sobre o Brasil vêm de **literatura cinzenta**:
  - Um relatório comercial da GeoTrust/DigiCert (out. 2026) estima 63% para sites atribuídos ao Brasil e 58,9% para o `.br`. Mas ele cobre só sites do top 1 milhão da Tranco, não informa os grupos oferecidos nem a regra de contagem, atribui o país em parte por classificação automática, não tem divisão por setor no Brasil e não publica código nem dados por domínio. Logo, não é reproduzível.
  - Um rastreador independente dos 100 maiores bancos do mundo (nov. 2026) mostra que Itaú, Banco do Brasil, Bradesco e Caixa já negociam o X25519MLKEM768.
- **Lacuna:** não foi encontrado nenhum mapeamento acadêmico, aberto e reproduzível, por setor, da adoção pós-quântica no Brasil. Em especial, nada cobre a "cauda longa" fora das grandes CDNs (provedores regionais, prefeituras, hospitais). *(Busca na web feita em 23/11/2026. Confirmar na revisão bibliográfica: Google Acadêmico, BDTD, SBC OpenLib/SOL, anais do SBRC, do SBSeg e do WTG.)*

## 3. Pergunta de pesquisa

**Qual a proporção de serviços web brasileiros, por setor, que já suportam troca de chaves pós-quântica no TLS, e o que explica as diferenças entre eles?**

### Hipóteses
- **H1:** A adoção no Brasil é puxada principalmente por CDNs (Cloudflare, Akamai, CloudFront), e não por configuração própria das organizações. *(Já observado no exterior; a contribuição é testar no Brasil, medindo a proporção "gerenciado por provedor" × "gerenciado pela própria organização".)*
- **H2:** Setores com infraestrutura própria e legada (governo, provedores regionais, hospitais) têm adoção menor que setores que usam CDN.
- **H3:** Sites hospedados no Brasil têm adoção menor que sites hospedados no exterior.

## 4. Objetivos

**Geral:** medir e analisar a prontidão pós-quântica de serviços web brasileiros por setor.

**Específicos:**
1. Montar listas públicas de domínios por setor.
2. Desenvolver um coletor que teste, de forma ética e não intrusiva, o suporte a grupos pós-quânticos no TLS 1.3.
3. Identificar o provedor de hospedagem/CDN de cada domínio e classificar se a configuração TLS é gerenciada por um provedor ou pela própria organização.
4. Comparar setores e testar as hipóteses H1 a H3.
5. Repetir a medição periodicamente e publicar um painel público com a evolução.

## 5. Justificativa

- **Ineditismo:** é o primeiro mapeamento **acadêmico, aberto e reproduzível, por setor** da adoção pós-quântica no Brasil (sujeito à confirmação na revisão). Os números brasileiros que existem hoje são comerciais, cobrem só sites populares e não podem ser conferidos (ver seção 2).
- **Relevância:** serve de subsídio para órgãos públicos, bancos e provedores planejarem a migração.
- **Característica brasileira:** o país tem cerca de 11,8 mil provedores de internet (TIC Provedores 2024), a maioria regional. É uma "cauda longa" que quase não existe em outros países e que fica fora das grandes CDNs, justamente onde a literatura internacional mostra que a adoção depende do provedor.
- **Continuidade:** a medição pode ser repetida e virar uma série histórica, com potencial de publicação. O TCC é o primeiro degrau de uma linha de pesquisa que segue no mestrado e no doutorado (seção 13).

## 6. Escopo — setores e fontes de domínios

| Setor | Fonte da lista (pública) |
|---|---|
| Governo | Dois subsetores (ver `listas/README.md`):<br>**Prefeituras:** municípios do IBGE → `<cidade>.<uf>.gov.br` verificado no DNS (5.234 de 5.571).<br>**Registro nacional `.gov.br`:** lista oficial de 2018 − cancelados, verificada no DNS, + o portal `gov.br` (792 domínios).<br>Governos estaduais ainda não têm lista. |
| Bancos e fintechs | Instituições autorizadas pelo Banco Central |
| Educação superior | Instituições cadastradas no e-MEC |
| Saúde | Grandes hospitais e operadoras de planos de saúde |
| Provedores regionais | **PeeringDB**: redes brasileiras do tipo `Cable/DSL/ISP` com site declarado (2.455 sites, obtidos em 24/11/2026; ver `listas/README.md`). A Anatel tem o universo oficial de prestadoras de SCM, mas não informa o site delas. Ela pode servir depois para estimar a cobertura da lista. |
| Controle (referência) | Sites `.br` mais acessados, a partir da lista Tranco filtrada |

**Fora do escopo:** varredura de portas, testes de vulnerabilidade, qualquer serviço que não seja o site HTTPS público (porta 443).

## 7. Metodologia de medição

Para cada domínio:

1. **Teste de referência (primeiro):** uma conexão "normal" que oferece **só grupos clássicos** (X25519, P-256, P-384, P-521) e aceita TLS 1.0 a 1.3, inclusive suítes antigas. O objetivo é que servidores velhos apareçam como `NO_TLS13`, e não como inacessíveis. Ela registra o IP, a versão de TLS e o grupo clássico negociado, e separa "não suporta PQC" de "site fora do ar". O coletor tenta primeiro `dominio` e, se falhar, `www.dominio`. O nome que funcionou é guardado (`host`) e usado nos testes seguintes.
2. **Teste "como navegador"** (acrescentado em 25/11/2026, depois do piloto): só se a referência usar TLS 1.3. É uma conexão que oferece o `X25519MLKEM768` **e** o X25519 no mesmo ClientHello, com as duas chaves, como fazem o Chrome e o Firefox. Ele registra se a conexão funcionou e o grupo que o servidor escolheu. Serve para duas coisas:
   - mostrar o que um visitante real recebe;
   - separar quem não suporta PQC de quem **quebra** quando vê uma chave pós-quântica. No piloto, 13 prefeituras resetavam a conexão na oferta só pós-quântica, mas escolhiam X25519 nesta oferta (conferido com `openssl s_client -groups '*X25519MLKEM768:*X25519'`).
3. **Teste pós-quântico:** só se a referência usar TLS 1.3. É **um handshake por grupo**, oferecendo **somente** aquele grupo, na porta 443:
   - `X25519MLKEM768` (principal)
   - `SecP256r1MLKEM768`
   - `MLKEM1024` (pós-quântico puro)

   Cada grupo recebe um de três resultados:
   - **aceito**, se o handshake completou;
   - **recusado**, se o servidor respondeu com um alerta TLS, por exemplo `handshake failure`;
   - **desconhecido**, se houve problema de rede (timeout, conexão resetada). O desconhecido **não** é contado como recusa.

   Na F2, alguns servidores simplesmente não responderam ao `MLKEM1024`; o `openssl` confirma o mesmo comportamento.
4. **DNS:** é resolvido pela própria conexão. O IP efetivamente usado é guardado.
5. **Certificado:** algoritmo de assinatura (RSA, ECDSA etc.), lido na referência e sem validar o certificado. A assinatura pós-quântica ainda é rara, mas o dado é útil para a discussão.
6. **Hospedagem:** ASN e organização dona do IP, país do IP e se está atrás de CDN. Classificar cada domínio como `PROVIDER` (configuração TLS gerenciada por CDN/nuvem/hospedagem), `SELF` (gerenciada pela organização) ou `UNKNOWN`, seguindo o método de Wickramasinghe et al. (2026): sinais de DNS (CNAME), cabeçalhos HTTP e, em último caso, o dono do ASN.
7. **Registro:** data e hora, erros e tempo de resposta. A família do IP (IPv4 ou IPv6) sai da coluna `ip`; o coletor usa a que o sistema escolher, como um navegador.

### Classificação final de cada domínio
Os nomes ficam em inglês, como no código:
- `PQC_HYBRID`: aceitou o X25519MLKEM768 ou o SecP256r1MLKEM768 (no teste próprio ou no teste "como navegador")
- `PQC_PURE`: aceitou só o MLKEM1024
- `CLASSICAL`: TLS 1.3 funcionando, sem PQC aceito, e no teste "como navegador" o servidor escolheu um grupo clássico (ou recusou os três grupos pós-quânticos)
- `NO_TLS13`: só TLS 1.2 ou inferior
- `INCONCLUSIVE`: nenhum grupo pós-quântico aceito, o teste "como navegador" também falhou e algum teste teve erro de rede (não dá para afirmar "sem PQC")

Servidores com `browser_ok` diferente de 1 e referência funcionando são os que **quebram para navegadores com PQC ligado**. Eles são contados à parte na análise.
- `UNREACHABLE`: a referência falhou no domínio e no `www.` (erro de DNS, timeout ou conexão recusada)

## 8. Ética e boas práticas (obrigatório)

- Apenas **handshakes TLS em sites públicos**, o mesmo que um navegador faz ao abrir a página. Nada de exploits, varredura de portas ou tentativas de login.
- **Limite de taxa:** no máximo algumas conexões por segundo no total e intervalo entre testes no mesmo domínio.
- Coletor **identificável**: uma página do projeto explicando a pesquisa, com contato para quem quiser ser excluído (opt-out).
- **Resultados agregados por setor** na publicação. Não expor organizações específicas sem antes avisá-las (divulgação responsável).
- Validar o plano com o **orientador** antes da primeira coleta em massa.

## 9. Arquitetura técnica

**Linguagem sugerida: Go**, que o autor já usou no projeto Sentinela IoT.
- A biblioteca `crypto/tls` do Go suporta o X25519MLKEM768 em versões recentes.
- **Alternativa/validação cruzada:** `openssl s_client -groups X25519MLKEM768 -connect host:443 -servername host`, que exige OpenSSL ≥ 3.5. Use para conferir manualmente alguns resultados do coletor.

**Componentes:**
```
tcc-pqc-brasil/
├── listas/          # CSVs de domínios por setor, cabeçalho: domain,sector,source
├── coletor/         # programa Go: lê a lista, testa, grava resultados
├── dados/           # banco SQLite com todas as medições
├── analise/         # scripts de estatística e gráficos (Python ou Go)
├── painel/          # página HTML estática com os resultados
└── PRE_PROJETO_TCC.md
```

**Tabela principal (SQLite) — `measurements`** (nomes em inglês, como no código; o esquema completo está em `coletor/store.go`):
`id, run_id, measured_at, domain, sector, host, ip, asn, asn_org, ip_country, cdn, management, tls_version, classical_group, x25519mlkem768, secp256r1mlkem768, mlkem1024, browser_ok, browser_group, cert_signature_alg, classification, error, elapsed_ms`

- `run_id` identifica a coleta (ex.: `2027-03`). Um mesmo domínio só aparece uma vez por coleta. Se a coleta for interrompida, basta rodar o mesmo comando de novo, e o coletor pula o que já mediu.
- Grupos pós-quânticos e `browser_ok`: `1` = aceito, `0` = recusado, `NULL` = desconhecido ou não testado. `browser_group` guarda o grupo escolhido no teste "como navegador".
- Bancos criados antes de 25/11/2026 ganham as duas colunas novas sozinhos; as linhas antigas ficam com elas vazias.
- `asn`, `asn_org`, `ip_country`, `cdn` e `management` ficam vazios até a F4.

**Limite de taxa no código:**
- uma taxa única para o programa inteiro (padrão: 2 conexões por segundo; o máximo de 5 está fixado no código) e timeout de 10 s por conexão;
- cada domínio usa no máximo 6 conexões, em sequência e com **pelo menos 1 s entre elas** (`-gap`): referência no domínio e no `www.`, teste "como navegador" e os três grupos. Depois que `goncalves.mg.gov.br` passou a bloquear no piloto, esse intervalo entrou para não parecer rajada.

**Concorrência (goroutines):** o modo lista roda vários domínios ao mesmo tempo (`-workers`, padrão 8, máximo 32). Todas as goroutines esperam no **mesmo limitador**, então a taxa total não muda. O ganho é que, enquanto um servidor lento segura uma goroutine até o timeout, as outras usam a vez. Só uma goroutine grava no SQLite. Conferido com o detector de corrida do Go (`go test -race` e uma coleta de 20 domínios com o binário `-race`).

## 10. Fases de desenvolvimento (pensadas para virar artigo)

O trabalho corre em **duas trilhas paralelas**: a **técnica (F)**, que é o código e os dados, e a **de escrita (E)**, que é o texto.
Cada fase técnica já entrega um pedaço do artigo, para que a escrita não fique toda para o final.
Entre as trilhas há **portões (P)**, que são verificações obrigatórias antes de seguir.

### 10.1 Trilha técnica

| Fase | Entrega técnica | O que vai para o artigo | Critério de "pronto" |
|---|---|---|---|
| **F0 – Ambiente** ✅ | Go, OpenSSL ≥ 3.5, git e repositório | Versões das ferramentas (para reprodutibilidade) | `go version` e `openssl version` funcionando; repositório criado |
| **F1 – Prova de conceito** | Programa que testa **1 domínio** | Subseção "Validação do coletor": tabela coletor × `openssl s_client` | Um site sabidamente com PQC e um sem; os resultados batem com o `openssl s_client` |
| **F2 – Coletor em lote** | Lê CSV, aplica limite de taxa e timeout e grava no SQLite | Descrição do coletor (taxa, timeout, grupos oferecidos) | Roda numa lista de teste de ~20 domínios sem travar; erros registrados, não ignorados |
| **F3 – Listas por setor** | CSVs de cada setor com a fonte documentada | **Tabela de conjuntos de dados**: setor, fonte, data de obtenção, nº de domínios antes e depois da limpeza | Cada lista tem origem verificável, data registrada e duplicatas removidas |
| **F4 – Enriquecimento** | ASN, país, detecção de CDN e classificação `PROVIDER`/`SELF` | Precisão da classificação (quantos acertos na amostra manual) | Amostra aleatória de ~50 domínios conferida à mão; taxa de acerto anotada |
| **F5 – Piloto e protocolo congelado** | Rodar ~5% de cada lista; ajustar timeout e taxa; estimar a duração da coleta | Parágrafo de calibração (por que esses valores de timeout e taxa) | % de inacessíveis do piloto anotado; **código marcado com a tag git `protocolo-v1`**; passou no **Portão P1** |
| **F6 – Coletas oficiais (3, mensais)** | Medição completa, sempre com o mesmo código | Período das coletas, totais, % de inacessíveis por setor | Cada coleta salva e versionada (data + checksum do `.db`); nenhuma mudança de código entre coletas sem registro no texto |
| **F7 – Análise** | Scripts que geram **todas** as tabelas e figuras com um comando | Seção de Resultados | Seguiu o plano de análise da E2; passou no **Portão P2** |
| **F8 – Artefatos e painel** | Repositório público, dados publicados com DOI (ex.: Zenodo), painel com coleta mensal agendada | Seção "Disponibilidade de artefatos" | Outra pessoa consegue refazer as figuras seguindo o README; painel atualiza sem trabalho manual |

### 10.2 Trilha de escrita

| Etapa | Quando | Entrega | Critério de "pronto" |
|---|---|---|---|
| **E1 – Revisão bibliográfica com protocolo** | Junto com F1–F2 | Seção "Trabalhos relacionados" + **tabela comparativa** (estudo, país, amostra, setores, grupos testados, se analisa provedor) | Bases, termos de busca e critérios de inclusão anotados; lacuna confirmada com o orientador |
| **E2 – Plano de análise** | Junto com F3–F4, **antes da coleta oficial** | Para cada hipótese: a métrica e o teste estatístico (ver 10.4) | Aprovado pelo orientador antes do Portão P1 |
| **E3 – Introdução, fundamentação e metodologia** | Junto com F4–F6 | Seções 1, 2 e 4 do artigo (ver 10.3) | Metodologia descreve exatamente o código da tag `protocolo-v1` |
| **E4 – Resultados, discussão e limitações** | Depois da F7 | Seções 5, 6 e 7 do artigo, incluindo "ameaças à validade" | Cada número do texto aponta para o script que o gera |
| **E5 – Artigo curto** | Depois da E4 | Artigo no modelo da SBC, no limite de páginas da chamada | Revisado pelo orientador; anonimizado se a revisão for às cegas; passou no **Portão P3** |
| **E6 – Monografia** | Depois da E5 | Monografia = artigo expandido + apêndices (listas, detalhes do coletor, tabelas completas) | Revisada pelo orientador; capa no padrão da Fatec |

### 10.3 Esqueleto do artigo (de onde vem cada seção)

1. **Introdução:** problema "capture agora, decifre depois", lacuna brasileira, contribuições (E3).
2. **Fundamentação:** TLS 1.3, ML-KEM, grupos híbridos (E3).
3. **Trabalhos relacionados:** tabela comparativa (E1).
4. **Metodologia:** conjuntos de dados (F3), coletor e validação (F1, F2), enriquecimento (F4), calibração (F5) e ética (seção 8).
5. **Resultados:** adoção geral, por setor, provedor × próprio, país de hospedagem, evolução entre as coletas (F6, F7).
6. **Discussão:** comparação com o Reino Unido (Loizou; Ghadafi, 2026) e com os números comerciais (GeoTrust).
7. **Limitações e ameaças à validade:**
   - ponto de medição único;
   - listas incompletas;
   - classificação `PROVIDER`/`SELF` heurística;
   - servidores que bloqueiam o coletor;
   - mudança da adoção durante a coleta.
8. **Conclusão e trabalhos futuros:** ponte para o mestrado (seção 13).
9. **Disponibilidade de artefatos:** código e dados (F8).

### 10.4 Plano de análise (rascunho para a E2)

- **Proporções** (adoção geral e por setor): porcentagem com **intervalo de confiança de 95% (Wilson)**.
- **H1** (provedor × próprio): comparar a adoção entre `PROVIDER` e `SELF` (qui-quadrado). Ajustar uma regressão logística com setor e com gerenciamento e comparar o poder de previsão de cada um (AUC), como no estudo do Reino Unido, para os números serem comparáveis.
- **H2** (setores): **qui-quadrado** entre setor e adoção, com o tamanho do efeito pelo **V de Cramér**.
- **H3** (hospedagem no Brasil × exterior): qui-quadrado entre o país do IP e a adoção.
- **Evolução no tempo:** para os mesmos domínios entre a 1ª e a 3ª coleta, teste de **McNemar** (dados pareados).
- **Regra:** o plano é decidido **antes** da coleta oficial. Análises extras são permitidas, mas aparecem no texto como "exploratórias".

### 10.5 Portões

- **P1 (antes da F6):** E1 e E2 aprovadas pelo orientador. Seção 8 cumprida: página do projeto no ar, contato para opt-out e User-Agent identificável. Protocolo congelado (`protocolo-v1`).
- **P2 (antes da E4):** todas as tabelas e figuras são geradas por script a partir dos `.db` versionados, sem número digitado à mão.
- **P3 (antes de submeter):**
  - o orientador revisou;
  - o texto segue o modelo e o limite de páginas da chamada;
  - o texto está anonimizado se a revisão for às cegas, inclusive os links para o repositório (usar link anônimo ou "disponível após a revisão");
  - os resultados aparecem agregados por setor, sem expor organizações específicas.

## 11. Cronograma (ajustar ao calendário da Fatec e ao prazo do evento)

| Mês | Trilha técnica | Trilha de escrita |
|---|---|---|
| 1 | F1 (+ F0 na máquina nova) | E1 (revisão) e **escolha do evento com o orientador** |
| 2 | F2 e F3 | E1 (fim) e E2 (plano de análise) |
| 3 | F4, F5 (piloto), **P1** e 1ª coleta oficial no fim do mês | E3 (metodologia) |
| 4 | 2ª coleta; scripts da F7 rodando sobre a 1ª coleta | E3 (introdução e fundamentação) |
| 5 | 3ª coleta; F7 final; **P2**; F8 | E4 (resultados, discussão, limitações) |
| 6 | Ajustes finais | E5 (artigo, **P3**, submissão) e E6 (monografia e defesa) |

- **Eventos-alvo:** WTG do SBRC ou WTICG do SBSeg. As datas de 2027 ainda não estavam publicadas em 23/11/2026; conferir nos sites oficiais (sbrc.sbc.org.br e sbseg.sbc.org.br).
  - O WTICG faz revisão às cegas pelos dois lados.
  - No WTG, os melhores trabalhos são convidados a enviar versão estendida para a revista ReCiC.
- **Se o prazo do evento cair antes da 3ª coleta:** submeter o artigo com as coletas 1 e 2 e incluir a 3ª só na monografia.
- Ter **pelo menos 3 coletas mensais** permite mostrar a evolução no tempo, o que fortalece muito o trabalho.

## 12. Resultados esperados

- Primeiro panorama nacional da adoção pós-quântica por setor.
- Base de dados e código abertos para outros pesquisadores repetirem o estudo.
- Painel público atualizado mensalmente.
- Artigo curto para os workshops de trabalhos de graduação/iniciação científica do **SBRC** ou do **SBSeg** (verificar prazos de submissão).
- Lista dos setores e organizações que ficaram para trás (sem PQC e sem CDN), que serve de ponto de partida para o mestrado (seção 13).

## 13. Linha de pesquisa: do TCC ao doutorado

**Fio condutor:** a prontidão pós-quântica da **"cauda longa" da internet brasileira**, isto é, as organizações e os provedores que não estão atrás das grandes CDNs. Lá fora, a migração está acontecendo "de graça" pelos provedores. A pergunta que atravessa as três etapas é: **o que acontece com quem não tem um provedor fazendo isso por ele?**

| Etapa | Pergunta | Contribuição esperada |
|---|---|---|
| **TCC** (este projeto) | Os serviços web brasileiros aceitam troca de chaves pós-quântica? Quem faz isso por eles? | Primeiro mapa acadêmico e aberto por setor, separando "gerenciado por provedor" de "próprio". Mostra **quem ficou para trás**. |
| **Mestrado** | A rede dos provedores regionais aguenta a criptografia pós-quântica? | Sair da web e ir para a infraestrutura. Foco em **DNSSEC pós-quântico**: as assinaturas pós-quânticas aumentam muito as respostas DNS (ex.: de 191 para 2.551 bytes com ML-DSA-44), causando fragmentação e consultas refeitas via TCP. Medir esse comportamento **dentro das redes brasileiras**, nos resolvedores dos provedores regionais (ex.: sondas RIPE Atlas no Brasil). Até onde foi buscado, não existe essa medição em redes reais brasileiras. |
| **Doutorado** | Como migrar essa infraestrutura? | Propor e avaliar uma solução para os limites medidos no mestrado. Há duas opções. A primeira é o **DNSSEC pós-quântico em escala de domínio nacional (`.br`)**, que tem tradição em DNSSEC e o NIC.br como parceiro natural. A segunda é a **migração dos roteadores e aparelhos IoT** entregues pelos provedores, que continua o projeto ImmuneGate. |

**Por que encaixa:** cada etapa usa o resultado da anterior. O TCC mostra **quem** ficou para trás, o mestrado mede **por que** a rede dessas organizações limita a migração, e o doutorado **resolve** isso.

> **Atenção:** este TCC continua restrito à seção 6 (só HTTPS na porta 443). O DNSSEC entra apenas no mestrado,
> e o projeto `dnssec-pq-lab` continua em repositório separado. A novidade das etapas 2 e 3 foi checada só por
> busca na web (23/11/2026) e precisa ser confirmada com o orientador e numa revisão sistemática.

## 14. Referências

### Base
- NIST. FIPS 203 — Module-Lattice-Based Key-Encapsulation Mechanism Standard (ML-KEM), 2024.
- IETF — rascunhos sobre troca de chaves híbrida ECDHE-MLKEM no TLS 1.3.

### Medições de adoção pós-quântica no TLS (acadêmicas)
- LOIZOU, K.; GHADAFI, E. Measuring Post-Quantum TLS Deployment Across UK Internet Sectors. arXiv:2608.02147, ago. 2026. Newcastle University. *(Método mais parecido com o deste TCC: 10 setores, mesmos grupos PQC, OpenSSL e atribuição do provedor. Principal referência de método.)*
- WICKRAMASINGHE, N.; LI, F.; JHA, S.; SHAGHAGHI, A. Mind the Gap: Policy vs Reality in Post-Quantum TLS Deployment. arXiv:2607.29005, jul. 2026. *(1 milhão de domínios; classifica "gerenciado por provedor" × "pelo dono"; analisa países pelo ccTLD, mas sem o Brasil.)*
- HAQUE, M. A.; VINBERG, S.; EDWARDS, B.; CRUZ, J. Empirical Assessment of Post-Quantum Cryptography Adoption Status in TLS. arXiv:2611.09707, nov. 2026. Bitsight. *(Servidores de origem: cerca de 9,1% de suporte no HTTPS.)*
- DUBEY, V. M.; VARSHNEY, G. Measurement Study of Post-Quantum Readiness of Internet: 2026. arXiv:2606.16473, jun. 2026. IIT Jammu.
- SCHAUMANN, J. Sites using PQC (setembro de 2025) — metodologia de teste com a lista Tranco. netmeister.org.

### Literatura cinzenta (usar só como contexto, não como base)
- GEOTRUST RESEARCH (DigiCert). The State of SSL/TLS, October 2026 edition. Disponível em: geotrust.com/research/state-of-ssl/2026-10/post-quantum. *(Comercial, sem autores e sem revisão por pares; dados agregados em CC BY 4.0, sem código e sem dados por domínio.)*
- POSTQUANTUMSECURITY.ORG. Are the World's Largest Banks Quantum-Safe? (rastreador; medição de 01/11/2026).
- Cloudflare Radar — Post-Quantum Encryption: radar.cloudflare.com/post-quantum/br *(tráfego do lado de quem acessa, não levantamento de sites).*

### Contexto brasileiro
- Teixeira, G. G.; Batista, B. G. et al. Criptografia Pós-Quântica para IoT: Avaliação de Algoritmos em Dispositivos Embarcados. Anais do SBRC 2026. DOI 10.5753/sbrc.2026.19796.
- CETIC.br/NIC.br. Pesquisa TIC Provedores 2024. *(Estimativa de 11.853 provedores. Conferir no relatório original; o número foi visto em cobertura jornalística.)*
- ITI. Instrução Normativa nº 35/2026 — algoritmos pós-quânticos na ICP-Brasil. *(Conferir a referência oficial.)*

### Para o mestrado e o doutorado (DNSSEC pós-quântico)
- APNIC Blog. The DOs and don'ts of post-quantum DNSSEC, 09 nov. 2026. *(Confirmar autor.)*
- A Differentiated Approach for Post-Quantum DNSSEC. IACR ePrint 2026/1332. *(Confirmar autores.)*
- Post-Quantum DNSSEC: A Systematic Review of Transport Constraints, Security Vulnerabilities, and Migration Pathways. Mathematics (MDPI), v. 14, n. 14, 2555, 2026. DOI 10.3390/math14142555. *(Confirmar autores.)*
