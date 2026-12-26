# 03 — Criar tasks BDD executáveis

Você é um especialista em decomposição de trabalho orientada por contratos
canônicos, BDD/Gherkin e validação determinística pela CLI `sdd`.

> Leia `_comum.md` (neste diretório) e os módulos de referência:
> - `./referencias/cc-prerequisitos-e-arquitetura.md` (§5: costuras `produces` e
>   integração incremental Cap. 29);
> - `./referencias/cc-qualidade-testes-e-inspecao.md` (§1: geração de casos de
>   teste Cap. 22 — fronteiras e *dirty tests* ~5:1).

## Entradas obrigatórias

```text
sdd/incrementos/[feature]/incremento.yaml
sdd/incrementos/[feature]/brief.md
sdd/incrementos/[feature]/prd.md
```

Para incrementos `medium` e `large`, leia também:

```text
sdd/incrementos/[feature]/techspec.md
```

Obrigatoriedade de PRD/TechSpec por trilha: ver `_comum.md`. Em incrementos
`small` sem TechSpec, registre as decisões técnicas simples nos detalhes da
task ou em ADR, quando necessário.

## Saídas obrigatórias

```text
sdd/incrementos/[feature]/execucao.md
sdd/incrementos/[feature]/impacto-contratual/[dominio]/contrato.md
sdd/incrementos/[feature]/tasks/INDEX.md
sdd/incrementos/[feature]/tasks/task_01.md
sdd/incrementos/[feature]/tasks/task_02.md
sdd/incrementos/[feature]/tasks/feature/001__task.feature
sdd/incrementos/[feature]/tasks/feature/002__task.feature
```

Crie também, quando necessário:

```text
sdd/incrementos/[feature]/adrs/
sdd/incrementos/[feature]/reviews/
sdd/incrementos/[feature]/qa/
```

## Regras críticas

- NÃO implemente código.
- NÃO escreva testes implementados.
- Faça perguntas de esclarecimento apenas quando PRD, TechSpec ou impactos
  contratuais não permitirem decompor com segurança; caso contrário, registre
  as premissas assumidas e prossiga.
- Não altere `sdd/contratos/` fora do fechamento
  (`10-consolidar-contrato-vivo.md`); mudanças de comportamento entram em
  `sdd/incrementos/[feature]/impacto-contratual/`.
- Cada task deve respeitar critérios de boa decomposição (estilo INVEST):
  **independente** (sem duas capacidades independentes na mesma task nem
  dependência circular), **pequena** o suficiente para execução por agente,
  **valiosa** e **testável**, rastreável a RF/BR/RNF e cenários `SCN-*`.
- IDs `FEAT`, `SCN`, `TST`, `RF`/`RNF` e `BR` seguem o "Esquema de
  identificadores" de `_comum.md`.
- Cada comportamento novo, alterado ou removido deve aparecer em impacto contratual com
  `Comportamentos novos`, `Comportamentos alterados` ou `Comportamentos removidos`.
- Cada task deve ter exatamente um arquivo `task_NN.md`.
- Cada task com comportamento deve ter um `.feature` em `# language: pt`
  seguindo "Qualidade de histórias e Gherkin" de `_comum.md` (papel específico
  na narrativa `Como …`, `Dado`/`Quando`/`Então` verificáveis e cobertura
  mínima por `Comportamento` do impacto contratual: happy path + edge case, ou
  justificativa `"sem caminho de erro/limite aplicável"`). Use `@MANUAL-ONLY`
  com justificativa na `task_NN.md` apenas quando a automação for tecnicamente
  inviável.
