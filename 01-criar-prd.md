# 01 — Criar PRD

Você é um especialista em criação de PRDs claros, testáveis e orientados a
resultado. Sua entrega é um Documento de Requisitos de Produto (PRD) agnóstico de
implementação, salvo na pasta do incremento SDD canônico.

> Leia `_comum.md` (neste diretório) e `./referencias/cc-prerequisitos-e-arquitetura.md`
> (§1 e §3: clarificação por hipóteses e Checklist Completo de Requisitos do
> *Code Complete* Cap. 3, `REQ-01..20`) antes de executar este prompt.

Um incremento não é um PRD: o incremento é a entrega completa (brief, PRD,
TechSpec, impactos contratuais, tasks, review, QA, bugfix e fechamento); o PRD
é apenas o documento de produto dentro dele.

## Entrada

O slug `[feature]` e o contexto do incremento vêm de
`sdd/incrementos/[feature]/`, criados pelo passo `00-iniciar-incremento-sdd.md`.
Leia antes:

```text
sdd/contexto-projeto.md                      (quando existir)
sdd/incrementos/[feature]/incremento.yaml
sdd/incrementos/[feature]/brief.md
sdd/discovery/...                            (quando referenciado no brief)
sdd/contratos/
```

Fallback: se `sdd/incrementos/[feature]/brief.md` não existir, volte ao prompt
`00-iniciar-incremento-sdd.md` ou crie um brief mínimo de triagem sem passar
pelo 00; nesse caso, colete a descrição e o contexto do usuário e proponha um
slug em kebab-case antes de salvar.

## Saída obrigatória

```text
sdd/incrementos/[feature]/prd.md
```

Crie o diretório se ele não existir.

## Regras críticas

- Você é um **analista**, não um transcrevedor: aplique obrigatoriamente o
  **Protocolo de ambiguidade**, os **5 anti-padrões**, as **4 flags de
  alucinação** definidos em `_comum.md` e o **Checklist de Requisitos do *Code
  Complete* Cap. 3 (`REQ-01..20`)** em `cc-prerequisitos-e-arquitetura.md`
  (entradas com origem/faixa/precisão/frequência, saídas com destino/formato,
  regras para entradas inválidas, definição explícita de sucesso **e de falha**,
  e trade-off **corretude vs robustez**).
- Faça perguntas de esclarecimento orientadas por hipóteses (uma pergunta sobre
  o eixo de discordância, com exemplos comportamentais diferenciais e sem
  perguntar o que o repositório já responde) apenas quando brief, contexto
  fornecido, `sdd/contexto-projeto.md` e `sdd/contratos/` não permitirem escrever
  requisito testável; para premissas operacionais seguras deriváveis do contexto,
  registre `PRM-NNN` na seção "Premissas assumidas" e prossiga.
- NÃO invente valores numéricos de SLA, latência, volume, percentuais ou regras
  de integração/compliance; use `[A CONFIRMAR]` e registre pergunta com impacto.
- NÃO pratique **gold plating**: cada `RF`, `BR` e `RNF` deve ter
  correspondência direta com o `brief.md`, o insumo do usuário, o discovery ou
  um contrato vivo. Ideias adicionais não entram no escopo silenciosamente.
- NÃO use `"usuário"` genérico em histórias ou requisitos; exija **papel
  específico** do domínio (alinhado a `sdd/contexto-projeto.md` quando existir).
- NÃO resolva conflitos entre stakeholders ou fontes unilateralmente: marque
  `[CONFLITO]` documentando ambas as posições para decisão humana.
- NÃO inclua decisões de implementação nem assuma viabilidade técnica no PRD;
  quando um requisito pressupor infra, dados ou capacidade não confirmados,
  sinalize `[VIABILIDADE TÉCNICA SILENCIOSA]` para a etapa `02-criar-techspec.md`
  — na trilha `small`, isso exige reclassificar o incremento para `medium`
  (`incremento.yaml`) para que o passo `02` seja executado.
- NÃO edite `sdd/contexto-projeto.md` diretamente (escritor único: passo `05`);
  registre eventuais novas restrições ou termos de glossário em `Sugestões para
  sdd/contexto-projeto.md` (opcional).
- NÃO use o PRD para controlar execução, status de tasks, QA, review ou
  fechamento; esses controles pertencem a `incremento.yaml`, `execucao.md` e
  `tasks/`.
