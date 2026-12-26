# SDD Template — Contratos Vivos + CLI `sdd` (Ralph Loop)

Este repositório é um template para conduzir desenvolvimento orientado por
especificação com agentes de IA, BDD, contratos vivos, engenharia de construção
baseada em *Code Complete (2nd Ed., Steve McConnell)* + mecânicas do
`code-foundations`, e uma CLI própria (`sdd`) em Go com validador determinístico
e Ralph Loop em TUI interativa (Bubble Tea).

Em termos simples: antes de pedir para um agente sair programando, este fluxo
obriga o projeto a explicar o que será entregue, por que será entregue, como
será implementado, como será testado, como será revisado e como o conhecimento
final voltará para a documentação viva do sistema.

## A Ideia Em Uma Frase

Cada entrega nasce como um `incremento` unificado em `sdd/incrementos/[feature]/`,
vira tasks validadas pela CLI `sdd`, passa por auditoria, implementação (manual
ou via `sdd run` em sessões frescas), review, QA e bugfix, e no final atualiza
o `contrato vivo` do sistema.

## Para Quem Serve

Use este template quando você quer que agentes trabalhem com previsibilidade em
um projeto real: regras de negócio que não podem ser interpretadas livremente,
contratos entre backend e frontend, rastreabilidade de requisito até teste,
auditoria antes de implementar, QA depois de implementar e documentação viva
que não fica desatualizada.

Para uma alteração muito pequena, o fluxo pode ser enxuto (trilha `small`).
Para uma feature grande, o fluxo completo evita que a IA implemente algo certo
do jeito errado. As trilhas de rigor (`small`, `medium`, `large`) são
escolhidas no passo `00`.

Nunca trabalhou com SDD ou contratos vivos? Comece pelo
[guia para leigos](docs/guia-para-leigos.md) — analogias, uma entrega narrada
do começo ao fim e perguntas de iniciante.

## Conceitos

### Contrato Vivo

O contrato vivo é a descrição versionada do comportamento atual do sistema,
organizada por domínio em `sdd/contratos/[dominio]/contrato.md`. Pense nele
como o manual oficial do que o sistema promete fazer hoje:

```text
O sistema faz isto hoje.
Quando acontece X, deve responder Y.
Quando o usuário tenta Z, deve ver W.
```

Ele não é plano futuro: representa o que já foi consolidado. Ele só é alterado
no fechamento do incremento (passo `10`). Durante a entrega, mudanças de
comportamento são planejadas como `impacto contratual`
(`sdd/incrementos/[feature]/impacto-contratual/`), classificadas como `NOVO`,
`ALTERADO` ou `REMOVIDO`.

### Incremento

Um incremento é uma entrega em andamento. Ele fica em
`sdd/incrementos/[feature]/` e guarda o contexto completo: intenção, execução,
impactos no contrato vivo e relatório de fechamento. O `incremento.yaml` é a
ficha da entrega e carrega o `status` do ciclo de vida (`proposto` →
`especificado` → `em_execucao` → `consolidado`, com `bloqueado` possível em
qualquer etapa — ver `_comum.md`).

### PRD

PRD significa Documento de Requisitos de Produto. Ele fica em
`sdd/incrementos/[feature]/prd.md` e explica a entrega do ponto de vista de
produto: problema, usuário, valor, regras de negócio, requisitos e fora de
escopo. Obrigatoriedade de PRD/TechSpec por trilha: ver `_comum.md`.

### Incremento Vs PRD

Incremento e PRD não são a mesma coisa. O jeito mais simples de entender:

```text
Incremento = a pasta/entrega inteira em andamento
PRD        = um documento de produto dentro dessa entrega
```

Um incremento organiza tudo que pertence a uma entrega: brief, PRD, TechSpec,
impacto contratual, tasks, cenários, auditoria, review, QA, bugs e fechamento.
O PRD é apenas um desses artefatos. Ele descreve o que o produto precisa
entregar e por quê. Ele não executa task, não guarda status operacional, não
substitui TechSpec, não registra QA e não atualiza contrato vivo.