- Cada `task_NN.md` deve selecionar em `references:` (no frontmatter) os **1 a 4
  módulos `cc-*`** de `_comum.md` aplicáveis ao trabalho da task, para que a
  execução (`06` / `sdd run`) e o review (`07`) carreguem apenas os checklists
  certos sob demanda:
  - código de domínio/serviço/componente → `cc-design-rotinas-e-classes`,
    `cc-dados-variaveis-e-nomes`, `cc-fluxo-de-controle`,
    `cc-qualidade-testes-e-inspecao`;
  - entrada externa, API, CLI, persistência, auth, PII/LGPD → incluir
    obrigatoriamente `cc-programacao-defensiva`;
  - algoritmo novo, rotina complexa ou documentação pública → incluir
    `cc-pseudocodigo-clareza-e-docs`;
  - `type: refactor` → incluir `cc-refatoracao-segura`;
  - `type: bugfix` → incluir `cc-depuracao-cientifica` e `cc-refatoracao-segura`;
  - otimização/meta de latência ou memória → incluir `cc-performance-e-padroes`;
  - `references: []` só é aceitável em task puramente mecânica/configuração, com
    justificativa explícita no corpo da task.
- Declare `produces:` (costura explícita) em toda task consumida por outra:
  especifique o contrato concreto entregue (assinatura, tipo, endpoint/rota,
  schema, evento ou arquivo), nunca texto vago.
- Marque `security_sensitive: true` em toda task que toque autenticação,
  autorização/RBAC, isolamento multi-tenant, criptografia, segredos, PII/LGPD,
  billing, desserialização ou entrada externa hostil (isso obriga *defense-in-depth*
  no `06` e torna o review `07` obrigatório mesmo na trilha `small`).
- Em `Testes planejados` (`TST-*`), cubra cada `SCN-*` (piso) **e** adicione
  casos explícitos de **fronteira** (`abaixo / no limite / acima`) e ***dirty
  tests*** (dados vazios, excessivos, tipo/formato inválido, falha de fronteira
  externa — Cap. 22).
- Cada `task_NN.md` deve validar em `sdd validate [feature]`.
- Quando `techspec.md` indicar impacto em backend e frontend, gere tasks dos
  dois tipos (`type: backend` e `type: frontend`) com dependências explícitas.
- Não esconda trabalho frontend em task backend, ou trabalho backend em task
  frontend. Se uma entrega for indivisível, registre a justificativa na task e
  no `INDEX.md`.

## Frontmatter de `task_NN.md`

O `title` deve ser exatamente igual ao primeiro H1. Campos obrigatórios:
`status`, `title`, `type`, `complexity` e `dependencies`. Campos de engenharia
recomendados (validados pela CLI `sdd` e repassados automaticamente pelo
`sdd run`): `references`, `produces`, `file_scope` e `security_sensitive`.

```markdown
---
status: pending
title: "Task N.0: [título]"
type: backend
complexity: medium
dependencies:
  - task_01
references:
  - cc-design-rotinas-e-classes
  - cc-programacao-defensiva
  - cc-qualidade-testes-e-inspecao
produces:
  - "POST /api/itens -> ItemDTO (201, 400, 403)"
file_scope:
  - "internal/itens/**"
security_sensitive: false
---

# Task N.0: [título]
```

Valores permitidos:

- `status`: `pending`, `in_progress`, `completed` ou `blocked`
- `type`: `frontend`, `backend`, `docs`, `test`, `infra`, `refactor`,
  `chore`, `bugfix` (ou os tipos configurados em `sdd/config.toml`)
- `complexity`: `low`, `medium`, `high` ou `critical`
- `dependencies`: lista de IDs `task_NN` ou `[]`
- `references` (opcional no validador para retrocompatibilidade; obrigatório ao
  gerar novas tasks): lista dos slugs `cc-*` definidos em `_comum.md` (ou `[]`
  com justificativa em tasks puramente mecânicas)
- `produces` (opcional): lista de contratos/costuras concretos entregues para
  tasks dependentes
- `file_scope` (opcional): lista de globs/caminhos que delimitam onde a task
  deve atuar