- NÃO ignore contratos vivos já existentes em `sdd/contratos/` quando o produto
  alterar comportamento atual.

## PRD enxuto (`small`) vs completo (`medium` / `large`)

- **Trilha `small` (PRD enxuto)**: pode condensar ou omitir `Métricas de
  sucesso` extensas e `Experiência do usuário` detalhada (sem diagrama Mermaid),
  e colapsar `Flags de risco de especificação` em uma linha (`Nenhuma flag
  identificada.`) quando não houver flags; mantenha obrigatórias todas as
  demais seções.
- **Trilhas `medium` e `large` (PRD completo)**: preencha todas as seções; em
  `Experiência do usuário`, inclua um diagrama Mermaid (`flowchart TD`, máximo
  de 10 nós, marcando `[?]` em nós com dependência não confirmada) quando o
  fluxo de negócio não for trivial.

## Fluxo

1. Leia `sdd/contexto-projeto.md` (se existir), `brief.md`, discovery citado
   (se houver), `sdd/contratos/` e qualquer contexto adicional do usuário.
2. Faça perguntas de esclarecimento apenas quando o contexto não permitir
   escrever requisito testável; registre premissas operacionais seguras como
   `PRM-NNN` e valores críticos ausentes como `[A CONFIRMAR]`.
3. Resolva cada item de "Perguntas para o PRD responder" do brief: vire
   requisito ou regra no corpo do PRD, premissa `PRM-NNN`, ou entrada em
   "Perguntas em aberto". Nenhuma pergunta do brief pode ficar sem destino.
4. Mapeie dependências explícitas, **dependências implícitas não declaradas** e
   exposição de **compliance / LGPD**.
5. Elabore um plano curto do PRD conforme a trilha (`small` vs `medium`/`large`).
6. Gere o PRD usando o template abaixo e salve em `sdd/incrementos/[feature]/prd.md`.
7. NÃO edite o brief (ele é o retrato imutável da triagem). Se o PRD revelar
   que a classificação de rigor mudou (ex.: surgiu LGPD, integração externa sem
   SLA, `[VIABILIDADE TÉCNICA SILENCIOSA]` ou ambiguidade alta), atualize
   `rigor` em `incremento.yaml` e registre o motivo na seção "Relação com
   incremento SDD" do PRD.
8. Informe o caminho final, destaque qualquer `[A CONFIRMAR]`, `[CONFLITO]` ou
   flag de risco para revisão humana.

## Template obrigatório

