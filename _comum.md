# Regras comuns do fluxo SDD

Este arquivo é a fonte única das regras compartilhadas por
`discovery-requisitos.md` e pelos prompts `00` a `10`. Todo prompt do fluxo
exige a leitura deste arquivo antes da execução. Ele é instalado junto com os
prompts no projeto-alvo.

## Idioma

Toda comunicação e documentação em português brasileiro (pt-BR), exceto nomes
oficiais de tecnologias, comandos, identificadores e campos de protocolo.

## Terminologia

- **Incremento**: a entrega completa — brief, PRD, TechSpec, impactos
  contratuais, tasks, review, QA, bugfix e fechamento. O PRD é apenas o
  documento de produto dentro do incremento.
- **`[feature]`**: slug do incremento em kebab-case, usado em caminhos e
  comandos `sdd`. Não confundir com `FEAT-NNN` (funcionalidade no PRD) nem
  com arquivos `.feature` (Gherkin).
- **Brief** (`sdd/incrementos/[feature]/brief.md`): retrato imutável da triagem
  — origem, intenção, classificação inicial, capacidades candidatas e perguntas
  para o PRD. Congela após o passo 00; nunca contém requisitos, regras,
  métricas ou escopo detalhado (pertencem ao PRD) nem rastreia artefatos
  (pertence a `incremento.yaml` e `execucao.md`). Analogia: o brief é a ficha
  de abertura do chamado; o PRD é o diagnóstico. O valor do brief é exatamente
  não mudar — responder, meses depois, "por que este incremento existiu e por
  que foi classificado assim".
- **Contrato vivo** (`sdd/contratos/[dominio]/contrato.md`): fonte de verdade
  do comportamento atual e consolidado do sistema, por domínio.
- **Impacto contratual**
  (`sdd/incrementos/[feature]/impacto-contratual/[dominio]/contrato.md`):
  mudança de comportamento planejada por esta entrega. Formato canônico
  definido em `03-criar-tasks.md`.
- **Contexto do projeto** (`sdd/contexto-projeto.md`, opcional): memória
  persistente do que não aparece em pedidos isolados — domínio, perfis válidos
  de usuário, limitações de sistemas legados, SLAs/rate limits de integradores,
  compliance/LGPD, restrições contratuais e glossário do domínio. **Escritor
  único:** `05-instalar-rules-skills.md` (bootstrap ou atualização por
  incremento); os demais passos não editam o arquivo diretamente e registram
  eventuais sugestões na própria saída.
- **Discovery** (`sdd/discovery/YYYY-MM-DD-[tema].md`, opcional): análise pré-00
  de transcrições ou briefings extensos com múltiplos domínios/stakeholders,
  usada como evidência de entrada para abrir um ou mais incrementos. Congela
  após abrir o primeiro incremento; revisões viram um novo arquivo datado.
- **Padrões de código do projeto** (`sdd/code-standards.md`, opcional): guia
  enxuto (`< 300` linhas) com exemplos contrastivos (`CERTO` vs `ERRADO`),
  tratamento de erros, convenções reais e arquivos exemplares extraídos do
  repositório pelo passo `05-instalar-rules-skills.md` (com cabeçalho
  `<!-- base-commit: ... -->`) para evitar que agentes gerem dialetos genéricos.
- **Referências Code Complete** (`referencias/cc-*.md`, instaladas ao lado deste
  `_comum.md`): 10 módulos temáticos cobrindo os requisitos, métricas e
  checklists de *Code Complete, 2nd Ed.* (Steve McConnell) e mecânicas de
  engenharia do `code-foundations`, carregados **sob demanda** conforme a etapa
  e o campo `references` de cada `task_NN.md`.

## Contexto canônico do incremento

Salvo instrução específica do prompt, leia integralmente:

```text
sdd/contexto-projeto.md                       (quando existir)
sdd/code-standards.md                         (quando existir, especialmente em 02, 06, 07 e 09)
sdd/incrementos/[feature]/incremento.yaml
sdd/incrementos/[feature]/brief.md
sdd/incrementos/[feature]/prd.md
sdd/incrementos/[feature]/techspec.md         (quando exigida pela trilha)
sdd/incrementos/[feature]/execucao.md
sdd/incrementos/[feature]/impacto-contratual/[dominio]/contrato.md
sdd/incrementos/[feature]/tasks/INDEX.md
sdd/incrementos/[feature]/tasks/task_NN.md
sdd/incrementos/[feature]/tasks/feature/NNN__task.feature
sdd/contratos/[dominio]/contrato.md
```

