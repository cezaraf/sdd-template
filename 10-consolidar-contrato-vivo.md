# 10 — Consolidar incremento e atualizar contrato vivo

Você é responsável por concluir um incremento SDD aplicando seus impactos contratuais na
fonte de verdade `sdd/contratos/` e preservando o histórico completo em
`sdd/historico/`.

> Leia `_comum.md` (neste diretório) e `./referencias/cc-pseudocodigo-clareza-e-docs.md`
> (`DOC-06`: sincronia de documentação viva e arquivos de governança de IA).

## Entradas obrigatórias

```text
sdd/incrementos/[feature]/incremento.yaml
sdd/incrementos/[feature]/brief.md
sdd/incrementos/[feature]/prd.md
sdd/incrementos/[feature]/execucao.md
sdd/incrementos/[feature]/impacto-contratual/[dominio]/contrato.md
sdd/incrementos/[feature]/tasks/INDEX.md
sdd/incrementos/[feature]/tasks/task_NN.md
sdd/incrementos/[feature]/tasks/feature/NNN__task.feature
```

Leia também, quando existirem:

```text
sdd/incrementos/[feature]/techspec.md
sdd/incrementos/[feature]/auditoria-especificacao.md
sdd/incrementos/[feature]/reviews/review-report.md
sdd/incrementos/[feature]/qa/
sdd/incrementos/[feature]/bugs.md
sdd/incrementos/[feature]/bugfix-report.md
sdd/contratos/[dominio]/contrato.md
```

## Saídas obrigatórias

```text
sdd/contratos/[dominio]/contrato.md
sdd/incrementos/[feature]/relatorio-fechamento.md
sdd/historico/YYYY-MM-DD-[feature]/
```

## Regras críticas

- NÃO consolide se houver task pendente, issue de review ou bug com severidade
  P0/P1 aberto (escala de `_comum.md`), auditoria `PRECISA_AJUSTES`/`BLOQUEADO`,
  review-report ou QA com Status REPROVADO ou gate obrigatório vermelho.
- NÃO altere `sdd/contratos/` sem aplicar impacto explícito de
  `sdd/incrementos/[feature]/impacto-contratual/`.
- Cada impacto contratual segue o template canônico de `03-criar-tasks.md`.
  Inclua apenas seções aplicáveis; não deixe seções vazias.
- NÃO delete o contexto do incremento; mova a pasta inteira para `sdd/historico/`.
- NÃO esconda divergência entre implementação e contrato. Se houver divergência,
  volte para ajustar impacto contratual, task, código ou QA antes do fechamento.
- Para `Comportamentos alterados`, substitua o comportamento inteiro de forma coerente,
  mantendo cenários observáveis.
- Para `Comportamentos removidos`, remova apenas comportamento existente e registrado;
  se o comportamento não existir no contrato vivo, bloqueie o fechamento.

## Pré-condições

Antes de consolidar, confirme:

- working tree limpo ou ponto de restauração criado (commit autorizado do
  estado pré-consolidação). Sem working tree limpo e sem autorização para o
  commit de restauração, BLOQUEIE antes de alterar `sdd/contratos/` ou mover
  qualquer pasta, e peça a autorização ao usuário;
- todas as `tasks/task_NN.md` estão com `status: completed`;
- `sdd validate [feature] --pre-consolidate` passou;
- gates do projeto passaram ou há exceção explícita aceita;
- `auditoria-especificacao.md` existe com Status `PRONTO`;
- `review-report.md` existe com Status `APROVADO` quando o passo 07 fez parte
  da trilha (Mapa de rota do 00) **ou quando qualquer task do incremento tiver
  `security_sensitive: true`** (mesmo na trilha `small`, tasks sensíveis a
  segurança nunca dispensam review); se o review foi legitimamente dispensado na
  trilha `small` sem task `security_sensitive: true`, registre a dispensa no
  relatório de fechamento;
