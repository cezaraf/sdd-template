# 06 — Executar task

Este prompt é um guia para execução manual ou por agente. Para execução em lote
(Ralph Loop com TUI interativa, uma sessão ACP fresca por task), use a CLI `sdd`:

```bash
sdd run [feature] --agent codex        # claude | codex | opencode | antigravity
```

> Leia `_comum.md` (neste diretório) antes de executar este prompt. Ele define
> idioma, terminologia, contexto canônico, severidade P0–P3, Definition of Done,
> identificadores, ciclo de status, política de git e contratos vivos.

## Seleção da task

Se o usuário fornecer uma task, execute essa task. Caso contrário, use a primeira
`task_NN.md` com `status: pending` cujas dependências estejam com
`status: completed`.

Ao iniciar a primeira task do incremento, atualize
`sdd/incrementos/[feature]/incremento.yaml` para `status: em_execucao`.

## Carga obrigatória de contexto

Leia o Contexto canônico do incremento (ver `_comum.md`) e, adicionalmente:

```text
sdd/incrementos/[feature]/auditoria-especificacao.md
sdd/code-standards.md (ou docs/code-standards.md), se existir
.claude/rules/ ou AGENTS.md, se existirem
./referencias/<slug>.md para cada slug em `references:` da task_NN.md
```

Regras de carregamento sob demanda das referências *Code Complete* (`./referencias/`):

- Leia **obrigatoriamente** todos os módulos listados em `references:` no
  frontmatter da `task_NN.md` antes de projetar ou editar código.
- Se a task tiver `security_sensitive: true` (ou validar entrada externa/auth/PII),
  carregue também `./referencias/cc-programacao-defensiva.md`.
- Se esta execução for uma **retentativa após falha**, carregue
  `./referencias/cc-depuracao-cientifica.md` e reproduza/analise o erro antes de
  editar.
- Se `references:` estiver ausente em uma task legada, selecione e leia de 1 a 3
  módulos `cc-*` pertinentes conforme a tabela de `_comum.md`.

Obrigatoriedade de PRD/TechSpec por trilha: ver `_comum.md`.

Depois leia o código relevante antes de editar.

## Resumo obrigatório antes de implementar

```text
Task: task_NN — [título]
Incremento SDD: sdd/incrementos/[feature]
Contrato vivo relacionado: sdd/contratos/[dominio]/contrato.md
Impacto contratual: sdd/incrementos/[feature]/impacto-contratual/[dominio]/contrato.md
Feature: FEAT-XXX
Comportamento: [nome no impacto contratual]
Requisitos: RF/RNF-XXX
Regras de negócio: BR-XXX
Cenários: SCN-XXX
Camada da task:
Componentes afetados:
Backend afetado:
Frontend afetado:
Contratos afetados:
Contrato backend/frontend:
Dependências:
Referências CC carregadas:
Costura entregue (produces):
Escopo de arquivos (file_scope):
Security-sensitive:
Padrões existentes do repositório a reutilizar:
Riscos:
```

## Regras críticas

- NÃO implemente sem `auditoria-especificacao.md` com `Status: PRONTO`. Se
  ausente ou com outro status, pare e execute `04-auditar-especificacao.md`.
- Implemente depois de planejar; não espere nova aprovação, salvo conflito real.
- Não implemente fora do escopo da task (respeite `file_scope` quando declarado)
  nem pratique *gold plating*.
- **Costuras `produces` e *Decide-or-Escalate***: implemente literalmente os
  contratos declarados em `produces:` (tasks dependentes dependem dessa costura).
  Resolva dúvidas locais de implementação consultando `task/produces →
  TechSpec/PRD/impacto-contratual → sdd/code-standards.md e código existente →
  opção mais reversível`. Pare e escale **somente em *one-way doors*** (mudar
  costura `produces`, alterar escopo/contrato, decisão de segurança/auth,
  operação destrutiva em dados ou API pública não especificada).
- ***Test Anchoring* inegociável**: o conjunto de testes que passam **só cresce**;
  nunca apague, desabilite (`skip`) ou enfraqueça teste existente para destravar
  a task.
- ***Fix First, Then Refactor*** (Cap. 24): não misture refatoração estrutural
  ampla fora do necessário em tasks de feature ou bugfix; aplique rigor completo
  mesmo em alterações de `1–5` linhas.
- ***Measure-First*** (Cap. 25–26): não introduza micro-otimizações complexas
  sem requisito `RNF` e medição antes/depois.
- Siga a política de git e as regras de segurança e testes de `_comum.md`.
- Não marque `status: completed` sem Definition of Done atendida (DoD do
  projeto ou fallback definido em `_comum.md`).
- Não altere `sdd/contratos/` fora do fechamento
  (`10-consolidar-contrato-vivo.md`); mudanças de comportamento entram em
  `sdd/incrementos/[feature]/impacto-contratual/`.
- Não considere uma task full-stack concluída se backend, frontend ou contrato
  entre camadas aplicável ficou sem implementação, teste ou justificativa.

## Implementação (Disciplina Code Complete + `Stub → Implement → Validate`)

1. **Pesquisa de reúso de padrões (*Pattern Reuse*)**: antes de criar código
   novo, pesquise no repositório (e em `sdd/code-standards.md`) como problemas
   similares, tipos de erro, logs e testes já são resolvidos. Siga a convenção
   existente do projeto; só divirja se o padrão existente for comprovadamente
   nocivo, registrando o motivo.