| Pergunta | Incremento | PRD |
| --- | --- | --- |
| O que é? | A unidade completa de entrega. | Um documento de requisitos de produto. |
| Onde fica? | `sdd/incrementos/[feature]/` | `sdd/incrementos/[feature]/prd.md` |
| Nasce quando? | No passo `00`. | No passo `01`. |
| Serve para quê? | Agrupar, rastrear, executar e fechar a entrega. | Explicar objetivo, usuário, valor, regras e escopo. |
| Contém tarefas? | Sim, em `tasks/` e `execucao.md`. | Não. |
| Contém decisão técnica? | Pode apontar para TechSpec e ADRs. | Não deve conter decisão técnica. |
| Contém QA/review/bugs? | Sim, como parte do ciclo da entrega. | Não. |
| Atualiza contrato vivo? | Sim, no fechamento. | Não diretamente. |

Exemplo de artefatos relacionados ao mesmo incremento:

```text
Incremento: filtrar-tarefas-por-status

sdd/incrementos/filtrar-tarefas-por-status/brief.md
sdd/incrementos/filtrar-tarefas-por-status/prd.md
sdd/incrementos/filtrar-tarefas-por-status/techspec.md
sdd/incrementos/filtrar-tarefas-por-status/execucao.md
sdd/incrementos/filtrar-tarefas-por-status/impacto-contratual/tarefas/contrato.md
sdd/incrementos/filtrar-tarefas-por-status/tasks/task_01.md
sdd/incrementos/filtrar-tarefas-por-status/qa/task_01-qa-report.md
```

Nesse exemplo, o incremento é `filtrar-tarefas-por-status`. O PRD é somente o
arquivo `prd.md` dentro do conjunto de artefatos dessa entrega.

### Contexto do Projeto, Padrões de Código e Discovery (opcional)

- **Contexto do projeto** (`sdd/contexto-projeto.md`): memória persistente do
  que não aparece em pedidos isolados — perfis válidos de usuário, sistemas
  legados, rate limits e SLAs de integradores, compliance/LGPD, postura padrão
  de **corretude vs robustez**, restrições contratuais e glossário do domínio.
  Criado e mantido exclusivamente no passo `05` e incluído no contexto canônico
  do fluxo SDD (especialmente relevante em `discovery` e `00`–`04`).
- **Padrões de código do projeto** (`sdd/code-standards.md`): guia enxuto
  (`< 300` linhas, rastreado por `<!-- base-commit: ... -->`) gerado no passo
  `05` a partir do código real do repositório, com pares contrastivos `CERTO` vs
  `ERRADO`, estratégia de erros, direção de imports, testes e arquivos
  exemplares (*gold standards*). Impede que LLMs caiam em código genérico.
- **Módulos de referência *Code Complete*** (`referencias/cc-*.md`, instalados
  em `sdd/prompts/referencias/` ou `~/.sdd/prompts/referencias/`): 10 módulos
  temáticos cobrindo todos os capítulos e checklists do *Code Complete (Cap.
  1–35)* + mecânicas do `code-foundations`. São carregados **sob demanda** por
  etapa e pelo campo `references:` de cada `task_NN.md` (sem inflar o contexto
  de sessões que não precisam deles).
- **Discovery** (`sdd/discovery/YYYY-MM-DD-[tema].md`): etapa opcional pré-`00`
  (`/cz-discovery`) para transcrições de reuniões ou briefings extensos com
  múltiplos stakeholders. Extrai domínios com nível de confiança, conflitos
  (`[CONFLITO]`), falhas de intenção/premissa/parâmetro/expressão, *Cold Read* e
  uma fila de **incrementos candidatos** prontos para entrar no passo `00`.

### BDD e Gherkin

BDD descreve comportamento esperado em cenários claros, com resultado
observável, para que produto, engenharia e QA concordem sobre o que a entrega
faz. Neste template, os cenários ficam em
`sdd/incrementos/[feature]/tasks/feature/NNN__task.feature` e cada cenário recebe um
ID `SCN-NNN` rastreável até teste (esquema de identificadores em `_comum.md`).