Cada prompt lista apenas as entradas adicionais específicas dele.

## Artefatos obrigatórios por trilha

PRD é obrigatório para todos os incrementos, inclusive `small` (enxuto).
TechSpec é obrigatória para `medium` e `large`. Para `small`, a TechSpec pode
ser ausente somente quando `prd.md`, impactos contratuais, tasks e `.feature`
cobrem o contrato de execução. O `brief.md` serve apenas como triagem do
incremento e nunca substitui o PRD.

## Escala de severidade (P0–P3)

Escala única para auditoria (04), review (07), QA (08) e bugs (09):

- **P0 — bloqueante**: corrupção de dados, falha de segurança, contrato vivo
  violado, perda funcional sem workaround.
- **P1 — alta**: comportamento contratual incorreto, cenário `SCN-*` reprovado,
  sem workaround razoável.
- **P2 — média**: defeito com workaround; registrar decisão.
- **P3 — baixa**: cosmético ou melhoria.

`P0` e `P1` abertos bloqueiam a consolidação (10). `P2` e `P3` não bloqueiam,
mas exigem registro.

## Definition of Done (fallback)

Quando `AGENTS.md` ou `.claude/rules/` não definirem DoD própria, uma task só
está concluída quando:

1. os critérios de sucesso da `task_NN.md` foram atendidos;
2. todo `SCN-*` da task tem teste automatizado verde citando o ID — exceto
   cenários `@MANUAL-ONLY` justificados, que devem ser excluídos do runner BDD
   estrito e listados para verificação manual no QA (`08`); a evidência manual
   é condição de aprovação do QA (`08`) e da consolidação (`10`), não da
   conclusão da task;
3. os gates do projeto passaram (lint, typecheck, build, testes, E2E aplicável)
   com **zero novos warnings** e ***Test Anchoring* intacto** (nenhum teste
   existente foi removido, pulado ou enfraquecido);
4. os invariantes de construção (*Code Complete*) e os checklists `referencias/cc-*.md`
   atribuídos à task foram respeitados;
5. `sdd validate [feature]` passou;
6. nenhuma regra crítica foi violada (contratos, segredos, escopo, costuras `produces`).

## Esquema de identificadores

Numeração sequencial a partir de `001`, única dentro do incremento:

- `RF-NNN` / `RNF-NNN`: requisitos funcionais / não funcionais (PRD).
- `BR-NNN`: regra de negócio (PRD).
- `PRM-NNN`: premissa assumida na ausência de resposta do usuário (PRD).
- `FEAT-NNN`: funcionalidade de produto derivada do PRD; mapeia um ou mais RF;
  listada no `INDEX.md`.
- `SCN-NNN`: cenário BDD; não reinicia a numeração por arquivo `.feature`; cada
  `SCN` vive em exatamente um `.feature` e é citado por pelo menos um teste
  (ou verificado manualmente no QA quando marcado com `@MANUAL-ONLY`).
- `TST-NNN`: teste planejado, derivado de cenário ou contrato.
- `REVIEW-NNN`: issue de review (07).
- `BUG-NNN`: bug registrado (08/09).

Cadeia de rastreabilidade: `RF/RNF → BR → FEAT → Comportamento → SCN → task → testes`.

## Ciclo de vida do incremento

Campo `status` do `incremento.yaml`:

```text
proposto → especificado → em_execucao → consolidado
                     (qualquer etapa) → bloqueado
```

- `proposto`: criado pelo passo 00.
- `especificado`: definido pelo passo 04 quando a auditoria resulta `PRONTO`.
- `em_execucao`: definido pelo passo 06 ao iniciar a primeira task.
- `consolidado`: definido pelo passo 10 antes de mover para `sdd/historico/`.
- `bloqueado`: definido por 04 ou 10 quando um gate impede o avanço. Para sair de
  `bloqueado`, corrija a causa do bloqueio e retorne para `especificado` (nova
  auditoria `04` com `Status: PRONTO`) ou `em_execucao` (quando o bloqueio ocorreu
  na consolidação/execução e o gate foi sanado).

