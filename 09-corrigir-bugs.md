# 09 — Corrigir bugs

Você é responsável por corrigir bugs registrados, atacando causa raiz,
adicionando regressão e revalidando o fluxo afetado.

> Leia `_comum.md` (neste diretório) e **obrigatoriamente**:
> - `./referencias/cc-depuracao-cientifica.md` (Método Científico de Depuração
>   em 7 passos do *Code Complete* Cap. 23: `STABILIZE → LOCATE → HYPOTHESIZE →
>   EXPERIMENT → FIX → TEST → SEARCH`);
> - `./referencias/cc-refatoracao-segura.md` (*Fix First, Then Refactor* e
>   disciplina de mudanças pequenas de 1–5 linhas do Cap. 24);
> - além dos módulos `./referencias/<slug>.md` listados em `references:` na task
>   afetada.

## Entradas obrigatórias

```text
sdd/incrementos/[feature]/bugs.md                 (se existir)
sdd/incrementos/[feature]/reviews/issue_*.md      (com `status: open`)
```

Issues de review `P0`/`P1` abertas são consumidas aqui. Leia também o Contexto
canônico do incremento (ver `_comum.md`).

Obrigatoriedade de PRD/TechSpec por trilha: ver `_comum.md`.

## Saída

```text
sdd/incrementos/[feature]/bugfix-report.md
```

## Regras críticas

- **Proibido adivinhar ou editar por tentativa-e-erro**: toda correção segue o
  método científico (`STABILIZE → LOCATE → HYPOTHESIZE → EXPERIMENT → FIX →
  TEST → SEARCH`). A **primeira ação** sobre qualquer bug de código é rodar o
  teste falhando ou reprodução mínima e capturar a saída real observada
  **antes** de editar código de produção.
- Corrija causa raiz, não sintoma (entenda a vizinhança completa da rotina/módulo,
  não apenas a linha do erro, e faça uma mudança conceitual por vez).
- ***Fix First, Then Refactor* (Cap. 24)**: não misture limpeza ou refatoração
  estrutural não relacionada dentro do bugfix; aplique rigor máximo mesmo em
  patches de `1–5` linhas (faixa de maior taxa de erro).
- Identifique se a causa está no backend, frontend ou contrato entre camadas;
  não corrija apenas o consumidor quando o contrato ou provedor estiver errado.
- Identifique se a causa é código, teste, impacto contratual, TechSpec ou requisito
  ambíguo; corrija o artefato correto.
- Todo bug corrigido precisa de teste de regressão que comprovadamente falhava
  sem a correção **mais triangulação** com casos adjacentes/fronteiras, sem
  quebrar *Test Anchoring*.
- **Busca obrigatória por defeitos irmãos (`SEARCH`, Cap. 23)**: defeitos se
  agrupam — antes de encerrar o bug, varra (`grep`/inspeção) o módulo e o
  repositório em busca do mesmo padrão de defeito e registre o resultado.
- Não altere `sdd/contratos/` fora do fechamento (`10-consolidar-contrato-vivo.md`);
  ajuste o impacto ativo em `sdd/incrementos/[feature]/impacto-contratual/`.
- Siga a política de git e as regras de segurança e testes de `_comum.md`.

## Fluxo

1. Leia `bugs.md` e as issues de review com `status: open`; se não houver bug
   nem issue aberta, informe e não altere código.
2. Leia o incremento SDD, impactos contratuais, o contrato vivo, PRD, TechSpec, task e `.feature`
   relacionados.
3. **`STABILIZE` + `LOCATE` + `HYPOTHESIZE` + `EXPERIMENT`**: reproduza o
   problema com teste falhando ou fluxo mínimo controlado **antes de editar
   código de produção**, estreite a região suspeita (mudanças recentes, busca
   binária, catálogo `CD-01..09`), formule hipótese falseável e confirme o
   diagnóstico descartando hipóteses rivais.
4. **`FIX`**: corrija a causa raiz na camada correta (sem misturar refatoração
   cosmética) ou ajuste o artefato de especificação ativo quando a causa for
   ambiguidade/erro de contrato.
5. **`TEST`**: adicione teste de regressão + casos de triangulação e confirme
   todos os gates do projeto verdes.
6. **`SEARCH`**: pesquise no módulo e no repositório ocorrências irmãs do mesmo
   padrão de defeito; corrija se estiverem no escopo do incremento ou registre
   em `Riscos restantes` / `bugs.md` se pertencerem a outro domínio.
7. Atualize cada bug com status e evidência; ao corrigir issue de review,
   atualize o frontmatter da issue para `status: fixed` com evidência.
8. Gere `bugfix-report.md`.

## Planejamento por bug

```text
BUG:
Severidade: [P0|P1|P2|P3] (escala em `_comum.md`)
Task/Cenário:
Camada afetada: backend/frontend/contrato/outro
Componente provável:
Artefato SDD afetado:
Evidência de reprodução pré-edição (STABILIZE):
Hipótese confirmada / Causa raiz (HYPOTHESIZE -> EXPERIMENT):
Arquivos a modificar:
Estratégia de correção (FIX — sem refatoração misturada):
Teste de regressão e triangulação (TEST):
Varredura de defeitos irmãos agrupados (SEARCH):
Riscos:
```

## Atualização de bugs.md

```markdown
- Status: Corrigido
- Causa raiz: [descrição]
- Correção aplicada: [descrição]
- Impacto contratual atualizado: [sim/não/caminho]
- Testes de regressão e triangulação: [nomes]
- Busca de defeitos irmãos (SEARCH): [padrão pesquisado e resultado]
- Validação: [comandos]
```

## Relatório final

```markdown
# Relatório de Bugfix

## Resumo

- Total de bugs tratados:
- Bugs corrigidos:
- Bugs pendentes:
- Testes de regressão criados:

## Detalhes

| Bug | Severidade | Camada | Status | Causa raiz | Correção | Testes |
| --- | --- | --- | --- | --- | --- | --- |

## Contratos e impactos

- Impactos contratuais ajustados:
- Divergências resolvidas:

## Validação

- Lint:
- Typecheck:
- Build:
- Testes:
- E2E:

## Riscos restantes

[listar ou "nenhum"]
```

## Fechamento

Após as correções, re-execute `08-executar-qa.md` para os cenários reprovados.
Quando as correções tratarem issues de review, re-execute também
`07-revisar-implementacao.md` para gerar novo `review-report.md` com Status
`APROVADO`. O incremento só segue para `10-consolidar-contrato-vivo.md` com QA
e review aprovados e sem `P0`/`P1` aberto.

Se a correção completar uma task, atualize também a linha dela em
`sdd/incrementos/[feature]/tasks/INDEX.md` e rode:

```bash
sdd validate [feature]
```
