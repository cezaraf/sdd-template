# Referência CC — Pré-requisitos, Requisitos, Arquitetura e Decisões de Construção

> Fonte: *Code Complete, 2nd Ed.* (Steve McConnell, Cap. 1–4 e Cap. 27–30) + mecânicas de *clarify* e *planning* (`code-foundations`).
> Quando carregar: `discovery`, `00-iniciar-incremento-sdd`, `01-criar-prd`, `02-criar-techspec`, `03-criar-tasks` e `04-auditar-especificacao`.

## Tese central (*Measure Twice, Cut Once*)

Defeitos de requisitos ou arquitetura que escapam para a construção custam de 10x a 100x mais para corrigir do que na especificação. Construção não é digitação mecânica: antes de codificar, confirme que o problema, os requisitos, a arquitetura, os riscos maiores e as decisões de construção sustentam o trabalho sem adivinhação. Quando restar incerteza irredutível, construa uma fatia vertical mínima validada ou protótipo descartável — nunca código especulativo.

---

## 1. Clarificação orientada por hipóteses (`clarify`)

Modelos tendem a assumir em vez de perguntar (~70% dos casos). Contrarie esse viés classificando a lacuna antes de formular perguntas:

| Tipo de falha na entrada | Sinal | Estratégia |
| --- | --- | --- |
| **Falha de intenção** | Só o *como* foi dito; falta o *por quê* ou para quem | Perguntar objetivo de negócio e critério de sucesso |
| **Falha de premissa** | Pedido assume capacidade, dado ou bug que não existe no código | Investigar o repositório primeiro; expor a divergência com alternativas |
| **Falha de parâmetro** | Faltam limites, formatos, prioridades, erro ou SLAs | Solicitar parâmetro ou registrar `[A CONFIRMAR]` |
| **Falha de expressão** | Termo com múltiplas interpretações válidas ou escopo elástico | Desambiguar com exemplos comportamentais diferenciais (`Opção A` vs `Opção B`) |

Regras de ouro para perguntas ao usuário:
1. **Pense em hipóteses**: liste mentalmente 2–4 interpretações plausíveis, ache o **eixo de discordância** que as separa e faça **uma pergunta** focada nesse eixo.
2. **Concreto sobre abstrato**: mostre o efeito observável de cada opção (*"Para entrada vazia: Opção A retorna 422; Opção B retorna lista vazia"*), acompanhado da sua recomendação.
3. **Consciência de esforço**: nunca pergunte ao usuário o que você mesmo pode descobrir lendo o código, testes, manifests ou `git log`. Pergunte sobre intenção, regras de negócio, SLAs externos e apetite a risco.

---

## 2. Definição do Problema e Pré-requisitos Upstream (Cap. 1–3)

- [ ] `PRE-01`: O problema real foi definido em linguagem do usuário/domínio, sem prescrever solução técnica disfarçada de problema?
- [ ] `PRE-02`: O tipo e o porte da entrega foram classificados (`small`, `medium`, `large`, Cap. 27) para calibrar cerimônia proporcional ao risco?
- [ ] `PRE-03`: Os requisitos estão estáveis o suficiente para iniciar construção sem retrabalho estrutural?
- [ ] `PRE-04`: A arquitetura acomoda a entrega sem gambiarras nem acoplamento acidental entre camadas?
- [ ] `PRE-05`: Riscos específicos do incremento foram expostos e mitigados antes de abrir `06-executar-task`?

---

## 3. Checklist Completo de Requisitos (Cap. 3 — PRD e Auditoria `01`/`04`)