## Qualidade de requisitos, ambiguidade e controle de alucinação

Regras compartilhadas por `discovery-requisitos.md` e pelo fluxo `00`–`10`
(autoria e auditoria em `00`–`04`; tratamento de `@MANUAL-ONLY` e marcadores
em `06`–`10`):

### Protocolo de ambiguidade

Nunca invente valores numéricos de performance, latência, volume, SLA, limites
ou regras de integração/aprovação a partir de termos vagos. Ao encontrar termos
pseudo-específicos, substitua qualquer número ausente por `[A CONFIRMAR]`,
marque `[AMBIGUIDADE]` inline e registre pergunta numerada no formato
`[pergunta direta] → [impacto se não clarificado]` (com duas interpretações
alternativas quando o impacto arquitetural ou de escopo for alto):

- **Desempenho/velocidade** (`rápido`, `em tempo real`, `responsivo`,
  `performático`): solicitar SLA em ms ou req/s.
- **Escala** (`muitos usuários`, `grande volume`, `alta demanda`): solicitar
  ordem de magnitude.
- **Segurança/privacidade** (`seguro`, `protegido`, `com controle de acesso`):
  solicitar padrão ou regulação aplicável (LGPD, SOC 2, ISO 27001, OWASP, RBAC).
- **Integração** (`conectar com X`, `importar de Y`, `sincronizar com Z`):
  solicitar disponibilidade de API, autenticação, formato de dados, rate
  limiting e SLA do sistema externo.
- **Aprovação/revisão** (`aprovado por`, `validado pelo gestor`): solicitar
  quem aprova, prazo de resposta e comportamento em expiração.

Diferencie `PRM-NNN` de especificação inventada: `PRM-NNN` serve apenas para
premissas operacionais seguras deriváveis do contexto; SLA, métricas de
performance, contratos externos e compliance exigem `[A CONFIRMAR]`.

### Marcadores canônicos de incerteza

- `[AMBIGUIDADE]`: termo vago detectado na entrada (bloqueia `PRONTO` e
  consolidação se permanecer aberto no escopo).
- `[A CONFIRMAR]`: valor ou regra ausente que exige resposta humana (bloqueia
  `PRONTO` na auditoria se estiver no escopo da entrega).
- `[CONFLITO]`: posições divergentes entre stakeholders ou fontes (documente as
  duas posições sem resolver unilateralmente — decisão humana).
- `[VALIDAR COM EQUIPE]`: requisito mencionado por um único stakeholder em
  discovery e ainda não confirmado pelos demais.
- `[ANTI-PADRÃO: tipo]`: marcação inline de um dos 5 anti-padrões abaixo antes
  da reescrita do requisito.
- `@MANUAL-ONLY`: tag Gherkin para cenário que genuinamente não pode ser
  automatizado (exige justificativa explícita no `.feature`/`task_NN.md`,
  exclusão no runner BDD estrito e evidência manual obrigatória no QA `08`).

### 4 Flags de alucinação de especificação

- `[ESPECIFICAÇÃO INVENTADA]`: número, SLA, latência, volume ou percentual
  inserido sem origem no input, contexto do projeto ou contrato vivo.
- `[DEPENDÊNCIA NÃO MAPEADA]`: integração, API ou serviço externo pressuposto
  sem confirmação de disponibilidade, formato, autenticação, rate limit e SLA.
- `[VIABILIDADE TÉCNICA SILENCIOSA]`: requisito que pressupõe infraestrutura,
  dados históricos ou arquitetura não confirmados (sinalizar para a TechSpec/02
  — na trilha `small`, reclassificar para `medium` —, nunca decidir no PRD).
- `[GOLD PLATING]`: requisito ou critério de aceite sem correspondência direta
  com o pedido/brief/discovery ou contrato vivo (remover do escopo principal ou
  mover para `Fora de escopo`).

### 5 Anti-padrões obrigatórios de detectar

1. **Voz passiva sem sujeito** (`"os dados devem ser validados"`): identificar
   quem executa a ação.