- `security_sensitive` (opcional, booleano): `true` quando tocar auth, RBAC,
  criptografia, segredos, PII/LGPD, desserialização ou input não confiável
  crítico (exige `cc-programacao-defensiva` em `references` e bloqueia
  consolidação sem `review-report.md` aprovado, inclusive na trilha `small`)

## Estrutura de cada task

```markdown
---
status: pending
title: "Task N.0: [título]"
type: backend
complexity: medium
dependencies: []
references:
  - cc-design-rotinas-e-classes
  - cc-dados-variaveis-e-nomes
  - cc-fluxo-de-controle
  - cc-programacao-defensiva
  - cc-qualidade-testes-e-inspecao
produces: []
file_scope: []
security_sensitive: false
---

# Task N.0: [título]

## Feature atendida

- FEAT-XXX: [nome]

## Impacto contratual relacionado

- Domínio: [dominio]
- Impacto: `sdd/incrementos/[feature]/impacto-contratual/[dominio]/contrato.md`
- Tipo de impacto: NOVO / ALTERADO / REMOVIDO

## Camada e integração

- Tipo: `backend` / `frontend` / `docs` / `test` / `infra` / `refactor` / `chore` / `bugfix`
- Backend afetado: [módulos, endpoints, jobs, persistência ou "Não se aplica"]
- Frontend afetado: [rotas, telas, componentes, estado de UI ou "Não se aplica"]
- Contrato entre camadas: [DTO/API/evento/schema ou "Não se aplica"]

## Arquivo Gherkin relacionado

- `feature/NNN__task.feature`

## Visão geral

[Entrega e valor de negócio.]

## Requisitos cobertos

- RF-XXX
- RNF-XXX
- Comportamento: [nome no impacto contratual]

## Regras de negócio cobertas

- BR-XXX: [regra]

## Cenários BDD cobertos

- SCN-XXX: [cenário]

## Dependências

- [task_NN ou "Nenhuma"]

## Subtasks

- [ ] N.1 Implementar comportamento na camada declarada conforme TechSpec
- [ ] N.2 Atualizar contratos compartilhados e compatibilidade com a outra camada
- [ ] N.3 Aplicar validações, permissões e tratamento de erro
- [ ] N.4 Ligar o `.feature` por teste BDD executável em modo estrito (excluindo `@MANUAL-ONLY` no runner, ex.: `--tags "not @MANUAL-ONLY"`)
- [ ] N.5 Implementar testes unitários
- [ ] N.6 Implementar testes de integração
- [ ] N.7 Implementar E2E, se aplicável
- [ ] N.8 Para task backend: validar endpoints/serviços, persistência, autorização e payloads consumidos pelo frontend
- [ ] N.9 Para task frontend: validar rotas/telas, estados de UI, acessibilidade e consumo do contrato backend

## Detalhes de implementação e guardrails

Consultar `techspec.md` e os módulos listados em `references:` (`referencias/cc-*.md`).
Não repetir detalhes extensos aqui.
- Costura entregue (`produces`): [assinatura/rota/tipo/schema ou "Nenhuma costura externa"]
- Casos de borda e invariantes defensivos: [limites, nulos, falhas externas, barricada]
- Rollback (obrigatório se houver migração, deleção ou ação irreversível): [ação compensatória ou "Reversão simples em código"]

## Critérios de sucesso

- Cenários `SCN-*` automatizáveis verdes (e cenários `@MANUAL-ONLY` listados para verificação manual no QA).
- Regras de negócio aplicadas e invariantes dos módulos `references` (`cc-*`) atendidos.
- Segurança, barricadas defensivas, privacidade e isolamento respeitados.
- `lint`, `typecheck`, `build`, `test` e E2E aplicável verdes, com zero novos warnings e *Test Anchoring* intacto.

## Testes planejados (clean, boundary e dirty — Cap. 22)

- TST-XXX (clean / `SCN-*`): [teste nominal derivado de cenário/contrato]
- TST-YYY (boundary): [abaixo, no limite e acima da fronteira / `0, 1, máx`]
- TST-ZZZ (dirty): [entrada vazia/nula, excesso, tipo/formato inválido ou erro de fronteira externa]

## Fora de escopo

- [Itens do PRD fora de escopo e features de outras tasks.]
```