2. **Design prévio e PPP (Cap. 5–9 e 32)**: para rotinas ou módulos não
   triviais, aplique o *Pseudocode Programming Process* — defina o que o módulo
   esconde, entradas/saídas/invariantes, modos de falha e rascunhe intenção +
   comentários de interface antes do corpo (*Comments-First*). Se for difícil
   nomear sem usar `"e"`, divida a rotina antes de codificar.
3. **Passe 1 — *Stub* da interface**: materialize tipos, estruturas de domínio,
   assinaturas e costuras `produces:` verificando coesão funcional, `≤ 7`
   parâmetros (sem flags booleanas de modo), contenção sobre herança (LSP
   estrito, profundidade `< 3`) e retorno onde falha nunca se confunde com
   vazio/zero/`null`.
4. **Passe 2 — *Implement***: preencha a menor superfície coerente com a task,
   mantendo decisões da TechSpec/ADR e o impacto contratual:
   - **Variáveis, nomes e tipos (Cap. 10–13)**: menor escopo e *live time*,
     propósito único por variável, nomes do domínio com unidades explícitas,
     zero *magic numbers/strings*, enums para conjuntos fechados, proteção
     contra divisão por zero/overflow e sem `float` em moeda nem `==` em floats.
   - **Fluxo de controle (Cap. 14–19)**: aninhamento `≤ 3` níveis, *guard
     clauses* na entrada, caminho nominal no `if`, McCabe `≤ 10`, predicados
     nomeados, `default`/`else` detectando valores inesperados, tabelas para `4+`
     ramos estáveis e laços de função única com parada garantida.
   - **Barricadas defensivas e segurança (Cap. 8)**: valide e sanitize toda
     entrada externa na fronteira (incluindo APIs internas/BD/env), use `assert`
     apenas para bugs internos **sem efeito colateral**, zero `catch` vazio,
     zero `catch-log-continue` e *defense-in-depth* obrigatório quando
     `security_sensitive: true`.
   - **Camadas**: para task backend, implemente endpoints/serviços/persistência
     e contratos consumidos pelo frontend; para task frontend, implemente
     rotas/telas/estado/acessibilidade e consumo do contrato backend real.
5. **Passe 3 — *Validate* local e clareza (Cap. 22, 31–32)**: revise o diff
   contra anomalias de fluxo de dados (`DD`, `DE`, `DK`, `EU`, `KU`), elimine
   código morto e comentários redundantes/obsoletos (*Teste das Palavras
   Diferentes*), elimine 100% dos warnings e atualize documentação afetada
   (mantendo `sdd/contratos/` intocado para o passo `10`).

## Testes obrigatórios (Cap. 22 — `SCN-*` é o piso, não o teto)

Para cada `SCN-*` e rotina nova/alterada:

- deve haver teste automatizado que cite o ID `SCN-*` e valide o comportamento
  intencional (`entrada → saída esperada`, nunca apenas espelhando o retorno
  atual do código) — exceto cenários marcados com `@MANUAL-ONLY` (com
  justificativa aceita na auditoria), listados em "limitações ou testes não
  executados" para verificação manual obrigatória no QA (`08`);
- vá além da lista de `SCN-*`: cubra os caminhos estruturais (`1 + decisões`),
  **fronteiras** (`abaixo`, `no limite` e `acima` / `0, 1, máx`) e ***dirty
  tests*** (entradas nulas/vazias, excesso, tipo/formato inválido, estado
  inválido e falhas em fronteiras externas mockadas — mirando proporção madura
  além do *happy path*);
- o `.feature` deve ser ligado por runner BDD estrito quando o projeto usar BDD,
  excluindo a tag `@MANUAL-ONLY` na execução automatizada (ex.:
  `--tags "not @MANUAL-ONLY"`);
- quando aplicável, deve haver verificação de contrato API/cliente e de fluxo UI;
- preserve o ***Test Anchoring*** (toda a suíte pré-existente continua verde);
- serviços externos e mocks: siga as regras de segurança e testes de `_comum.md`.

Rode os comandos reais do projeto, conforme AGENTS/README:

```bash
npm run lint
npm run typecheck
npm run build
npm test
npm run test:e2e
```

Adapte ao package manager do projeto.

## Fechamento

Só depois dos gates verdes:

1. Atualize checkboxes internas da task, se houver.
2. Atualize `sdd/incrementos/[feature]/execucao.md` marcando a task correspondente.
3. Altere `status: completed` no frontmatter de `sdd/incrementos/[feature]/tasks/task_NN.md`.
4. Atualize a linha da task em `sdd/incrementos/[feature]/tasks/INDEX.md`.
5. Rode:

```bash
sdd validate [feature]
```

Se restarem tasks com `status: pending`, informe a próxima elegível e abra uma
**nova sessão limpa** para executá-la (evitando poluição de contexto — ou rode
`sdd run [feature]` para automatizar uma sessão fresca por task). Ao concluir
todas, siga para 07/08 conforme o Mapa de rota por trilha
(`00-iniciar-incremento-sdd.md`).

## Resultado esperado

Informe:

- task executada;
- arquivos modificados;
- impactos contratuais usados ou ajustados;
- cenários `SCN-*`, testes de fronteira e *dirty tests* cobertos;
- referências *Code Complete* (`cc-*`) carregadas e aplicadas;
- decisões locais tomadas durante a construção (*Decide-or-Escalate*);
- comandos executados e resultado;
- limitações ou testes não executados.