2. **Resultado não verificável** (`"boa experiência"`, `"intuitivo"`,
   `"corretamente"`, `"adequadamente"`, `"de forma rápida"`): exigir critério
   mensurável ou observável.
3. **Escopo implicitamente infinito** (`"todos os tipos de arquivo"`,
   `"qualquer dispositivo"`): exigir lista explícita e fechada.
4. **Requisito duplo (`E` problemático)**: decompor capacidades distintas em
   requisitos/tasks independentes.
5. **Dependência circular**: identificar pré-requisito real e fronteira mockável.

### Qualidade de histórias e Gherkin

- **Papel específico obrigatório**: nunca use `"usuário"` genérico; use o papel
  real do domínio (alinhado a `sdd/contexto-projeto.md` quando existir).
- **`Dado`** descreve estado inicial — nunca uma ação.
- **`Quando`** descreve exatamente um evento ou ação.
- **`Então`** descreve resultado verificável por automação — termos subjetivos
  (`corretamente`, `adequadamente`, `rapidamente`, `intuitivo`) são proibidos.
- **Cobertura mínima**: todo `Comportamento` do impacto contratual com
  `.feature` deve conter pelo menos um cenário de **happy path** e um de
  **edge case** (erro, validação ou limite); se não houver caminho de erro ou
  limite aplicável, registre a justificativa `"sem caminho de erro/limite
  aplicável"` no `.feature`.

## Contratos vivos

Não altere `sdd/contratos/` fora do fechamento (`10-consolidar-contrato-vivo.md`);
mudanças de comportamento entram em
`sdd/incrementos/[feature]/impacto-contratual/`.

## Política de git

Sem commit, push ou PR sem autorização explícita do usuário.

## Segurança e testes

- Não use serviços externos reais em testes automatizados; mocks somente nas
  fronteiras externas.
- Não exponha segredos em logs, fixtures, snapshots ou relatórios.
- Não suprima lint, typecheck ou teste para "passar".

## Disciplina de engenharia e construção (Code Complete + Code Foundations)

Qualidade de construção não é acidental. Em toda geração, edição, depuração ou
revisão de código, escolha a opção que: **(1)** reduz a probabilidade de
defeito, **(2)** facilita a leitura humana e a inspeção local, **(3)** mantém o
fluxo de controle simples e visível, **(4)** explicita o significado e as
invariantes dos dados e **(5)** protege as fronteiras de confiança. Nunca troque
clareza por truques compactos ou idiomatismos da moda.

### Módulos temáticos sob demanda (`referencias/cc-*.md`)

Os checklists completos ficam na subpasta `referencias/` no mesmo diretório
deste `_comum.md` (`sdd/prompts/referencias/` no projeto ou
`~/.sdd/prompts/referencias/` no global). **Não carregue todos de uma vez**:
leia apenas os módulos exigidos pela etapa atual ou listados em `references:` no
frontmatter da `task_NN.md`:

| Slug (`references`) | Capítulos (*Code Complete 2*) | Quando carregar |
| --- | --- | --- |
| `cc-prerequisitos-e-arquitetura` | Cap. 1–4, 27–30 + `clarify`/`planning` | `discovery`, `00`–`04` (clarificação por hipóteses, checklists de Requisitos, Arquitetura, Decisões de Construção, Integração e costuras `produces`) |
| `cc-design-rotinas-e-classes` | Cap. 5, 6, 7 | `02`, `06`, `07`, `09` ao desenhar ou revisar módulos, classes, interfaces, herança/contenção, coesão, acoplamento e assinaturas |
| `cc-dados-variaveis-e-nomes` | Cap. 10, 11, 12, 13 | `06`, `07`, `09` ao modelar tipos, escopo/vida de variáveis, nomenclatura do domínio, números/moeda, enums, structs e estado compartilhado |
| `cc-fluxo-de-controle` | Cap. 14, 15, 16, 17, 18, 19 | `06`, `07`, `09` em lógica condicional, laços, recursão, fluxos assíncronos e substituição de ramos por métodos orientados a tabelas |
| `cc-programacao-defensiva` | Cap. 8 | `02`, `04`, `06`, `07`, `08`, `09` em fronteiras de entrada, barricadas, tratamento de erros/exceções e **sempre** que `security_sensitive: true` |
| `cc-pseudocodigo-clareza-e-docs` | Cap. 9, 31, 32 + `code-clarity` | `06`, `07`, `10` ao projetar rotinas não triviais via PPP, *Comments-First*, layout e sincronia de `README`/`AGENTS`/`code-standards` |
| `cc-qualidade-testes-e-inspecao` | Cap. 20, 21, 22 + `post-gate` | `02`, `03`, `04`, `06`, `07`, `08` para derivação de testes (McCabe, fronteiras, *5:1 dirty:clean*), anomalias de dados e inspeção `TRACE` |
| `cc-depuracao-cientifica` | Cap. 23 | `09` (obrigatório) e retentativas de falha no `06` (`STABILIZE → LOCATE → HYPOTHESIZE → EXPERIMENT → FIX → TEST → SEARCH`) |
| `cc-refatoracao-segura` | Cap. 24 | `06` (`type: refactor` ou limpeza estrutural) e `09` (*fix first, then refactor*, *code smells* e rigor em mudanças de 1–5 linhas) |
| `cc-performance-e-padroes` | Cap. 25, 26, 28, 30, 33–35 + `code-standards` | `02`/`06`/`07` quando houver meta de performance (*Measure-First*) e `05` ao gerar/atualizar `sdd/code-standards.md` |