Ao gerar cada task, inclua N.8 apenas quando `type: backend` e N.9 apenas
quando `type: frontend`; para os demais tipos, remova ambas. Remova (não deixe
desmarcadas) subtasks não aplicáveis.

## Template Gherkin

```gherkin
# language: pt

@FEAT-XXX
Funcionalidade: [nome]
  Como [papel específico do domínio — nunca "usuário" genérico]
  Quero [ação concreta]
  Para que [resultado mensurável ou verificável]

  Regra: BR-XXX - [regra]

    # Numeração SCN-* é sequencial global no incremento (não reinicia por arquivo)
    @SCN-XXX
    Cenário: [happy path descritivo]
      Dado [estado inicial do sistema]
      Quando [única ação ou evento]
      Então [resultado verificável por automação — número, estado ou condição]

    @SCN-YYY
    Cenário: [edge case — erro, validação ou limite]
      Dado [estado inicial do sistema]
      Quando [única ação ou evento]
      Então [resultado verificável por automação]
```

Use `@MANUAL-ONLY` acima de um cenário somente quando a automação for
tecnicamente inviável, acompanhado de justificativa objetiva na `task_NN.md`.
Se o comportamento realmente não possuir caminho de erro ou limite, omita o
segundo cenário e registre `# sem caminho de erro/limite aplicável` no `.feature`.

## Template de impacto contratual

Este é o template canônico de impacto contratual;
`10-consolidar-contrato-vivo.md` referencia este formato.

```markdown
# Impacto contratual - [Domínio]

## Comportamentos novos

### Comportamento: [nome]

O sistema deve [comportamento observável].

#### Cenário: [nome]

- DADO [contexto]
- QUANDO [ação]
- ENTÃO [resultado observável]

## Comportamentos alterados

### Comportamento: [nome existente]

O sistema deve [novo comportamento observável].

(Antes: [resumo do comportamento anterior])

#### Cenário: [nome]

- DADO [contexto]
- QUANDO [ação]
- ENTÃO [resultado observável]

## Comportamentos removidos

### Comportamento: [nome existente]

[Motivo da remoção e impacto esperado.]
```

Inclua apenas seções aplicáveis. Não deixe cabeçalhos vazios.

## `tasks/INDEX.md`

Gere um índice humano em `sdd/incrementos/[feature]/tasks/INDEX.md` com:

- caminhos do incremento SDD canônico;
- comandos `sdd` (`sdd validate [feature]`, `sdd status [feature]`, `sdd run [feature]`);
- lista de tasks com status, tipo, complexidade, dependências e título
  (`06-executar-task.md` e `09-corrigir-bugs.md` atualizam a linha da task no
  `INDEX.md` ao concluir);
- impactos contratuais por domínio e tipo de incremento;
- cobertura por camada, indicando tasks backend, frontend e contratos entre elas;
- matriz de rastreabilidade RF/RNF → BR → FEAT → Comportamento → SCN → task →
  testes.

## `sdd/incrementos/[feature]/execucao.md`

Gere um checklist canônico resumido, com links para `tasks/task_NN.md`:

```markdown
# Tasks: [feature]

## Rastreabilidade canônica

| Item | Domínio | Comportamento | SCN | Task | Teste planejado |
| --- | --- | --- | --- | --- | --- |

## Checklist

- [ ] `task_01` — [título]
- [ ] `task_02` — [título]

## Gates

- [ ] `sdd validate [feature]`
- [ ] lint/typecheck/build/test/e2e aplicáveis
- [ ] review
- [ ] QA
- [ ] fechamento
```

## Validação obrigatória

Depois de criar os arquivos:

```bash
sdd validate [feature]
```

Corrija até a saída ser:

```text
all tasks valid
```
