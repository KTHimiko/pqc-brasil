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
| Governo | Domínios `.gov.br` (federal, estaduais e municipais), a partir de listas públicas e portais de dados abertos |
| Bancos e fintechs | Instituições autorizadas pelo Banco Central |
| Educação superior | Instituições cadastradas no e-MEC |
| Saúde | Grandes hospitais e operadoras de planos de saúde |
| Provedores regionais | Prestadoras de SCM registradas na Anatel (os sites institucionais delas) |
| Controle (referência) | Sites `.br` mais acessados, a partir da lista Tranco filtrada |

**Fora do escopo:** varredura de portas, testes de vulnerabilidade, qualquer serviço que não seja o site HTTPS público (porta 443).

## 7. Metodologia de medição

Para cada domínio:

1. **DNS:** resolver `dominio` e `www.dominio` e guardar os IPs.
2. **Teste pós-quântico:** abrir uma conexão TLS 1.3 na porta 443 oferecendo **somente** grupos pós-quânticos:
   - `X25519MLKEM768` (principal)
   - `SecP256r1MLKEM768`
   - `MLKEM1024` (pós-quântico puro)

   Se o handshake completar, o servidor **suporta**. Se falhar, não suporta.
3. **Teste de referência:** uma conexão normal, para registrar a versão de TLS e o grupo clássico negociado (ex.: X25519). Isso separa "não suporta PQC" de "site fora do ar".
4. **Certificado:** algoritmo de assinatura (RSA, ECDSA etc.). A assinatura pós-quântica ainda é rara, mas o dado é útil para a discussão.
5. **Hospedagem:** ASN e organização dona do IP, país do IP e se está atrás de CDN. Classificar cada domínio como `PROVEDOR` (configuração TLS gerenciada por CDN/nuvem/hospedagem), `PROPRIO` (gerenciada pela organização) ou `DESCONHECIDO`, seguindo o método de Wickramasinghe et al. (2026): sinais de DNS (CNAME), cabeçalhos HTTP e, em último caso, o dono do ASN.
6. **Registro:** data e hora, erros e tempo de resposta.

### Classificação final de cada domínio
- `PQC_HIBRIDO`: aceitou o X25519MLKEM768 ou o SecP256r1MLKEM768
- `PQC_PURO`: aceitou o MLKEM1024
- `CLASSICO`: TLS funcionando, mas sem PQC
- `SEM_TLS13`: só TLS 1.2 ou inferior
- `INACESSIVEL`: erro de DNS, timeout ou recusa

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
├── listas/          # CSVs de domínios por setor (dominio, setor, fonte)
├── coletor/         # programa Go: lê a lista, testa, grava resultados
├── dados/           # banco SQLite com todas as medições
├── analise/         # scripts de estatística e gráficos (Python ou Go)
├── painel/          # página HTML estática com os resultados
└── PRE_PROJETO_TCC.md
```

**Tabela principal (SQLite) — `medicoes`:**
`id, data_hora, dominio, setor, ip, asn, organizacao_asn, pais_ip, cdn, gerenciamento, tls_versao, grupo_classico, suporta_x25519mlkem768, suporta_secp256r1mlkem768, suporta_mlkem1024, alg_assinatura_cert, classificacao, erro, tempo_ms`

## 10. Fases de desenvolvimento (uma por vez)

| Fase | Entrega | Critério de "pronto" |
|---|---|---|
| **F0 – Ambiente** | Go, OpenSSL ≥ 3.5, git e pasta do projeto | `go version` e `openssl version` funcionando; repositório criado |
| **F1 – Prova de conceito** | Programa que testa **1 domínio** | Testar um site sabidamente com PQC (ex.: um atrás da Cloudflare) e um sem; os resultados batem com o `openssl s_client` |
| **F2 – Coletor em lote** | Lê CSV, aplica limite de taxa e timeout e grava no SQLite | Roda numa lista de teste de ~20 domínios sem travar; erros registrados, não ignorados |
| **F3 – Listas por setor** | CSVs de cada setor com a fonte documentada | Cada lista tem origem verificável e duplicatas removidas |
| **F4 – Enriquecimento** | ASN, país, detecção de CDN e classificação `PROVEDOR`/`PROPRIO` | Amostra conferida manualmente |
| **F5 – Coleta oficial** | Primeira medição completa | Base de dados íntegra; % de inacessíveis documentado |
| **F6 – Análise** | Estatísticas por setor, testes de H1 a H3 e gráficos | Cada número do texto reproduzível por script |
| **F7 – Painel e série histórica** | Página pública e coleta mensal agendada | Painel atualiza com nova medição sem trabalho manual |
| **F8 – Escrita** | Monografia e artigo curto | Revisado pelo orientador |

## 11. Cronograma (ajustar ao calendário da Fatec)

| Mês | Atividades |
|---|---|
| 1 | Revisão bibliográfica, validação com orientador, F0–F1 |
| 2 | F2–F3 |
| 3 | F4–F5 (primeira coleta oficial) |
| 4 | F6 (análise) e segunda coleta |
| 5 | F7 (painel) e terceira coleta, escrita |
| 6 | Finalização da monografia, artigo e apresentação |

Ter **pelo menos 3 coletas mensais** permite mostrar a evolução no tempo, o que fortalece muito o trabalho.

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