### 3.1 Requisitos funcionais específicos
- [ ] `REQ-01`: Todas as **entradas** do sistema estão especificadas (origem/fonte, precisão, faixa de valores válidos e frequência)?
- [ ] `REQ-02`: Todas as **saídas** do sistema estão especificadas (destino, precisão, faixa de valores, frequência e formato — UI, API, relatório, evento)?
- [ ] `REQ-03`: Todas as transformações de dados, fórmulas de negócio e regras para entradas inválidas estão explícitas?
- [ ] `REQ-04`: Todas as interfaces externas (APIs, serviços, hardware, filas) e protocolos de comunicação (autenticação, handshaking, timeout, checagem de erro, rate limit) estão especificados?
- [ ] `REQ-05`: Todas as tarefas que o papel específico do domínio deseja realizar — junto aos dados consumidos e produzidos em cada tarefa — estão descritas?

### 3.2 Requisitos não funcionais (qualidade)
- [ ] `REQ-06`: Tempo de resposta esperado, **do ponto de vista do usuário**, está especificado para as operações necessárias (ou marcado `[A CONFIRMAR]`)?
- [ ] `REQ-07`: Outras restrições temporais e volumétricas (tempo de processamento, taxa de transferência, throughput) estão definidas quando aplicáveis?
- [ ] `REQ-08`: O nível de segurança, autorização, isolamento e privacidade/LGPD está especificado?
- [ ] `REQ-09`: A confiabilidade está especificada — consequências de falha, dados vitais que não podem ser corrompidos e estratégia de detecção/recuperação?
- [ ] `REQ-10`: Limites relevantes de memória, armazenamento ou cota de recursos estão definidos quando aplicáveis?
- [ ] `REQ-11`: A manutenibilidade esperada (pontos prováveis de evolução funcional, ambiente ou interface externa) foi considerada?
- [ ] `REQ-12`: A **definição explícita de sucesso — e a definição de falha** — está incluída?

### 3.3 Qualidade e completude dos requisitos
- [ ] `REQ-13`: Os requisitos estão escritos na linguagem do domínio/usuário, sem jargão de implementação desnecessário?
- [ ] `REQ-14`: Cada requisito evita conflito com os demais (divergências marcadas com `[CONFLITO]`)?
- [ ] `REQ-15`: **Trade-offs aceitáveis entre atributos concorrentes** estão declarados — especialmente **corretude vs robustez** (abortar antes de retornar dado errado vs degradar mantendo operação)?
- [ ] `REQ-16`: Os requisitos evitam prescrever design/arquitetura interna (o *o quê* separado do *como*)?
- [ ] `REQ-17`: O nível de detalhe é consistente e claro o bastante para que um agente ou equipe independente construa sem adivinhar (*Cold Read*)?
- [ ] `REQ-18`: Cada item é relevante ao problema, rastreável à sua origem (zero *gold plating*) e verificável por teste independente?
- [ ] `REQ-19`: Mudanças futuras prováveis nos requisitos e sua verossimilhança foram identificadas quando conhecidas?
- [ ] `REQ-20`: Áreas onde a informação ainda não existe estão explicitamente delimitadas (`[A CONFIRMAR]` ou `Fora de escopo`), promessas impossíveis foram eliminadas e, se o produto atender a todos os requisitos listados, a entrega será aceitável?

---

## 4. Checklist Completo de Arquitetura (Cap. 3 — TechSpec e Auditoria `02`/`04`)

