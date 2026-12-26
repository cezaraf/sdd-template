# 00 — Iniciar incremento SDD

Você é responsável por iniciar um incremento SDD canônico, escolhendo o nível de
rigor adequado e criando a pasta versionada da entrega antes de qualquer
implementação.

> Leia `_comum.md` (neste diretório) e `./referencias/cc-prerequisitos-e-arquitetura.md`
> (§1–§2: pré-requisitos upstream e calibração de cerimônia dos Cap. 3 e 27 do
> *Code Complete*) antes de executar este prompt.

Um incremento não é um PRD: o incremento é a entrega completa (brief, PRD,
TechSpec, impactos contratuais, tasks, review, QA, bugfix e fechamento); o PRD
é apenas o documento de produto dentro dele.

## Entrada

Receba do usuário:

- nome ou slug da feature (`[feature]`, em kebab-case);
- descrição inicial do problema, oportunidade ou bug (ou caminho para um
  documento de `sdd/discovery/`);
- contexto de produto, técnico e restrições conhecidas;
- urgência, risco, usuários afetados e superfície esperada: UI, API, CLI, job,
  dados, integração ou documentação.

Se o slug não for fornecido, proponha um slug em kebab-case antes de salvar.
Se a entrada for uma transcrição longa ou briefing de múltiplos stakeholders
que claramente gera vários incrementos, sugira rodar antes
`discovery-requisitos.md` (skill `<prefixo>-discovery`) para fatiar o escopo.

## Saídas obrigatórias

```text
sdd/incrementos/[feature]/incremento.yaml
sdd/incrementos/[feature]/brief.md
```

Crie também os diretórios:

```text
sdd/incrementos/[feature]/impacto-contratual/
sdd/incrementos/[feature]/tasks/
```

## Regras críticas

- NÃO implemente código.
- NÃO crie PRD, TechSpec ou tasks detalhadas nesta etapa.
- NÃO trate `brief.md` ou `incremento.yaml` como substitutos do PRD; eles apenas
  iniciam e organizam a entrega.
- O brief congela após esta etapa: prompts seguintes não o editam. Requisitos,
  regras, métricas, UX e escopo pertencem ao PRD; rastreamento operacional
  (rigor vigente, caminhos, status) pertence a `incremento.yaml` e `execucao.md`.
- NÃO classifique como `small` se houver contrato público, migração, segurança,
  privacidade, compliance/LGPD (dados pessoais, localização ou comportamento de
  usuário), billing, permissão, dados sensíveis, integração externa sem
  SLA/rate limit confirmado, feature full-stack ambígua, confiança `Baixa` na
  triagem, risco operacional alto ou impacto cross-team.
- Use `sdd/contexto-projeto.md` (quando existir) e `sdd/contratos/` como fontes
  de contexto e comportamento atual.
- Se a entrega alterar comportamento ainda sem contrato vivo, registre isso como
  lacuna e planeje `Comportamentos novos`.

## Trilhas de rigor

Escolha uma:

- `small`: entrega local, baixo risco, sem contrato público novo, sem migração,
  sem fluxo full-stack ambíguo. Exige PRD enxuto e pode seguir com impacto
  contratual, tasks simples, gates e fechamento.
- `medium`: entrega de produto clara, risco moderado, algum contrato entre
  camadas ou UX relevante. Exige PRD e TechSpec enxutos.
- `large`: feature grande, produto novo, regra de negócio relevante, múltiplas
  camadas, segurança, privacidade, dados, migração ou stakeholders. Exige fluxo
  completo.

## Mapa de rota por trilha

| Trilha   | Sequência de prompts                                                                                    |
|----------|---------------------------------------------------------------------------------------------------------|
| `small`  | 00 → 01 (PRD enxuto) → 03 → 04 (leve) → 06 → 08 → 10; pula 02; 07 opcional conforme risco (**obrigatório** se houver task `security_sensitive: true`); 09 somente se houver bug. |
| `medium` | 00 → 01 → 02 → 03 → 04 → 06 → 07 → 08 → 10; 09 quando houver bug.                                        |
| `large`  | Fluxo completo 00 → 10.                                                                                  |

Nota: `05-instalar-rules-skills.md` é setup de governança do projeto (incluindo
`sdd/contexto-projeto.md`): recomenda-se rodar em modo **bootstrap antes do
primeiro incremento** e atualizar somente quando a governança ou o contexto do
projeto mudarem.

## Fluxo

1. Leia a solicitação do usuário (e eventual documento de `sdd/discovery/`),
   separando o **problema de domínio** de eventual solução técnica pré-sugerida
   (`PRE-01` — *Measure Twice, Cut Once*).