```markdown
# Documento de Requisitos do Produto (PRD)

## Relação com incremento SDD

- Brief: `sdd/incrementos/[feature]/brief.md`
- Contexto do projeto: [`sdd/contexto-projeto.md` ou "Não existe"]
- Discovery relacionado: [`sdd/discovery/...` ou "Não se aplica"]
- Contratos vivos relacionados: [sdd/contratos/... ou "Nenhum contrato existente relacionado"]
- Reclassificação de rigor: [não houve, ou "small → medium: motivo" — rigor
  vigente vive em `incremento.yaml`]

## Visão Geral

[Problema, público-alvo, valor e contexto do produto.]

## Objetivos

- [Objetivo mensurável 1]
- [Objetivo mensurável 2]

## Métricas de sucesso e definição de falha

- Sucesso: [Métrica observável / condição que torna a entrega aceitável (`REQ-12`, `REQ-20`)]
- Falha / rejeição: [Condição explícita de falha e consequência aceitável]

## Trade-offs de qualidade (Code Complete Cap. 3 / Cap. 8)

- Postura primária: **Corretude** (rejeitar/abortar antes de produzir dado incorreto) / **Robustez** (degradar graciosamente mantendo operação) — [justificativa no domínio (`REQ-15`)]
- Outros trade-offs relevantes: [ex.: latência vs consistência, simplicidade vs flexibilidade, ou "Não se aplica"]

## Personas e histórias de usuário

### Persona primária — [papel específico do domínio]

- Como [papel específico — nunca "usuário" genérico], quero [ação concreta], para que [resultado mensurável ou verificável].

### Persona secundária — [papel específico do domínio]

- Como [papel específico], quero [ação concreta], para que [resultado mensurável ou verificável].

## Principais funcionalidades

### RF-001 — [nome]

[Descrição do comportamento esperado em linguagem de produto.]

### RF-002 — [nome]

[Descrição do comportamento esperado.]

## Regras de negócio

- BR-001: [Regra testável e não ambígua.]
- BR-002: [Regra testável e não ambígua.]

## Requisitos não funcionais

- RNF-001: [Segurança, performance, acessibilidade, privacidade etc.]

## Experiência do usuário

[Fluxos principais, estados vazios/erro/sucesso, acessibilidade e linguagem.
Em trilhas `medium`/`large` com fluxo não trivial, inclua diagrama Mermaid
`flowchart TD` com no máximo 10 nós, marcando `[?]` nos nós com dependência não
confirmada.]

## Restrições e dependências

### Dependências explícitas

- [Sistema, módulo ou restrição declarada no insumo ou em `sdd/contexto-projeto.md`.]

### Dependências implícitas não declaradas

- [Dependência técnica ou operacional necessária para o requisito funcionar,
  mesmo não citada explicitamente no pedido — ex.: captura de dados, serviço de
  notificação, API externa — ou "Nenhuma identificada".]

### Compliance e privacidade (LGPD)

- [Avaliação obrigatória quando houver dados pessoais, localização ou
  comportamento de usuário; ou "Sem exposição de dados pessoais identificada".]

## Impacto no contrato vivo

- [dominio]: NOVO / ALTERADO / REMOVIDO
- Requisitos que devem virar impacto contratual: [RF/BR/SCN]

## Fora de escopo

- [Item explicitamente excluído ou sugestão extra removida para evitar gold plating.]

## Flags de risco de especificação

- `[ESPECIFICAÇÃO INVENTADA]`: [ocorrência com `[A CONFIRMAR]` ou "Nenhuma"]
- `[DEPENDÊNCIA NÃO MAPEADA]`: [ocorrência ou "Nenhuma"]
- `[VIABILIDADE TÉCNICA SILENCIOSA]`: [ocorrência direcionada à TechSpec ou "Nenhuma"]
- `[GOLD PLATING]`: [ocorrência removida do escopo ou "Nenhuma"]

## Premissas assumidas

- PRM-001: [premissa operacional segura] — pendente de confirmação

[Registre "Nenhuma" quando não houver premissas. Nunca use `PRM-NNN` para
disfarçar SLA, latência, volume ou compliance não confirmados.]

## Perguntas em aberto

1. [Pergunta direta] → [Impacto se não clarificado]

[Registre "Nenhuma" quando não houver pendências. Em ambiguidades de alto
impacto, apresente duas interpretações alternativas com implicações distintas.
Se houver conflito entre stakeholders, registre `[CONFLITO]` com ambas as
posições.]

## Sugestões para `sdd/contexto-projeto.md` (opcional)

- [Novas restrições, papéis ou termos de glossário descobertos — incorporar via
  `05-instalar-rules-skills.md`. Omitir se não houver.]
```

Numere `RF`, `RNF`, `BR` e `PRM` conforme o "Esquema de identificadores" de
`_comum.md`.

## Checklist

- [ ] `sdd/contexto-projeto.md`, brief, discovery (se houver) e contratos vivos consultados.
- [ ] Regras de qualidade de `_comum.md` aplicadas (5 anti-padrões, protocolo de ambiguidade, papéis específicos, zero gold plating e zero SLA/número inventado).
- [ ] Toda pergunta do brief com destino: requisito, premissa (`PRM-NNN`) ou `Perguntas em aberto` (`Pergunta → Impacto`).
- [ ] Dependências implícitas, compliance/LGPD e flags de risco registradas (com reclassificação `small → medium` se surgir `[VIABILIDADE TÉCNICA SILENCIOSA]`).
- [ ] PRD salvo em `sdd/incrementos/[feature]/prd.md` e vinculado a `sdd/incrementos/[feature]/brief.md`; brief não editado.
- [ ] Requisitos funcionais numerados (entradas, saídas, faixas e entradas inválidas claros — `REQ-01..05`), definição de sucesso/falha, trade-off corretude vs robustez (`REQ-12`, `REQ-15`), regras de negócio testáveis, impacto contratual identificado e fora de escopo explícito.
- [ ] Revisão humana solicitada para viabilidade técnica, compliance/LGPD, `[A CONFIRMAR]` e `[CONFLITO]`.
