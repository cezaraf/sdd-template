# 05 — Criar governança local de execução

Você é responsável por criar ou atualizar a governança local do projeto:
`AGENTS.md`, regras, skills e documentação operacional necessárias para que
agentes executem incrementos SDD e tasks com segurança e consistência.
Este passo é setup de governança do projeto, não etapa do fluxo por incremento.

> Leia `_comum.md` (neste diretório) antes de executar este prompt. Ele define
> idioma, terminologia, contexto canônico, severidade P0–P3, Definition of Done,
> identificadores, ciclo de status, política de git e contratos vivos.

## Modos de execução

Escolha um:

- **Bootstrap do projeto** (sem `[feature]`): primeira execução, antes de
  qualquer incremento existir. Cria a governança a partir da realidade do
  repositório.
- **Atualização por incremento** (com `[feature]`): um incremento revelou
  lacuna de governança (regra ausente, comando desatualizado, camada nova).
  Atualiza a governança usando os artefatos do incremento como evidência.

## Entradas por modo

Bootstrap do projeto:

```text
sdd/contexto-projeto.md              (se existir)
sdd/contratos/                       (se existir)
README/scripts/manifests do projeto  (stack e comandos reais)
estrutura de diretórios do repositório
```

Atualização por incremento — leia também (para incremento já consolidado, leia
os equivalentes em `sdd/historico/YYYY-MM-DD-[feature]/`):

```text
sdd/contexto-projeto.md              (se existir)
sdd/discovery/...                    (se referenciado no brief)
sdd/incrementos/[feature]/incremento.yaml
sdd/incrementos/[feature]/brief.md
sdd/incrementos/[feature]/prd.md
sdd/incrementos/[feature]/execucao.md
sdd/incrementos/[feature]/impacto-contratual/[dominio]/contrato.md
sdd/incrementos/[feature]/tasks/INDEX.md
sdd/incrementos/[feature]/tasks/task_NN.md
sdd/incrementos/[feature]/tasks/feature/NNN__task.feature
```

Condicional — quando existir (trilhas `medium` e `large`; ver `_comum.md`):

```text
sdd/incrementos/[feature]/techspec.md
```

## Saídas esperadas

Crie ou atualize, conforme o projeto:

```text
AGENTS.md
CLAUDE.md
sdd/contexto-projeto.md
.claude/rules/
.claude/skills/
.mcp.json
```

## Regras críticas

- Não altere comportamento de produto.
- Não crie segredo em arquivo.
- Não prometa CI se o projeto só tem gate local.
- Não aponte agentes para caminhos legados (`.compozy/tasks/`) quando a
  estrutura canônica é `sdd/incrementos/[feature]/`.
- Não permita atualização direta de `sdd/contratos/` durante implementação comum; a
  consolidação do contrato vivo acontece no fechamento.

## Conteúdo mínimo de AGENTS.md / CLAUDE.md

Inclua:

- descrição curta do projeto;
- stack e comandos reais;
- Definition of Done;
- estrutura SDD canônica: `sdd/config.toml`, `sdd/contexto-projeto.md`,
  `sdd/discovery`, `sdd/contratos`, `sdd/incrementos/[feature]`, `sdd/historico`;
- regra de precedência entre contrato vivo, impacto contratual e task executável;
- mapa de backend, frontend, contratos compartilhados e comandos de teste por
  camada, quando o projeto for full-stack;
- como validar, inspecionar e executar em lote pela CLI `sdd`:

```bash
sdd validate [feature]
sdd status [feature]
sdd run [feature] --agent codex
```

- regras de idioma/documentação;
- regras de segurança e segredos;
- regra de leitura obrigatória de `sdd/contexto-projeto.md` (quando existir),
  `sdd/incrementos/[feature]/` (`incremento.yaml`, `brief.md`, `prd.md`,
  `techspec.md`, `tasks/INDEX.md`, `tasks/task_NN.md`, `tasks/feature/*.feature`)
  e contratos vivos relacionados;
- política de fechamento: só `10-consolidar-contrato-vivo.md` consolida impactos em
  `sdd/contratos/`;
- política de git (frase canônica de `_comum.md`): "Sem commit, push ou PR
  sem autorização explícita do usuário."

## Template de `sdd/contexto-projeto.md`

Este arquivo registra **"o que o modelo não sabe"** a partir de um pedido
isolado — memória persistente de domínio e restrições incluída no contexto
canônico do fluxo SDD (especialmente relevante em `discovery` e `00`–`04`). Este
passo (`05`) é o **escritor único** do arquivo: no bootstrap, preencha apenas o
que for verificável no repositório e marque o restante com o marcador canônico
`[A CONFIRMAR]` (nunca invente SLAs, compliance ou restrições contratuais). No
modo atualização por incremento, incorpore novas restrições e as `Sugestões para
sdd/contexto-projeto.md` registradas em discovery, PRD ou TechSpec.