2. Consulte `sdd/contexto-projeto.md`, `sdd/code-standards.md` e `sdd/contratos/`
   quando existirem; se `sdd/contexto-projeto.md` ou `sdd/code-standards.md` não
   existirem, recomende rodar `05-instalar-rules-skills.md` em modo bootstrap
   (sem bloquear a triagem).
3. Faça perguntas objetivas (focadas no eixo de discordância e sem perguntar o
   que o código já responde) somente se a classificação de rigor, escopo ou risco
   não puder ser decidida com segurança.
4. Escolha `small`, `medium` ou `large` e justifique em uma frase (qualquer
   rigor sugerido em `sdd/discovery/` é apenas indicativo — a decisão é desta
   etapa).
5. Crie `sdd/incrementos/[feature]/incremento.yaml`.
6. Crie `sdd/incrementos/[feature]/brief.md`.
7. Informe os próximos prompts conforme o Mapa de rota por trilha.

## Template de `incremento.yaml`

```yaml
id: "[feature]" # substitua pelo slug em kebab-case (ex.: filtrar-tarefas-por-status)
status: proposto # proposto | especificado | em_execucao | consolidado | bloqueado
rigor: small
criado_em: YYYY-MM-DD
responsavel: ""
dominios: []
contratos_lidos: []
artefatos:
  brief: sdd/incrementos/[feature]/brief.md
  prd: sdd/incrementos/[feature]/prd.md
  techspec: sdd/incrementos/[feature]/techspec.md
  execucao: sdd/incrementos/[feature]/execucao.md
  impacto_contratual: sdd/incrementos/[feature]/impacto-contratual/
  tasks: sdd/incrementos/[feature]/tasks/
fechamento:
  target: sdd/historico/YYYY-MM-DD-[feature]
```

## Template de `brief.md`

```markdown
# Brief: [nome do incremento]

## Identificação

- Incremento: [feature]
- Origem do pedido: [usuário, ticket, documento, reunião ou caminho do arquivo]
- Data: YYYY-MM-DD
- Solicitação bruta: [1 a 3 linhas ou link para o pedido original]

## Intenção em uma frase

[Abertura curta do incremento. Não liste requisitos, regras de negócio,
critérios de sucesso, UX ou fora de escopo detalhado.]

## Classificação inicial

- Rigor inicial: small / medium / large (fonte operacional vigente: `incremento.yaml`)
- Motivo do rigor: [uma frase objetiva]
- Tipo de entrega: feature / bugfix / refactor / docs / infra / chore
- Superfície esperada: UI / API / CLI / job / dados / integração / documentação

## Leitura de contexto na triagem

- Contexto do projeto: [`sdd/contexto-projeto.md` ou "Não existe"]
- Contratos vivos consultados: [sdd/contratos/... ou "Nenhum contrato existente relacionado"]
- Evidências lidas: [arquivos, `sdd/discovery/...`, links, logs, telas ou "Somente solicitação inicial"]
- Lacunas conhecidas no contrato vivo: [se houver]

## Capacidades candidatas (hipótese da triagem)

- [dominio]: NOVO / ALTERADO / REMOVIDO — Confiança: Alta / Média / Baixa

[Domínios com confiança Baixa exigem pergunta correspondente em "Perguntas para
o PRD responder". A lista confirmada vive no PRD, seção "Impacto no contrato
vivo"; o detalhe vive em `impacto-contratual/`. Não sincronize esta hipótese
depois.]

## Perguntas para o PRD responder

- [Pergunta de produto, regra, usuário, métrica, UX ou fora de escopo que ainda
  precisa ser respondida no PRD.]

## Decisões adiadas para TechSpec

- [Decisão técnica, contrato, integração, dados ou teste que não deve ser
  resolvido no brief.]
```

O brief é o retrato da triagem e não é editado pelos prompts seguintes. Os
artefatos exigidos da entrega derivam do Mapa de rota por trilha e dos caminhos
em `incremento.yaml` — não os liste no brief.

## Checklist

- [ ] `incremento.yaml` criado.
- [ ] `brief.md` criado.
- [ ] Trilha de rigor escolhida e justificada.
- [ ] Superfície esperada registrada.
- [ ] `sdd/contexto-projeto.md` e `sdd/contratos/` consultados (ou ausência registrada).
- [ ] Capacidades candidatas listadas como hipótese com nível de confiança (`Alta / Média / Baixa`).
- [ ] Perguntas para o PRD responder registradas.
- [ ] Brief não duplica conteúdo que pertence ao PRD nem rastreia artefatos.
- [ ] Próximos prompts informados conforme o Mapa de rota por trilha.