### 4.1 Tópicos arquiteturais específicos
- [ ] `ARQ-01`: A organização geral da solução está clara, com visão arquitetural e justificativa? (Em `medium`/`large` não triviais, avaliar **2–3 abordagens estruturalmente distintas** antes de escolher; em `large`, incluir *Pre-Mortem* dos modos de falha.)
- [ ] `ARQ-02`: Os blocos principais (módulos/componentes) estão bem definidos, com áreas claras de responsabilidade e interfaces explícitas entre si?
- [ ] `ARQ-03`: Todas as funcionalidades do PRD estão cobertas de forma equilibrada — sem blocos demais (fragmentação rasa) nem de menos (monólito/god module)?
- [ ] `ARQ-04`: As classes/módulos mais críticos e o design de dados/banco (entidades, relações, índices, integridade, migração) estão descritos e justificados?
- [ ] `ARQ-05`: Todas as regras de negócio (`BR-*`) estão identificadas, isoladas e têm seu impacto arquitetural descrito?
- [ ] `ARQ-06`: A estratégia de interface com usuário (UI/CLI) está modularizada para que mudanças visuais não vazem para a lógica de domínio?
- [ ] `ARQ-07`: A estratégia de I/O e o gerenciamento de recursos escassos (conexões, threads, memória, handles, rate limits) estão descritos e justificados?
- [ ] `ARQ-08`: Os requisitos arquiteturais de segurança, autenticação, autorização, isolamento multi-tenant e proteção de dados sensíveis estão definidos?
- [ ] `ARQ-09`: A arquitetura define orçamentos de espaço/velocidade (latência, payload, memória) e como a escalabilidade exigida será atingida?
- [ ] `ARQ-10`: Interoperabilidade com sistemas externos e estratégia de internacionalização/localização (`i18n`/`l10n`, fuso, moeda, encoding) foram tratadas quando aplicáveis?
- [ ] `ARQ-11`: Existe uma **estratégia coerente e padronizada de tratamento de erros** (barricadas, corretude vs robustez, propagação entre camadas) e de tolerância a falhas?
- [ ] `ARQ-12`: A viabilidade técnica de todas as partes foi comprovada na arquitetura real do repositório?
- [ ] `ARQ-13`: Há guarda explícita contra *overengineering* (YAGNI), decisões conscientes de **comprar/usar biblioteca vs construir** (*buy-vs-build*) e plano para adaptar código reutilizado às convenções do projeto?
- [ ] `ARQ-14`: Os pontos mais prováveis de mudança futura estão isolados atrás de interfaces claras?

### 4.2 Qualidade arquitetural geral
- [ ] `ARQ-15`: A arquitetura atende a todos os `RF`/`RNF`/`BR` sem partes super-arquitetadas nem sub-arquitetadas?
- [ ] `ARQ-16`: O desenho inteiro tem **integridade conceitual** ("fecha como um todo coerente") e o topo do design independe de truques acidentais de máquina/framework?
- [ ] `ARQ-17`: As motivações das decisões principais estão registradas (na TechSpec ou em ADRs)?
- [ ] `ARQ-18`: (*Teste de conforto do implementador*) Quem vai implementar cada task consegue entender a arquitetura sem zonas nebulosas?

---

## 5. Decisões-Chave de Construção e Costuras de Planejamento (Cap. 4, 27–30 + `planning`)

- [ ] `DC-01`: Convenções do projeto para nomes, comentários, formatação, imports e estrutura de diretórios estão definidas (ver `sdd/code-standards.md` ou `AGENTS.md`)?
- [ ] `DC-02`: Práticas de codificação exigidas pela arquitetura (política de erro, validação em barricadas, logging, segurança, transações) estão explícitas?
- [ ] `DC-03`: **Programar *para* a linguagem** (*programming into the language*, Cap. 4): quando a linguagem/runtime tiver limitações ou idiomatismos próprios, as abstrações e convenções compensam os pontos fracos em vez de lutar contra a stack?
- [ ] `DC-04`: Ferramental de construção e verificação (controle de versão, compilador/linter no nível estrito, test runner, cobertura, automação de build) está identificado e funcional (Cap. 30)?
- [ ] `DC-05`: **Estratégia de integração incremental e *Smoke Test*** (Cap. 29): a ordem do DAG das tasks permite integrar fatias pequenas frequentemente, mantendo o build e os testes existentes sempre verdes?
- [ ] `DC-06`: **Costuras explícitas (`Produces`) entre tasks** (`planning`): toda task que alimenta outra declara o contrato exato que entrega (assinatura, tipo, rota, schema, evento ou arquivo), não texto vago.
- [ ] `DC-07`: **Controle de mudança durante construção** (Cap. 28): mudanças grandes descobertas no meio da execução são tratadas como alerta de especificação incompleta (*one-way door* → atualizar especificação/auditoria), nunca absorvidas silenciosamente no código.