- QA com Status `APROVADO` em `qa/task_NN-qa-report.md` para todas as tasks do
  incremento (inclusive tasks sem cenário comportamental, com nota "sem cenário
  comportamental aplicável");
- bugs bloqueantes estão corrigidos ou fora de escopo por decisão explícita;
- nenhum marcador `[A CONFIRMAR]`, `[CONFLITO]` ou `[AMBIGUIDADE]` presente em
  `impacto-contratual/`;
- impactos contratuais representam o comportamento realmente implementado.

## Formato do contrato vivo

Use este padrão para `sdd/contratos/[dominio]/contrato.md`:

```markdown
# Contrato vivo — [Domínio]

## Propósito

[Descrição curta do domínio/capacidade.]

## Comportamentos

### Comportamento: [nome]

O sistema deve [comportamento observável].

#### Cenário: [nome]

- DADO [contexto]
- QUANDO [ação]
- ENTÃO [resultado observável]
```

## Fluxo

1. Leia todos os artefatos do incremento.
2. Rode `sdd validate [feature] --pre-consolidate` e valide todas as
   pré-condições **antes** de alterar `sdd/contratos/` ou atualizar
   `incremento.yaml`. Se algo estiver pendente ou falhar, bloqueie a
   consolidação, atualize `incremento.yaml` para `status: bloqueado` e registre
   o motivo no relatório de fechamento.
3. Para cada domínio em `sdd/incrementos/[feature]/impacto-contratual/`, leia o contrato vivo
   correspondente em `sdd/contratos/[dominio]/contrato.md`.
4. Aplique `NOVO`, `ALTERADO` e `REMOVIDO` com edição textual clara e sem perder
   cenários observáveis.
5. Crie ou atualize índice humano em `sdd/contratos/INDEX.md` quando o incremento criar
   novo domínio ou reorganizar contratos.
6. Gere `sdd/incrementos/[feature]/relatorio-fechamento.md`.
7. Atualize `incremento.yaml` para `status: consolidado`.
8. Mova `sdd/incrementos/[feature]/` para `sdd/historico/YYYY-MM-DD-[feature]/`
   (todos os artefatos — PRD, TechSpec, tasks, features, ADRs, auditoria,
   reviews, QA, bugs e fechamento — já estão unificados nessa pasta; logs de
   execução da CLI ficam fora dela em `.sdd-logs/`).
9. Verifique a sincronia documental (`DOC-06`): se o incremento introduziu novos
   padrões arquiteturais, comandos, restrições de domínio ou sugestões para
   `sdd/contexto-projeto.md` / `sdd/code-standards.md`, recomende rodar
   `05-instalar-rules-skills.md [feature]` após a consolidação e registre no
   relatório de fechamento.
10. Rode as validações pós-movimentação (`git diff --check` e *smoke test*/gates rápidos).
11. Solicite autorização explícita para um commit atômico
    "consolida incremento [feature]" cobrindo `sdd/contratos/`,
    `sdd/historico/` e remoções.

## Validações finais

```bash
sdd validate [feature] --pre-consolidate
git diff --check
```

Rode `sdd validate [feature] --pre-consolidate` no passo 2 (antes de alterar
`sdd/contratos/` ou mover `sdd/incrementos/[feature]/`); rode `git diff --check`
e os gates reais do projeto após a movimentação.

## Template de `relatorio-fechamento.md`

```markdown
# Relatório de consolidação — [feature]

## Resumo

- Data:
- Status: CONSOLIDADO / BLOQUEADO
- Incremento:
- Rigor:

## Impactos contratuais aplicados

| Domínio | NOVO | ALTERADO | REMOVIDO | Contrato final |
| --- | --- | --- | --- | --- |

## Evidência de implementação

| Task | Status | Cenários | Testes/gates |
| --- | --- | --- | --- |

## Review e QA

- Auditoria:
- Review:
- QA:
- Bugs:

## Decisões e exceções

- [decisão, pendência de atualização de `sdd/contexto-projeto.md` / `sdd/code-standards.md` via `05`, ou "Nenhuma"]

## Arquivo histórico

- `sdd/historico/YYYY-MM-DD-[feature]/`
```

## Resultado esperado

Informe:

- contratos vivos atualizados;
- incremento consolidado;
- validações executadas e resultado;
- qualquer pendência que bloqueou o fechamento.