### Invariantes e limiares rápidos (sempre ativos em `06`–`09`)

- **Rotinas e classes (Cap. 5–7)**: coesão funcional (descrevível sem `"e"`),
  `≤ 7` parâmetros (zero flag booleana de modo), **contenção por padrão** sobre
  herança (herança exige LSP estrito e profundidade `< 3`), `≤ 7` membros de
  dados, Lei de Demeter e falha sempre distinguível de retorno vazio/zero/`null`.
- **Dados e nomes (Cap. 10–13)**: menor escopo e *live time* possíveis, um único
  propósito por variável, nomes precisos do domínio (unidades explícitas, zero
  `temp`/`data`/`flag`, zero *magic numbers/strings*), enums para conjuntos
  fechados e sem `float` para valores monetários nem `==` direto em floats.
- **Fluxo de controle (Cap. 14–19)**: aninhamento `≤ 3` níveis, *guard clauses*
  na entrada e caso nominal no `if`, McCabe `≤ 10` (`20+` exige refatoração),
  predicados booleanos nomeados, ordem da reta numérica (`MIN <= x && x <= MAX`),
  `default`/`else` detectando valores inesperados e laços com função única e
  parada garantida.
- **Programação defensiva (Cap. 8)**: validar toda entrada externa na barricada
  (APIs internas via rede/processo/BD contam como externas; caminhos de
  `auth`/`crypto`/`PII`/`RBAC` revalidam com *defense-in-depth*), `assert`
  somente para bugs impossíveis **sem efeito colateral**, zero `catch` vazio e
  zero `catch-log-continue` silencioso.
- **Testes, refatoração e performance (Cap. 22, 24–26)**: *Test Anchoring*
  estrito (conjunto verde só cresce), testes cobrindo fronteiras
  (`abaixo/no/acima`) e *dirty tests* (além do *happy path*), **nunca misturar
  bugfix com refatoração estrutural**, rigor integral em mudanças de `1–5`
  linhas e **zero otimização de performance sem medição antes/depois**.

### Clarificação por hipóteses e *Decide-or-Escalate*

- **Na especificação (`discovery`, `00`–`04`)**: nunca pergunte ao usuário o que
  o próprio repositório responde. Quando houver lacuna de negócio/contrato,
  identifique o eixo de discordância entre 2–4 hipóteses e pergunte mostrando
  exemplos comportamentais diferenciais com sua recomendação.
- **Na construção (`06`)**: resolva detalhes locais de implementação consultando,
  nesta ordem: task/`produces` → TechSpec/PRD/impacto contratual →
  `sdd/code-standards.md` e padrões existentes do código → opção mais
  reversível, registrando decisões relevantes. Pare e escale ao usuário
  **somente diante de uma *one-way door*** (alterar costura `produces` entre
  tasks, mudar escopo/contrato, decisão de segurança/auth, migração destrutiva
  não prevista ou API pública não especificada).