```gherkin
# language: pt

@FEAT-001
Funcionalidade: Filtro de tarefas por status
  Como responsável pelo projeto
  Quero filtrar tarefas por status
  Para que eu visualize apenas itens no estado desejado sem ruído

  @SCN-001
  Cenário: Exibir apenas tarefas abertas
    Dado que existem 2 tarefas abertas e 1 concluída
    Quando o responsável pelo projeto filtra pelo status "abertas"
    Então a listagem exibe exatamente as 2 tarefas abertas

  @SCN-002
  Cenário: Filtro sem resultados
    Dado que existem apenas tarefas concluídas
    Quando o responsável pelo projeto filtra pelo status "abertas"
    Então a listagem exibe 0 itens e o estado vazio "Nenhuma tarefa encontrada"
```

## Estrutura De Pastas

A regra geral é simples:

```text
sdd/config.toml         = defaults da CLI `sdd` (agente, esforço, tipos de task)
sdd/contexto-projeto.md = glossário, papéis, legado, SLAs, compliance e postura corretude vs robustez
sdd/code-standards.md   = exemplos DO/DON'T, erros, convenções e arquivos exemplares do repositório
sdd/prompts/referencias/= 10 checklists temáticos do Code Complete carregados sob demanda (cc-*.md)
sdd/discovery/          = análises pré-00 de transcrições/briefings extensos (opcional)
sdd/contratos/          = o que o sistema faz hoje
sdd/incrementos/        = o que estamos entregando agora (tudo unificado por feature)
sdd/historico/          = o que já foi entregue e consolidado
```

Depois de usar o fluxo em um projeto, a estrutura esperada fica assim:

```text
sdd/
  config.toml
  contexto-projeto.md
  code-standards.md
  prompts/
    _comum.md  00-*.md … 10-*.md  discovery-requisitos.md
    referencias/cc-*.md
  discovery/
    YYYY-MM-DD-[tema].md
  contratos/
    [dominio]/contrato.md
  incrementos/
    [feature]/
      incremento.yaml
      brief.md
      prd.md
      techspec.md
      execucao.md
      auditoria-especificacao.md
      impacto-contratual/[dominio]/contrato.md
      tasks/
        INDEX.md
        task_NN.md
        feature/NNN__task.feature
      adrs/  reviews/  qa/
      bugs.md  bugfix-report.md
      relatorio-fechamento.md
  historico/
    YYYY-MM-DD-[feature]/
.sdd-logs/                  # logs locais do `sdd run` (ignorado no .gitignore)
```

## Fluxo

```mermaid
flowchart TD
    J["05 Governança local + contexto-projeto.md (bootstrap antes do 1º incremento)"] -.-> DISC
    J -.-> B
    J -.-> K
    RAW["Transcrição longa / múltiplos stakeholders"] -.->|opcional| DISC["Discovery (/cz-discovery)"]
    DISC -.-> B
    A[Ideia ou pedido direto] --> B[00 Iniciar incremento]
    B --> C{Trilha de rigor}
    C -->|small| D[01 PRD enxuto]
    C -->|medium / large| E[01 PRD]
    E --> F["02 TechSpec (medium/large)"]
    D --> G[03 Tasks + BDD + impacto contratual]
    F --> G
    G --> H[04 Auditoria da especificação]
    H -->|PRECISA_AJUSTES ou BLOQUEADO| I[Corrigir artefatos]
    I --> H
    H -->|"PRONTO (gate obrigatório)"| K[06 Executar tasks]
    K --> L[07 Revisar implementação]
    L -->|"REPROVADO / issues P0-P1"| O[09 Corrigir bugs]
    L -->|APROVADO| N[08 QA]
    N -->|Bug encontrado| O
    O -->|re-review| L
    O -->|re-QA| N
    N -->|APROVADO| P[10 Consolidar contrato vivo]
    P --> Q[sdd/contratos atualizado + incremento arquivado em sdd/historico]
```

A implementação (`06`) só começa quando a auditoria (`04`) resulta `PRONTO`.
O mapa de rota por trilha (`small`/`medium`/`large`) está em
[00-iniciar-incremento-sdd.md](00-iniciar-incremento-sdd.md).

## Passos Do Fluxo