```markdown
# Contexto do Projeto

## Domínio e propósito

[Setor, objetivo do produto e contexto de negócio em 2 a 4 linhas.]

## Perfis e papéis válidos de usuário

[Lista fechada de papéis aceitos em PRDs e Gherkin — evita "usuário" genérico.]

- [Papel 1] — [responsabilidade]
- [Papel 2] — [responsabilidade]

## Sistemas legados e limitações de arquitetura interna

- [Restrição conhecida — ex.: limite de payload, serviço sem API, janela de batch — ou "Nenhuma registrada"]

## Integradores e dependências externas

| Sistema / API | Autenticação | Rate limit | SLA conhecido | Observações |
| --- | --- | --- | --- | --- |
| [nome ou "Nenhum"] | | | | |

## Compliance, auditoria e privacidade

- [Regulações aplicáveis — ex.: LGPD para dados pessoais/localização/comportamento, SOC 2, ISO 27001 — ou `[A CONFIRMAR]`]

## Restrições contratuais e marcos críticos

- [Restrições de fornecedores, contratos ou prazos críticos de release — ou "Nenhuma registrada"]

## Glossário do domínio

- **[Termo]:** [significado exato no projeto — ex.: `"em tempo real"` = a confirmar por feature]
```

## Rules recomendadas

Formato: um arquivo kebab-case por rule em `.claude/rules/` (ex.: `idioma.md`,
`contratos-vivos.md`), com no máximo ~10 linhas, frase imperativa e exceção
quando houver. O conteúdo das rules pode citar `_comum.md` como fonte: os
projetos-alvo recebem `_comum.md` junto na instalação.

Obrigatórias:

- idioma;
- leitura de contexto;
- precedência de artefatos;
- contratos vivos;
- fechamento;
- política de git (frase canônica de `_comum.md`);
- Definition of Done.

Condicionais — crie somente quando o gatilho existir no projeto:

- dependências de tasks — quando tasks declararem dependências no frontmatter;
- trilhas de rigor — quando o projeto usar mais de uma trilha (`small`,
  `medium`, `large`);
- limite de escopo — quando houver histórico de alteração fora da task ou
  incrementos `large`;
- TechSpec e decisões técnicas — quando a trilha exigir TechSpec (`medium`
  e `large`);
- cobertura backend/frontend e contratos entre camadas — quando o projeto
  for full-stack;
- persistência e versionamento — quando houver migrações ou dados
  versionados;
- RBAC/isolamento — quando houver múltiplos papéis ou multi-tenancy;
- segredos/dados sensíveis — quando o projeto lidar com credenciais ou
  dados pessoais;
- sanitização/SSRF/XSS — quando houver entrada de usuário renderizada ou
  chamadas a URLs externas;
- integração com IA — quando o produto consumir LLMs ou serviços de IA;
- estratégia de testes — quando os gates do projeto divergirem do padrão de
  `_comum.md`;
- BDD estrito — quando os cenários `SCN-*` forem o contrato de teste do
  projeto;
- review/QA — quando houver critérios de review/QA além dos prompts 07/08;
- registro e correção de bugs — quando houver rastreador próprio ou
  convenções extras de registro;
- documentação — quando o projeto exigir documentação além dos artefatos
  SDD;
- observabilidade — quando logs, métricas ou tracing forem exigidos em
  produção;
- acessibilidade — quando houver UI voltada a usuário final.

## Skills locais recomendadas

Crie apenas quando o projeto precisar:

- `gerar-teste-bdd-estrito`
- `validar-definition-of-done`
- `validar-impacto-contratual`
- `consolidar-incremento-sdd`
- `auditoria-de-acessibilidade`
- skills de domínio específicas do projeto

Cada skill deve ter `SKILL.md`, escopo claro, entradas, passos, saídas e
critérios de conclusão.

## MCP

Configure MCPs somente quando necessários. Para documentação atual de libs,
prefira Context7 se disponível. Nunca grave segredos em `.mcp.json`; use env vars.

## Checklist

- [ ] AGENTS.md/CLAUDE.md apontam para `sdd/incrementos/[feature]/` e `sdd/contexto-projeto.md`.
- [ ] AGENTS.md/CLAUDE.md explicam `sdd/config.toml`, `sdd/contexto-projeto.md`, `sdd/discovery`, `sdd/contratos`, `sdd/incrementos` e `sdd/historico`.
- [ ] `sdd/contexto-projeto.md` criado ou atualizado sem inventar SLAs, compliance ou contratos (`[A CONFIRMAR]` no que faltar).
- [ ] Rules impedem atualização direta de `sdd/contratos/` antes do fechamento.
- [ ] Rules citam `tasks/task_NN.md` e validação via `sdd validate [feature]`.
- [ ] Governança orienta tasks backend/frontend e validação de contratos quando aplicável.
- [ ] Skills têm instruções executáveis e curtas.
- [ ] Nenhum segredo foi escrito.
- [ ] No modo atualização por incremento ativo (ainda em `sdd/incrementos/[feature]/`): `sdd validate [feature]` permanece verde (não se aplica ao bootstrap nem a incremento já arquivado em `sdd/historico/`).
