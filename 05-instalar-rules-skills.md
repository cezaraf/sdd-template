# 05 — Criar governança local de execução

Você é responsável por criar ou atualizar a governança local do projeto:
`AGENTS.md`, regras, skills e documentação operacional necessárias para que
agentes executem incrementos SDD e tasks com segurança e consistência.
Este passo é setup de governança do projeto, não etapa do fluxo por incremento.

> Leia `_comum.md` (neste diretório) e os módulos de referência:
> - `./referencias/cc-performance-e-padroes.md` (Parte B: geração e manutenção
>   de `sdd/code-standards.md` com exemplos contrastivos `DO/DON'T`);
> - `./referencias/cc-prerequisitos-e-arquitetura.md` (§5: Decisões-Chave de
>   Construção do *Code Complete* Cap. 4).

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
sdd/code-standards.md                (se existir)
sdd/contratos/                       (se existir)
README/scripts/manifests do projeto  (stack e comandos reais)
estrutura de diretórios e código real do repositório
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
sdd/code-standards.md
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
  `sdd/code-standards.md`, `sdd/discovery`, `sdd/contratos`,
  `sdd/incrementos/[feature]`, `sdd/historico` e `referencias/cc-*.md`;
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
- regra de leitura obrigatória de `sdd/contexto-projeto.md` e
  `sdd/code-standards.md` (quando existirem), `sdd/incrementos/[feature]/`
  (`incremento.yaml`, `brief.md`, `prd.md`, `techspec.md`, `tasks/INDEX.md`,
  `tasks/task_NN.md`, `tasks/feature/*.feature`), módulos `referencias/cc-*.md`
  listados na task e contratos vivos relacionados;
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

## Postura de qualidade e decisões transversais (Code Complete Cap. 3 / Cap. 4 / Cap. 8)

- **Corretude vs robustez padrão do domínio:** [Corretude / Robustez / Equilibrado — justificativa ou `[A CONFIRMAR]`]
- **Restrições transversais de construção:** [ex.: precisão monetária em centavos, timezone UTC, política de barricadas/erros ou remissão a `sdd/code-standards.md`]

## Glossário do domínio

- **[Termo]:** [significado exato no projeto — ex.: `"em tempo real"` = a confirmar por feature]
```

## Geração e manutenção de `sdd/code-standards.md` (Code Complete Cap. 4/31 + `code-standards`)

Quando o repositório já possuir código-fonte (em bootstrap de repo existente ou
após o primeiro incremento implementado), crie ou atualize `sdd/code-standards.md`
seguindo `referencias/cc-performance-e-padroes.md` (Parte B):

1. Verifique `<!-- base-commit: <sha> -->` no topo de `sdd/code-standards.md`:
   - `0` commits desde `base-commit` → pule;
   - `1–20` commits → atualize apenas seções tocadas pelo `git diff <base-commit>..HEAD`;
   - `21+` commits ou arquivo ausente → faça amostragem em largura do repositório.
2. Escreva apenas convenções reais do projeto (`< 300` linhas), com pares
   contrastivos `CERTO` vs `ERRADO`, estratégia de erros, direção de imports,
   padrões de teste, nomenclatura, organização de arquivos, decisões não óbvias
   e **arquivos exemplares** (*gold standards*). Toda seção deve ter snippet ou
   ponteiro de arquivo real (zero conselho genérico). Se o repositório ainda não
   tiver código de produto no bootstrap zero, crie um esqueleto mínimo marcado
   para preenchimento após o primeiro incremento.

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

- [ ] AGENTS.md/CLAUDE.md apontam para `sdd/incrementos/[feature]/`, `sdd/contexto-projeto.md`, `sdd/code-standards.md` e `referencias/cc-*.md`.
- [ ] AGENTS.md/CLAUDE.md explicam `sdd/config.toml`, `sdd/contexto-projeto.md`, `sdd/code-standards.md`, `sdd/discovery`, `sdd/contratos`, `sdd/incrementos` e `sdd/historico`.
- [ ] `sdd/contexto-projeto.md` criado ou atualizado sem inventar SLAs, compliance ou contratos (`[A CONFIRMAR]` no que faltar).
- [ ] `sdd/code-standards.md` criado ou atualizado com `<!-- base-commit -->` e exemplos/ponteiros reais do repositório (sem prosa genérica).
- [ ] Rules impedem atualização direta de `sdd/contratos/` antes do fechamento.
- [ ] Rules citam `tasks/task_NN.md` e validação via `sdd validate [feature]`.
- [ ] Governança orienta tasks backend/frontend e validação de contratos quando aplicável.
- [ ] Skills têm instruções executáveis e curtas.
- [ ] Nenhum segredo foi escrito.
- [ ] No modo atualização por incremento ativo (ainda em `sdd/incrementos/[feature]/`): `sdd validate [feature]` permanece verde (não se aplica ao bootstrap nem a incremento já arquivado em `sdd/historico/`).