| Passo | Objetivo | Arquivo |
| --- | --- | --- |
| Regras comuns | Fonte única de idioma, terminologia, severidade P0–P3, DoD, identificadores, protocolo de ambiguidade, 4 flags de alucinação, 5 anti-padrões, Gherkin e invariantes *Code Complete*. | [_comum.md](_comum.md) |
| Referências CC | 10 módulos sob demanda cobrindo Cap. 1–35 do *Code Complete* + mecânicas do `code-foundations` (pré-requisitos/arquitetura, rotinas/classes, variáveis/nomes/tipos, fluxo de controle, programação defensiva, PPP/clareza, testes/inspeção, depuração científica, refatoração segura e performance/padrões). | [referencias/](referencias/) |
| Discovery (opcional) | Analisar transcrições ou briefings extensos em domínios, falhas de premissa/intenção, conflitos, *Cold Read* e incrementos candidatos (pré-`00`). | [discovery-requisitos.md](discovery-requisitos.md) |
| 00 | Escolher a trilha de rigor (*Measure Twice, Cut Once* / porte Cap. 27) e criar `incremento.yaml` (status `proposto`) e `brief.md` com confiança por domínio. | [00-iniciar-incremento-sdd.md](00-iniciar-incremento-sdd.md) |
| 01 | Transformar a necessidade de produto em PRD claro e testável (Checklist de Requisitos Cap. 3: entradas/saídas/faixas, sucesso e falha, corretude vs robustez, zero gold plating). | [01-criar-prd.md](01-criar-prd.md) |
| 02 | Traduzir o PRD em plano técnico (Checklist de Arquitetura Cap. 3–4 e 8: alternativas estruturais, Pre-Mortem em `large`, barricadas, política de erros, *buy-vs-build* e integração incremental). | [02-criar-techspec.md](02-criar-techspec.md) |
| 03 | Quebrar a entrega em tasks BDD independentes com costuras `produces`, disciplinas `references: [cc-*]`, `security_sensitive`, cenários Gherkin e testes `clean`/`boundary`/*dirty* (Cap. 22). | [03-criar-tasks.md](03-criar-tasks.md) |
| 04 | Auditar a especificação em *Cold Read* (alucinações, checklists Cap. 3/8, costuras `produces` e cobertura de testes) antes de implementar; só `PRONTO` libera a execução. | [04-auditar-especificacao.md](04-auditar-especificacao.md) |
| 05 | Criar ou atualizar a governança local (`AGENTS.md`, `sdd/contexto-projeto.md`, `sdd/code-standards.md`, regras e skills). | [05-instalar-rules-skills.md](05-instalar-rules-skills.md) |
| 06 | Executar tasks carregando `references` (`cc-*`), reúso de padrões, PPP, `Stub → Implement → Validate`, *Test Anchoring* e *Decide-or-Escalate*. | [06-executar-task.md](06-executar-task.md) |
| 07 | Revisar a implementação em modo *Execute-First* com rastreamento `TRACE`, anomalias de fluxo de dados, dimensões *Code Complete* e *Anti-Overcorrection*. | [07-revisar-implementacao.md](07-revisar-implementacao.md) |
| 08 | Validar a entrega como consumidor exercitando fluxos nominais, fronteiras (`0, 1, máx, +1`), entradas sujas (*dirty tests*) e *smoke test*. | [08-executar-qa.md](08-executar-qa.md) |
| 09 | Diagnosticar e corrigir bugs pelo Método Científico em 7 passos (`STABILIZE → LOCATE → HYPOTHESIZE → EXPERIMENT → FIX → TEST → SEARCH`), separando fix de refatoração. | [09-corrigir-bugs.md](09-corrigir-bugs.md) |
| 10 | Aplicar impactos no contrato vivo, checar sincronia documental (`DOC-06`), gerar fechamento e arquivar o incremento. | [10-consolidar-contrato-vivo.md](10-consolidar-contrato-vivo.md) |

Auditoria (04), review (07), QA (08) e bugs (09) usam a mesma escala de
severidade `P0`–`P3` definida em `_comum.md`; `P0`/`P1` abertos bloqueiam a
consolidação.

## Artefatos

| Caminho | Propósito | Criado por |
| --- | --- | --- |
| `sdd/contexto-projeto.md` | Memória de domínio, papéis válidos, legado, SLAs/rate limits, compliance, postura corretude vs robustez e glossário. | [05](05-instalar-rules-skills.md) |
| `sdd/code-standards.md` | Padrões concretos do código real do projeto (`DO/DON'T`, erros, imports, testes e arquivos exemplares com `base-commit`). | [05](05-instalar-rules-skills.md) |
| `referencias/cc-*.md` | 10 módulos temáticos do *Code Complete* instalados junto aos prompts e carregados sob demanda por etapa/task. | [install.sh](install.sh) |
| `sdd/discovery/YYYY-MM-DD-[tema].md` | Análise pré-`00` de transcrições/briefings extensos em domínios, conflitos e incrementos candidatos. | [Discovery](discovery-requisitos.md) |
| `sdd/contratos/[dominio]/contrato.md` | Contrato vivo: comportamento atual e consolidado do domínio. | [10](10-consolidar-contrato-vivo.md) |
| `sdd/incrementos/[feature]/incremento.yaml` | Ficha da entrega: trilha, domínios, caminhos e status do ciclo de vida. | [00](00-iniciar-incremento-sdd.md) |
| `sdd/incrementos/[feature]/brief.md` | Retrato imutável da triagem; congela após o 00 e nunca contém requisitos. | [00](00-iniciar-incremento-sdd.md) |
| `sdd/incrementos/[feature]/execucao.md` | Checklist canônico da execução do incremento. | [03](03-criar-tasks.md) |
| `sdd/incrementos/[feature]/impacto-contratual/[dominio]/contrato.md` | Mudança de comportamento planejada (`NOVO`/`ALTERADO`/`REMOVIDO`). | [03](03-criar-tasks.md) |
| `sdd/incrementos/[feature]/relatorio-fechamento.md` | Recibo final da entrega. | [10](10-consolidar-contrato-vivo.md) |
| `sdd/incrementos/[feature]/prd.md` | Requisitos de produto da entrega. | [01](01-criar-prd.md) |
| `sdd/incrementos/[feature]/techspec.md` | Plano técnico da entrega. | [02](02-criar-techspec.md) |
| `sdd/incrementos/[feature]/tasks/INDEX.md` | Índice humano das tasks e matriz de rastreabilidade. | [03](03-criar-tasks.md) |
| `sdd/incrementos/[feature]/tasks/task_NN.md` | Task executável, pequena e rastreável. | [03](03-criar-tasks.md) |
| `sdd/incrementos/[feature]/tasks/feature/NNN__task.feature` | Cenários Gherkin da task. | [03](03-criar-tasks.md) |
| `sdd/incrementos/[feature]/auditoria-especificacao.md` | Relatório da auditoria (`PRONTO`/`PRECISA_AJUSTES`/`BLOQUEADO`). | [04](04-auditar-especificacao.md) |
| `AGENTS.md`, `.claude/rules/`, `.claude/skills/` | Governança local que ensina agentes a trabalhar no repositório. | [05](05-instalar-rules-skills.md) |
| `sdd/incrementos/[feature]/adrs/` | Decisões arquiteturais com impacto duradouro. | [02](02-criar-techspec.md)/[03](03-criar-tasks.md) |
| `sdd/incrementos/[feature]/reviews/` | `review-report.md` obrigatório (`APROVADO`/`REPROVADO`, gate do 10) e issues do review. | [07](07-revisar-implementacao.md) |
| `sdd/incrementos/[feature]/qa/` | Relatórios de QA por task. | [08](08-executar-qa.md) |
| `sdd/incrementos/[feature]/bugs.md` | Registro de bugs reproduzíveis. | [08](08-executar-qa.md) |
| `sdd/incrementos/[feature]/bugfix-report.md` | Relatório de correção: causa raiz, regressão e revalidação. | [09](09-corrigir-bugs.md) |
| `sdd/historico/YYYY-MM-DD-[feature]/` | Incremento arquivado integralmente no fechamento. | [10](10-consolidar-contrato-vivo.md) |

## Instalação

Uma linha, dentro do repositório do projeto alvo (escopo por projeto) ou em
qualquer lugar (escopo global):

```bash
curl -fsSL https://raw.githubusercontent.com/cezaraf/sdd-template/main/install.sh | bash
```

O instalador:

- copia os prompts canônicos (`discovery-requisitos.md`, `00`–`10`, `_comum.md`
  e os 10 módulos `referencias/cc-*.md`) para `sdd/prompts/` (projeto) ou
  `~/.sdd/prompts/` (global);
- gera as etapas como skills/commands `cz-*` para **Claude Code**
  (`.claude/skills/`), **Codex** (`.agents/skills/` no projeto,
  `~/.codex/skills/` global), **OpenCode** (`.opencode/command/`) e
  **Antigravity** (`.agents/skills/` no projeto, `~/.gemini/config/skills/`
  global) — ex.: `/cz-discovery`, `/cz-iniciar-incremento`, `/cz-criar-prd`,
  `/cz-criar-techspec` (prefixo configurável via `SDD_PREFIX=meu-prefixo`);
- registra as etapas de verificação como **agents** de contexto isolado —
  `cz-auditor-especificacao` (04), `cz-revisor-implementacao` (07) e
  `cz-qa` (08) — em todas as ferramentas (`.claude/agents/`, `.codex/agents/`,
  `.opencode/agent/`, `.agents/agents/` no projeto ou `~/.gemini/config/agents/`
  no global), para que auditoria, review e QA não herdem o viés da sessão que
  implementou; as skills 04/07/08 delegam automaticamente via frontmatter no
  Claude (`context: fork`) e OpenCode (`subtask: true`) e orientam delegação ao
  subagente registrado no Antigravity (`invoke_subagent`) e no Codex;
- no modo projeto, cria `sdd/{contratos,incrementos,historico}`,
  `sdd/config.toml`, adiciona `.sdd-logs/` ao `.gitignore` e grava um bloco SDD
  idempotente no `AGENTS.md`;
- instala a CLI própria **`sdd`** em `~/.local/bin/sdd` (compila localmente via
  `go build` quando Go >= 1.24.2 está disponível, ou baixa o binário
  pré-compilado da GitHub Release correspondente com verificação obrigatória de
  `checksums.txt`).

Variações:

```bash
# escopo explícito
curl -fsSL .../install.sh | bash -s -- --global
curl -fsSL .../install.sh | bash -s -- --project /caminho/do/repo

# só algumas ferramentas; sem CLI sdd; simulação; remoção (remove todo o escopo, ignora --tools)
curl -fsSL .../install.sh | bash -s -- --tools claude,antigravity
curl -fsSL .../install.sh | bash -s -- --skip-cli
curl -fsSL .../install.sh | bash -s -- --dry-run
curl -fsSL .../install.sh | bash -s -- --uninstall

# versão/branch específico; fork próprio
curl -fsSL .../install.sh | bash -s -- --ref 3.0.0
SDD_REPO=usuario/meu-fork curl -fsSL .../install.sh | bash
```

## CLI `sdd` (Validação + Ralph Loop em TUI)

A CLI `sdd` (em Go + Bubble Tea) elimina dependências externas e fornece:

```bash
# Valida incremento.yaml, frontmatter/H1 das tasks, DAG sem ciclos e @SCN-* únicos
sdd validate filtrar-tarefas-por-status
sdd validate filtrar-tarefas-por-status --format json

# Validação estrita antes de consolidar no passo 10 (tasks completed, PRONTO, review/QA por task APROVADO, zero issues/bugs P0-P1 e zero marcadores abertos)
sdd validate filtrar-tarefas-por-status --pre-consolidate

# Visão rápida dos incrementos ativos, próxima task elegível e gates
sdd status
sdd status filtrar-tarefas-por-status

# Ralph Loop com TUI interativa (uma sessão limpa por task na ordem topológica)
sdd run filtrar-tarefas-por-status --agent codex
sdd run filtrar-tarefas-por-status --agent claude --model opus --effort high
sdd run filtrar-tarefas-por-status --agent antigravity --stream
sdd run filtrar-tarefas-por-status --only task_02 --dry-run
```

Na TUI interativa: `↑/↓` navega na fila ou rola o log · `Tab` alterna o foco
entre fila e log · `f` liga/desliga auto-follow · `p` pausa após a task atual ·
`q` pede confirmação para abortar (`Esc` cancela; `Ctrl+C` encerra imediatamente)
e finaliza o processo filho em duas fases (`SIGTERM` → espera → `SIGKILL`). Os
logs completos de cada tentativa ficam fora do repositório versionado, em
`.sdd-logs/[feature]/` (com `.sdd-logs/.gitignore` gerado automaticamente pela
própria CLI, além da entrada no `.gitignore` do projeto). Códigos de saída da
CLI: `0` (sucesso/pausa limpa), `1` (falha de validação ou execução), `2` (uso
ou configuração inválida) e `130` (interrompido via `q`/`Ctrl+C`/`SIGINT`).

### Execução via ACP

O `sdd run` conduz todos os agentes pelo
[Agent Client Protocol](https://agentclientprotocol.com) (ACP v1): sobe o agente
como servidor ACP em stdio, abre uma sessão nova por tentativa, configura modelo,
esforço e modo, envia o prompt da task e acompanha mensagens, tools, plano e
pedidos de permissão. No timeout ou ao abortar, envia `session/cancel` antes de
encerrar o processo.

| `--agent` | Servidor ACP | Requisito |
| --- | --- | --- |
| `claude` | `claude-agent-acp` do PATH ou, se ausente, `npx -y @agentclientprotocol/claude-agent-acp` | Node.js e login no Claude Code |
| `codex` | `codex-acp` do PATH ou, se ausente, `npx -y @agentclientprotocol/codex-acp` | Node.js e login no Codex |
| `opencode` | `opencode acp` | OpenCode com suporte a ACP |
| `antigravity` | `agy acp` | Antigravity CLI com suporte a ACP |
| `custom` | `custom_command` / `--cmd` | comando que inicie um servidor ACP em stdio |

O `npx` usa uma versão fixada no código do `sdd`; instale o adaptador com
`npm install -g` para usar outra versão ou evitar o download na primeira execução.

`--model` aceita os valores que o agente anuncia na sessão (se o valor não
existir, o erro lista as opções). Um `effort` não suportado gera só um aviso.

Não há humano para aprovar permissões, então o `sdd` responde aos pedidos do
agente conforme `sdd/config.toml` (veja `sdd-config.toml.example`):

| `permission_mode` | Resposta aos pedidos de permissão |
| --- | --- |
| `acceptEdits` | aprova edições dentro do workspace e o que estiver em `allowed_tools`; nega o resto |
| `auto` | mesma regra, com o modo automático do agente quando existir (`claude`, `codex`) |
| `bypassPermissions` | aprova tudo |
| `plan` | nega tudo (somente leitura) |

Libere em `allowed_tools` os comandos de gate do projeto (ex.: `Bash(npm test *)`,
`Bash(go test *)`, `Bash(sdd validate *)`). Em comandos compostos, cada parte
precisa estar liberada. O prompt avisa o agente dessa política, e uma recusa não
encerra a task: se ela interromper o turno, o `sdd` retoma a mesma sessão. As
permissões negadas aparecem no log e na mensagem de falha da task.

> `allowed_tools` só decide o que o agente **pergunta**. OpenCode e Antigravity
> executam sem perguntar o que a configuração deles já libera; para restringir,
> ajuste as permissões no próprio agente. No `codex`, o sandbox `workspace-write`
> bloqueia rede por padrão — pré-instale dependências antes de rodar `sdd run`.

Para conferir a integração com os agentes reais (fila com gate, modos de permissão
e aborto), por exemplo após atualizar um deles, rode o teste abaixo. Ele consome a
cota das contas logadas e por isso não roda no CI:

```bash
SDD_LIVE_AGENTS=claude,codex,opencode,antigravity \
  go test ./internal/runner -run TestLive -v -timeout 40m
```

## Como Usar As Skills E Os Agents

### Invocando as etapas

Cada etapa do fluxo é uma skill/command com o mesmo nome nas quatro
ferramentas; muda só a sintaxe de invocação:

| Ferramenta | Sintaxe | Exemplo |
| --- | --- | --- |
| Claude Code | `/nome [argumentos]` | `/cz-criar-prd filtrar-tarefas` |
| OpenCode | `/nome [argumentos]` | `/cz-executar-task filtrar-tarefas task_02` |
| Codex | `$nome [argumentos]` ou menu `/skills` | `$cz-iniciar-incremento painel de clima` |
| Antigravity | `/nome [argumentos]` (App/CLI) ou linguagem natural | `/cz-criar-prd filtrar-tarefas` |

Tudo que vier depois do nome é passado como argumento da etapa — slug do
incremento (`[feature]`), contexto livre, caminhos. Sem argumento, a etapa
pergunta o que precisar. A ordem correta das etapas aparece na descrição de
cada skill (`SDD NN — …`) e no Mapa de rota por trilha do
[00-iniciar-incremento-sdd.md](00-iniciar-incremento-sdd.md).

Sessão típica (trilha `small`):

```text
/cz-iniciar-incremento  quero filtrar tarefas por status
/cz-criar-prd           filtrar-tarefas-por-status
/cz-criar-tasks         filtrar-tarefas-por-status
/cz-auditar-especificacao filtrar-tarefas-por-status   ← roda no agent auditor
/cz-executar-task       filtrar-tarefas-por-status     (repita por task)
/cz-executar-qa         filtrar-tarefas-por-status     ← roda no agent de QA
/cz-consolidar-contrato-vivo filtrar-tarefas-por-status
```

### Usando os agents

Os três papéis de verificação rodam em **contexto isolado** — não herdam a
conversa (nem o viés) da sessão que implementou:

| Agent | Etapa | O que devolve |
| --- | --- | --- |
| `cz-auditor-especificacao` | 04 | `auditoria-especificacao.md` com `PRONTO`/`PRECISA_AJUSTES`/`BLOQUEADO` |
| `cz-revisor-implementacao` | 07 | `review-report.md` (`APROVADO`/`REPROVADO`) + issues `P0`–`P3` |
| `cz-qa` | 08 | relatório de QA + `bugs.md` |

Você normalmente **não os chama diretamente**: no Claude Code (`context: fork`)
e no OpenCode (`subtask: true`), a delegação acontece pelo frontmatter da skill;
no Antigravity (`invoke_subagent`) e no Codex, a própria skill 04/07/08 instrui
a delegação limpa ao subagente registrado (sem passar resumo nem opinião da
sessão atual).

Invocação direta, quando quiser um parecer avulso:

- **Claude Code**: peça em linguagem natural ("use o agente
  `cz-revisor-implementacao` para revisar o incremento X").
- **OpenCode**: mencione `@cz-qa` na conversa.
- **Codex**: os agents ficam em `.codex/agents/*.toml` (ou `~/.codex/agents/`)
  e são usados pelo mecanismo de subagents; as skills `$cz-…` continuam sendo a
  porta de entrada do dia a dia.
- **Antigravity**: os agents ficam em `.agents/agents/*.md` (projeto) ou
  `~/.gemini/config/agents/*.md` (global), invocados via `invoke_subagent` pelas
  skills `/cz-…` de verificação; o `AGENTS.md` da raiz é carregado como rule do
  workspace.

Notas de plataforma: no Codex, reinicie o CLI após instalar; no Claude Code,
a primeira instalação global pode exigir reiniciar a sessão para as skills
aparecerem. A execução em lote das tasks (etapa 06 em escala, com sessão fresca
por task) é papel da CLI `sdd`: `sdd run [feature] --agent codex` (TUI) ou
`--stream`.

Os adaptadores apenas apontam para os prompts canônicos em `sdd/prompts/`
(ou `~/.sdd/prompts/`) — o conteúdo tem fonte única; editar o prompt canônico
muda o comportamento em todas as ferramentas ao mesmo tempo.

## Regras De Ouro

O texto normativo completo vive em [_comum.md](_comum.md). Os cinco pontos que
mais evitam retrabalho:

- Contrato vivo (`sdd/contratos/`) só muda no fechamento (passo `10`).
- Implementação só começa com auditoria `PRONTO` (passo `04`).
- Todo comportamento precisa de impacto contratual, cenário `SCN-*` e teste.
- Severidade única `P0`–`P3`; `P0`/`P1` abertos bloqueiam a consolidação.
- Sem commit, push ou PR sem autorização explícita do usuário.
