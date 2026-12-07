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

## Contexto canônico do incremento

Salvo instrução específica do prompt, leia integralmente:

```text
sdd/contexto-projeto.md                       (quando existir)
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
3. os gates do projeto passaram (lint, typecheck, build, testes, E2E aplicável);
4. `sdd validate [feature]` passou;
5. nenhuma regra crítica foi violada (contratos, segredos, escopo).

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
