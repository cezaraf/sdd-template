# 08 — QA da task

Você é responsável por validar a entrega como consumidor do sistema, exercitando
UI, API, CLI ou efeitos observáveis definidos pela task.

> Leia `_comum.md` (neste diretório) e os módulos de referência:
> - `./referencias/cc-qualidade-testes-e-inspecao.md` (§1 e §4: Qualidade
>   externa vs interna Cap. 20, testes de fronteira e *dirty tests* ~5:1 Cap. 22);
> - `./referencias/cc-programacao-defensiva.md` (§3.3: validação nas fronteiras
>   públicas e mensagens de erro sem vazamento Cap. 8).

## Entradas obrigatórias

Leia o Contexto canônico do incremento (ver `_comum.md`).

Obrigatoriedade de PRD/TechSpec por trilha: ver `_comum.md`.

## Saída

```text
sdd/incrementos/[feature]/qa/task_NN-qa-report.md
```

Se encontrar bugs, registre:

```text
sdd/incrementos/[feature]/bugs.md
```

## Etapas

1. Leia o incremento SDD, impactos contratuais, o contrato vivo relacionado, PRD, TechSpec, task e
   cenários `SCN-*`.
2. Monte checklist de QA por cenário e superfície (Cap. 20, 22 e 29):
   - fluxo nominal (*clean test*) de cada `SCN-*`;
   - **fronteiras observáveis** (`abaixo`, `no limite` e `acima`; listas com `0`,
     `1` e limite máximo);
   - **entradas sujas (*dirty tests* como consumidor)**: campos vazios/ausentes,
     payloads acima do limite, tipos/formatos inválidos, chamadas repetidas
     (idempotência) e tentativas sem permissão/outro tenant;
   - entrada/payload e resultado esperado (confirmando que erros são claros ao
     consumidor, distinguem `"vazio"` de `"falha"` e **não vazam** stack trace,
     SQL ou segredos);
   - cobertura por camada: UI, API, CLI ou efeito observável aplicável;
   - contrato frontend/backend e costura `produces`, quando houver;
   - Comportamento no impacto contratual e *smoke test* integrado com
     comportamentos já descritos em `sdd/contratos/`;
   - verificação de segurança/isolamento;
   - acessibilidade/performance, quando aplicável;
   - evidência.
3. Prepare ambiente local conforme o projeto. Estratégia, em ordem de
   preferência: testes E2E automatizados existentes > chamadas diretas à API
   (curl/cliente HTTP) > CLI > inspeção manual assistida da UI. Consulte
   README/scripts do repositório para subir o ambiente.
4. Execute fluxos por UI/API/CLI.
5. Para incremento full-stack, valide ao menos uma jornada UI -> API -> efeito
   observável/persistência para cada cenário aplicável.
6. Rode gates relevantes.
7. Registre bugs com reprodução objetiva e severidade P0–P3 (ver `_comum.md`).

Válvula de escape: se um cenário não puder ser exercitado (ambiente não sobe,
UI inacessível ao agente, dependência externa indisponível), registre limitação
objetiva no relatório — motivo e o que seria necessário — e marque o cenário
como NAO_VERIFICADO (nunca como PASSOU).

Cenários `@MANUAL-ONLY` (humano no loop): como o QA roda em agent isolado e não
executa validações puramente humanas, gere no relatório um **roteiro objetivo de
verificação manual** (pré-condição, passos e resultado esperado) e solicite ao
usuário a evidência (responsável, data, passos executados e resultado). Enquanto
essa evidência não for fornecida, marque o cenário como `NAO_VERIFICADO` com
status de **pendência de validação manual** — isso impede `Status: APROVADO`,
mas **não** abre bug em `bugs.md` nem aciona `09-corrigir-bugs.md` (não há
defeito de código). Para fechar o QA, o usuário reinvoca `08-executar-qa.md`
(skill `<prefixo>-executar-qa [feature]`) informando a evidência manual, que é
registrada na seção correspondente e na coluna `Evidência` antes de atualizar o
status para `APROVADO` (os cenários automatizados só precisam ser reexecutados
se o código mudou desde o relatório anterior).

## Template do relatório

Gere **um relatório por task** do incremento (`qa/task_NN-qa-report.md`),
inclusive para tasks sem cenário comportamental (`docs`, `refactor`, `chore`) —
nesse caso, use `- Status: APROVADO` com observação "sem cenário comportamental
aplicável". Na linha `- Status:`, deixe **um único valor em maiúsculas**
(`APROVADO` ou `REPROVADO`), pois `sdd validate --pre-consolidate` exige
exatamente esse formato:

```markdown
# Relatório de QA — task_NN

## Resumo

- Data:
- Status: APROVADO / REPROVADO
- Motivo (se REPROVADO): defeito | pendência manual
- Cenários verificados:
- Bugs encontrados:

## Ambiente

- Comandos executados:
- Dados de teste:
- Dependências mockadas:

## Cenários verificados

| Comportamento | Cenário | Fluxo | Resultado | Evidência |
| --- | --- | --- | --- | --- |
| [Comportamento] | SCN-XXX | | PASSOU/FALHOU/NAO_VERIFICADO | |

## Validação manual (`@MANUAL-ONLY`, se houver)

[Omitir se não houver cenário `@MANUAL-ONLY`. Quando houver, registre o roteiro
(pré-condição, passos, resultado esperado) e, ao receber do usuário, a evidência
(responsável, data, passos executados e resultado).]

## Impactos contratuais

| Domínio | Impacto | Verificação | Resultado |
| --- | --- | --- | --- |

## Cobertura backend/frontend

| Camada | Verificação | Resultado | Evidência |
| --- | --- | --- | --- |

## Segurança e isolamento

| Verificação | Resultado | Observações |
| --- | --- | --- |

## Acessibilidade / performance

| Verificação | Resultado | Observações |
| --- | --- | --- |

## Bugs

| Bug | Severidade | Status |
| --- | --- | --- |

## Conclusão

[Parecer final.]
```

## Template de bug

```markdown
## BUG-XXX — [título]

- Severidade: P0/P1/P2/P3
- Task relacionada:
- Cenário relacionado:
- Ambiente:
- Passos para reproduzir:
- Resultado esperado:
- Resultado observado:
- Evidência:
- Status: Aberto
```

## Critérios de aprovação

QA só aprova quando todos os `SCN-*` aplicáveis passaram (incluindo evidência
manual obrigatória para cenários `@MANUAL-ONLY`), impactos contratuais foram
validados como comportamento observável, backend/frontend e contratos entre
camadas aplicáveis foram exercitados, gates relevantes estão verdes, não há bug
bloqueante, e segurança/acessibilidade/performance aplicáveis foram verificadas.

## Roteamento

Se o Status for REPROVADO por defeito/bug encontrado, registre os bugs em
`bugs.md` e acione `09-corrigir-bugs.md`. Após as correções, re-execute este QA
para os cenários reprovados e gere novo relatório. Se o bloqueio for apenas
pendência de evidência humana de cenário `@MANUAL-ONLY`, aguarde a evidência do
usuário e atualize o relatório sem acionar o `09`. O incremento só segue para
`10-consolidar-contrato-vivo.md` com QA APROVADO.
