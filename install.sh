#!/usr/bin/env bash
#
# Instalador do SDD Template (https://github.com/cezaraf/sdd-template)
#
# Instala o fluxo SDD como skills/commands em Claude Code, Codex, OpenCode e
# Antigravity, em escopo global ou por projeto, e opcionalmente instala a CLI `sdd`.
#
# Uso:
#   curl -fsSL https://raw.githubusercontent.com/cezaraf/sdd-template/main/install.sh | bash
#   curl -fsSL .../install.sh | bash -s -- --global
#
set -euo pipefail

REPO_EXPLICIT=0
[ -n "${SDD_REPO:-}" ] && REPO_EXPLICIT=1
REPO="${SDD_REPO:-cezaraf/sdd-template}"
REF="main"
REF_EXPLICIT=0
SCOPE=""            # global | project
PROJECT_DIR=""
TOOLS="claude,codex,opencode,antigravity"
INSTALL_CLI=1
UNINSTALL=0
DRY_RUN=0

PROMPTS_OPTIONAL="discovery-requisitos"
PROMPTS_REQUIRED="00-iniciar-incremento-sdd 01-criar-prd 02-criar-techspec 03-criar-tasks \
04-auditar-especificacao 05-instalar-rules-skills 06-executar-task \
07-revisar-implementacao 08-executar-qa 09-corrigir-bugs 10-consolidar-contrato-vivo"
PROMPTS="$PROMPTS_OPTIONAL $PROMPTS_REQUIRED"
ACTIVE_PROMPTS=""

# etapas de verificação: registradas também como AGENTS (contexto isolado —
# auditor/revisor/QA não devem herdar o viés da sessão que implementou)
AGENT_STEPS="04-auditar-especificacao 07-revisar-implementacao 08-executar-qa"

# prefixo dos nomes de skill/command/agent (ex.: /cz-criar-prd)
PREFIX="${SDD_PREFIX:-cz}"

MARKER_BEGIN="<!-- sdd-template:begin -->"
MARKER_END="<!-- sdd-template:end -->"

# ---------------------------------------------------------------- utilitários

info()  { printf '\033[1;34m==>\033[0m %s\n' "$*"; }
ok()    { printf '\033[1;32m ok \033[0m %s\n' "$*"; }
warn()  { printf '\033[1;33mavis\033[0m %s\n' "$*" >&2; }
die()   { printf '\033[1;31merro\033[0m %s\n' "$*" >&2; exit 1; }

run() { # executa ou apenas mostra, conforme --dry-run
  if [ "$DRY_RUN" -eq 1 ]; then
    printf '\033[2m[dry-run]\033[0m %s\n' "$*"
  else
    "$@"
  fi
}

note_done() { # mensagem de sucesso ciente do dry-run
  if [ "$DRY_RUN" -eq 1 ]; then
    printf '\033[2m[dry-run]\033[0m faria: %s\n' "$*"
  else
    ok "$*"
  fi
}

write_file() { # write_file <caminho>  (conteúdo via stdin)
  local path="$1"
  if [ "$DRY_RUN" -eq 1 ]; then
    printf '\033[2m[dry-run]\033[0m escreveria %s\n' "$path"
    cat >/dev/null
  else
    mkdir -p "$(dirname "$path")"
    cat >"$path"
  fi
}

usage() {
  cat <<'EOF'
Instalador do SDD Template — fluxo SDD como skills/commands em
Claude Code, Codex, OpenCode e Antigravity, com instalação da CLI própria `sdd`.

Uso:
  curl -fsSL https://raw.githubusercontent.com/cezaraf/sdd-template/main/install.sh | bash
  curl -fsSL .../install.sh | bash -s -- [flags]

Flags:
  --global                escopo global (home do usuário)
  --project [dir]         escopo por projeto (default: raiz git do diretório atual)
  --tools LISTA           claude,codex,opencode,antigravity (default: os quatro)
  --skip-cli              não instala a CLI `sdd`
  --ref REF               branch ou tag do template (default: main)
  --uninstall             remove todos os artefatos SDD do escopo escolhido (ignora --tools)
  --dry-run               mostra o que seria feito, sem escrever
  -h | --help             esta ajuda

Env: SDD_REPO=usuario/fork sobrepõe o repositório de origem.
EOF
  exit 0
}

step_desc() { # descrição curta de cada etapa (pt-BR, uma linha, sem aspas duplas)
  case "$1" in
    discovery-requisitos)        echo "SDD Discovery (opcional) — Extrair domínios, stakeholders, conflitos e incrementos candidatos de transcrições ou briefings" ;;
    00-iniciar-incremento-sdd)   echo "SDD 00 — Iniciar incremento: triagem, trilha de rigor, brief e incremento.yaml" ;;
    01-criar-prd)                echo "SDD 01 — Criar PRD do incremento a partir do brief" ;;
    02-criar-techspec)           echo "SDD 02 — Criar TechSpec (trilhas medium/large)" ;;
    03-criar-tasks)              echo "SDD 03 — Quebrar em tasks BDD, cenários Gherkin e impactos contratuais" ;;
    04-auditar-especificacao)    echo "SDD 04 — Auditar a especificação; só PRONTO libera implementação" ;;
    05-instalar-rules-skills)    echo "SDD 05 — Governança local do projeto (AGENTS.md, rules, skills)" ;;
    06-executar-task)            echo "SDD 06 — Executar task com escopo controlado, testes e gates" ;;
    07-revisar-implementacao)    echo "SDD 07 — Revisar implementação: bugs, contratos, severidade P0-P3" ;;
    08-executar-qa)              echo "SDD 08 — QA como consumidor do sistema; relatório e bugs" ;;
    09-corrigir-bugs)            echo "SDD 09 — Corrigir bugs e issues de review na causa raiz" ;;
    10-consolidar-contrato-vivo) echo "SDD 10 — Consolidar incremento e atualizar o contrato vivo" ;;
    *)                           echo "Etapa do fluxo SDD" ;;
  esac
}

is_agent_step() { case " $AGENT_STEPS " in *" $1 "*) return 0 ;; *) return 1 ;; esac; }

skill_slug() { # nome de invocação: prefixo + slug curto sem número
  case "$1" in
    discovery-requisitos)        echo "$PREFIX-discovery" ;;
    00-iniciar-incremento-sdd)   echo "$PREFIX-iniciar-incremento" ;;
    01-criar-prd)                echo "$PREFIX-criar-prd" ;;
    02-criar-techspec)           echo "$PREFIX-criar-techspec" ;;
    03-criar-tasks)              echo "$PREFIX-criar-tasks" ;;
    04-auditar-especificacao)    echo "$PREFIX-auditar-especificacao" ;;
    05-instalar-rules-skills)    echo "$PREFIX-instalar-rules-skills" ;;
    06-executar-task)            echo "$PREFIX-executar-task" ;;
    07-revisar-implementacao)    echo "$PREFIX-revisar-implementacao" ;;
    08-executar-qa)              echo "$PREFIX-executar-qa" ;;
    09-corrigir-bugs)            echo "$PREFIX-corrigir-bugs" ;;
    10-consolidar-contrato-vivo) echo "$PREFIX-consolidar-contrato-vivo" ;;
  esac
}

agent_name() { # nome do agent registrado (só letras minúsculas e hífens)
  case "$1" in
    04-auditar-especificacao) echo "$PREFIX-auditor-especificacao" ;;
    07-revisar-implementacao) echo "$PREFIX-revisor-implementacao" ;;
    08-executar-qa)           echo "$PREFIX-qa" ;;
  esac
}

agent_desc() { # quando delegar para o agent (sem aspas duplas no texto)
  case "$1" in
    04-auditar-especificacao) echo "Auditor da especificação SDD (etapa 04): valida PRD, TechSpec, tasks, cenários e impactos contratuais antes da implementação; veredito PRONTO / PRECISA_AJUSTES / BLOQUEADO" ;;
    07-revisar-implementacao) echo "Revisor de implementação SDD (etapa 07): bugs, regressões, violações de contrato, severidade P0-P3; gera review-report e issues" ;;
    08-executar-qa)           echo "QA do fluxo SDD (etapa 08): valida a entrega como consumidor (UI/API/CLI), gera relatório de QA e registra bugs reproduzíveis" ;;
  esac
}

strip_agents_block() { # remove o bloco SDD de um AGENTS.md (valida pares, tolera CRLF, preserva symlink)
  local file="$1" tmp
  [ -f "$file" ] || return 0
  if grep -qF "$MARKER_BEGIN" "$file" || grep -qF "$MARKER_END" "$file"; then
    tmp="$(mktemp)"
    if awk -v b="$MARKER_BEGIN" -v e="$MARKER_END" '
      { l=$0; sub(/\r$/,"",l) }
      l==b { if (skip) exit 1; skip=1; next }
      l==e { if (!skip) exit 1; skip=0; next }
      !skip { print }
      END { if (skip) exit 1 }' "$file" >"$tmp"; then
      if cat "$tmp" >"$file"; then
        rm -f "$tmp"
      else
        rm -f "$tmp"
        warn "não foi possível escrever em $file"
        return 1
      fi
    else
      rm -f "$tmp"
      warn "AGENTS.md tem marcadores SDD malformados ou fora de ordem; bloco SDD não foi tocado"
      return 1
    fi
  fi
}

# ------------------------------------------------------------------ argumentos

while [ $# -gt 0 ]; do
  case "$1" in
    --global)        SCOPE="global" ;;
    --project)
      SCOPE="project"
      if [ $# -gt 1 ] && [ "${2#--}" = "$2" ]; then PROJECT_DIR="$2"; shift; fi ;;
    --tools)         [ $# -gt 1 ] || die "--tools exige valor"; TOOLS="$2"; shift ;;
    --skip-cli|--skip-compozy) INSTALL_CLI=0 ;;
    --ref)           [ $# -gt 1 ] || die "--ref exige valor"; REF="$2"; REF_EXPLICIT=1; shift ;;
    --uninstall)     UNINSTALL=1 ;;
    --dry-run)       DRY_RUN=1 ;;
    -h|--help)       usage ;;
    *)               die "flag desconhecida: $1 (use --help)" ;;
  esac
  shift
done

# valida SDD_PREFIX (Agent Skills / Claude / Codex: a-z, 0-9 e hífen simples, sem iniciar/terminar com hífen)
case "$PREFIX" in
  *[!a-z0-9-]*|-*|*-|*--*|"") die "SDD_PREFIX inválido: '$PREFIX' (use apenas a-z, 0-9 e hífen simples, sem iniciar ou terminar com hífen)" ;;
esac

# valida --tools item a item (normaliza espaços; rejeita valores vazios ou desconhecidos)
TOOLS="$(printf '%s' "$TOOLS" | tr -d '[:space:]')"
[ -n "$TOOLS" ] || die "--tools não pode ser vazio"
tools_valid=0
for t in $(printf '%s' "$TOOLS" | tr ',' ' '); do
  case "$t" in
    claude|codex|opencode|antigravity) tools_valid=$((tools_valid + 1)) ;;
    *) die "ferramenta desconhecida em --tools: $t (válidas: claude, codex, opencode, antigravity)" ;;
  esac
done
[ "$tools_valid" -gt 0 ] || die "--tools deve conter ao menos uma ferramenta válida (claude, codex, opencode, antigravity)"

has_tool() { case ",$TOOLS," in *,"$1",*) return 0 ;; *) return 1 ;; esac; }

# escopo default: projeto se estivermos dentro de um repo git, senão global
if [ -z "$SCOPE" ]; then
  if git rev-parse --show-toplevel >/dev/null 2>&1; then
    SCOPE="project"
  else
    SCOPE="global"
  fi
  info "Escopo não informado; usando: $SCOPE (force com --global ou --project)"
fi

if [ "$SCOPE" = "project" ]; then
  if [ -z "$PROJECT_DIR" ]; then
    PROJECT_DIR="$(git rev-parse --show-toplevel 2>/dev/null || pwd)"
  fi
  PROJECT_DIR="$(cd "$PROJECT_DIR" && pwd)" || die "diretório de projeto inválido"
fi

# ---------------------------------------------------------- caminhos por escopo

if [ "$SCOPE" = "global" ]; then
  CANON_DIR="$HOME/.sdd/prompts"
  CLAUDE_SKILLS="$HOME/.claude/skills"
  CLAUDE_AGENTS="$HOME/.claude/agents"
  CODEX_SKILLS="$HOME/.codex/skills"
  CODEX_AGENTS="$HOME/.codex/agents"
  OPENCODE_CMDS="${XDG_CONFIG_HOME:-$HOME/.config}/opencode/command"
  OPENCODE_AGENTS="${XDG_CONFIG_HOME:-$HOME/.config}/opencode/agent"
  ANTIGRAVITY_SKILLS="$HOME/.gemini/config/skills"
  ANTIGRAVITY_AGENTS="$HOME/.gemini/config/agents"
  CANON_REF="$CANON_DIR"          # caminho absoluto nos adaptadores
else
  CANON_DIR="$PROJECT_DIR/sdd/prompts"
  CLAUDE_SKILLS="$PROJECT_DIR/.claude/skills"
  CLAUDE_AGENTS="$PROJECT_DIR/.claude/agents"
  CODEX_SKILLS="$PROJECT_DIR/.agents/skills"
  CODEX_AGENTS="$PROJECT_DIR/.codex/agents"
  OPENCODE_CMDS="$PROJECT_DIR/.opencode/command"
  OPENCODE_AGENTS="$PROJECT_DIR/.opencode/agent"
  ANTIGRAVITY_SKILLS="$PROJECT_DIR/.agents/skills"
  ANTIGRAVITY_AGENTS="$PROJECT_DIR/.agents/agents"
  CANON_REF="sdd/prompts"         # caminho relativo à raiz do repo
fi

# ------------------------------------------------------------------- uninstall

if [ "$UNINSTALL" -eq 1 ]; then
  info "Removendo artefatos SDD (escopo: $SCOPE)"
  for name in $PROMPTS; do
    slug="$(skill_slug "$name")"
    # remove também os nomes legados sdd-NN-* de versões anteriores
    run rm -rf "$CLAUDE_SKILLS/$slug" "$CODEX_SKILLS/$slug" "$ANTIGRAVITY_SKILLS/$slug" \
               "$CLAUDE_SKILLS/sdd-$name" "$CODEX_SKILLS/sdd-$name" "$ANTIGRAVITY_SKILLS/sdd-$name"
    run rm -f  "$OPENCODE_CMDS/$slug.md" "$OPENCODE_CMDS/sdd-$name.md"
  done
  for name in $AGENT_STEPS; do
    aname="$(agent_name "$name")"
    run rm -f "$CLAUDE_AGENTS/$aname.md" "$CODEX_AGENTS/$aname.toml" \
              "$OPENCODE_AGENTS/$aname.md" "$ANTIGRAVITY_AGENTS/$aname.md"
    for legado in sdd-auditor-especificacao sdd-revisor-implementacao sdd-qa; do
      run rm -f "$CLAUDE_AGENTS/$legado.md" "$CODEX_AGENTS/$legado.toml" \
                "$OPENCODE_AGENTS/$legado.md" "$ANTIGRAVITY_AGENTS/$legado.md"
    done
  done
  run rm -rf "$CANON_DIR"
  if [ "$SCOPE" = "global" ] && [ "$INSTALL_CLI" -eq 1 ] && [ -e "$HOME/.local/bin/sdd" ]; then
    run rm -f "$HOME/.local/bin/sdd"
  fi
  if [ "$DRY_RUN" -eq 0 ]; then
    # limpeza não destrutiva de diretórios que ficaram vazios
    rmdir "$CLAUDE_SKILLS" "$CODEX_SKILLS" "$ANTIGRAVITY_SKILLS" "$OPENCODE_CMDS" \
          "$CLAUDE_AGENTS" "$CODEX_AGENTS" "$OPENCODE_AGENTS" "$ANTIGRAVITY_AGENTS" 2>/dev/null || true
    if [ "$SCOPE" = "global" ]; then
      rmdir "$HOME/.sdd" 2>/dev/null || true
    else
      rmdir "$PROJECT_DIR/sdd/prompts" "$PROJECT_DIR/sdd" 2>/dev/null || true
      strip_agents_block "$PROJECT_DIR/AGENTS.md" || true
      # remove AGENTS.md se tiver ficado vazio e não for symlink (era só o nosso bloco)
      if [ -f "$PROJECT_DIR/AGENTS.md" ] && [ ! -L "$PROJECT_DIR/AGENTS.md" ] && ! grep -q '[^[:space:]]' "$PROJECT_DIR/AGENTS.md"; then
        rm -f "$PROJECT_DIR/AGENTS.md"
      fi
    fi
  fi
  if [ "$SCOPE" = "project" ] && [ -e "$HOME/.local/bin/sdd" ]; then
    info "Nota: ~/.local/bin/sdd foi preservado (compartilhado entre projetos; use --global --uninstall para removê-lo)."
  fi
  note_done "removido (dados do processo preservados: sdd/contexto-projeto.md, sdd/code-standards.md, sdd/discovery, sdd/contratos, sdd/incrementos, sdd/historico)"
  exit 0
fi

# ------------------------------------------------------- obter arquivos-fonte

# Fonte local só quando o script roda de um ARQUIVO dentro de um checkout
# completo do template (nunca quando vem por pipe — evita sequestro via cwd).
SRC_DIR=""
TMP_DIR=""
cleanup() {
  [ -z "${TMP_DIR:-}" ] || rm -rf "$TMP_DIR"
  [ -z "${TMP_BLOCK:-}" ] || rm -f "$TMP_BLOCK"
  [ -z "${TMP_AGENTS:-}" ] || rm -f "$TMP_AGENTS"
}
trap cleanup EXIT

src_is_complete() { # todos os prompts obrigatórios (00-10) + _comum.md presentes?
  local d="$1" name
  [ -f "$d/_comum.md" ] || return 1
  for name in $PROMPTS_REQUIRED; do
    [ -f "$d/$name.md" ] || return 1
  done
}

if [ "$REF_EXPLICIT" -eq 0 ] && [ "$REPO_EXPLICIT" -eq 0 ] \
   && [ -n "${BASH_SOURCE[0]:-}" ] && [ -f "${BASH_SOURCE[0]}" ]; then
  script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
  if src_is_complete "$script_dir"; then
    SRC_DIR="$script_dir"
    info "Usando arquivos locais de $SRC_DIR"
  fi
fi

if [ -z "$SRC_DIR" ]; then
  command -v curl >/dev/null 2>&1 || die "curl é necessário"
  command -v tar  >/dev/null 2>&1 || die "tar é necessário"
  TMP_DIR="$(mktemp -d)"
  info "Baixando template ($REPO@$REF)"
  curl -fsSL "https://codeload.github.com/$REPO/tar.gz/refs/heads/$REF" -o "$TMP_DIR/sdd.tar.gz" \
    || curl -fsSL "https://codeload.github.com/$REPO/tar.gz/refs/tags/$REF" -o "$TMP_DIR/sdd.tar.gz" \
    || die "falha ao baixar $REPO@$REF"
  tar -xzf "$TMP_DIR/sdd.tar.gz" -C "$TMP_DIR"
  SRC_DIR="$(find "$TMP_DIR" -mindepth 1 -maxdepth 1 -type d | head -n1)"
  if [ -n "$SRC_DIR" ] && [ ! -f "$SRC_DIR/go.mod" ] && [ -f "$SRC_DIR/compozy-config.toml.example" ]; then
    die "A ref '$REF' pertence à v1.x (baseada em Compozy). Para instalá-la, execute o instalador da própria tag: curl -fsSL https://raw.githubusercontent.com/$REPO/$REF/install.sh | bash -s -- --ref $REF"
  fi
  [ -n "$SRC_DIR" ] && src_is_complete "$SRC_DIR" || die "tarball inesperado: prompts do template não encontrados"
fi

# recusa refs locais da era v1.x (Compozy) com orientação explícita para o instalador daquela tag
if [ ! -f "$SRC_DIR/go.mod" ] && [ -f "$SRC_DIR/compozy-config.toml.example" ]; then
  die "A ref '$REF' pertence à v1.x (baseada em Compozy). Para instalá-la, execute o instalador da própria tag: curl -fsSL https://raw.githubusercontent.com/$REPO/$REF/install.sh | bash -s -- --ref $REF"
fi

# filtra prompts realmente presentes na fonte (mantém --ref compatível com tags antigas)
INACTIVE_PROMPTS=""
for name in $PROMPTS; do
  if [ -f "$SRC_DIR/$name.md" ]; then
    ACTIVE_PROMPTS="${ACTIVE_PROMPTS:+$ACTIVE_PROMPTS }$name"
  else
    INACTIVE_PROMPTS="${INACTIVE_PROMPTS:+$INACTIVE_PROMPTS }$name"
  fi
done
set -- $ACTIVE_PROMPTS; ACTIVE_COUNT=$#
set -- $AGENT_STEPS; AGENT_COUNT=$#
HAS_CONTEXTO=0
grep -q 'contexto-projeto\.md' "$SRC_DIR/05-instalar-rules-skills.md" 2>/dev/null && HAS_CONTEXTO=1

# --------------------------------------------------- 1. prompts canônicos

info "Instalando prompts canônicos em $CANON_DIR"
run mkdir -p "$CANON_DIR"
for name in $ACTIVE_PROMPTS; do
  run cp "$SRC_DIR/$name.md" "$CANON_DIR/$name.md"
done
# remove prompts/adaptadores órfãos em todas as ferramentas ao fazer downgrade para refs antigas
for name in $INACTIVE_PROMPTS; do
  slug="$(skill_slug "$name")"
  [ -e "$CANON_DIR/$name.md" ] && run rm -f "$CANON_DIR/$name.md"
  [ -e "$CLAUDE_SKILLS/$slug" ] && run rm -rf "$CLAUDE_SKILLS/$slug"
  [ -e "$CODEX_SKILLS/$slug" ] && run rm -rf "$CODEX_SKILLS/$slug"
  [ -e "$ANTIGRAVITY_SKILLS/$slug" ] && run rm -rf "$ANTIGRAVITY_SKILLS/$slug"
  [ -e "$OPENCODE_CMDS/$slug.md" ] && run rm -f "$OPENCODE_CMDS/$slug.md"
done
run cp "$SRC_DIR/_comum.md" "$CANON_DIR/_comum.md"
REF_COUNT=0
if [ -d "$SRC_DIR/referencias" ]; then
  run mkdir -p "$CANON_DIR/referencias"
  if [ -d "$CANON_DIR/referencias" ]; then
    for old_ref in "$CANON_DIR/referencias"/cc-*.md; do
      [ -e "$old_ref" ] || continue
      base_ref="$(basename "$old_ref")"
      [ -f "$SRC_DIR/referencias/$base_ref" ] || run rm -f "$old_ref"
    done
  fi
  for ref_file in "$SRC_DIR/referencias"/*.md; do
    [ -f "$ref_file" ] || continue
    run cp "$ref_file" "$CANON_DIR/referencias/$(basename "$ref_file")"
    REF_COUNT=$((REF_COUNT + 1))
  done
elif [ -d "$CANON_DIR/referencias" ]; then
  # remove referências órfãs ao fazer downgrade para refs anteriores
  run rm -rf "$CANON_DIR/referencias"
fi
if [ -f "$SRC_DIR/docs/guia-para-leigos.md" ]; then
  run mkdir -p "$CANON_DIR/docs"
  run cp "$SRC_DIR/docs/guia-para-leigos.md" "$CANON_DIR/docs/guia-para-leigos.md"
fi
if [ "$REF_COUNT" -gt 0 ]; then
  note_done "prompts canônicos ($ACTIVE_COUNT etapas + _comum.md + $REF_COUNT referências Code Complete)"
else
  note_done "prompts canônicos ($ACTIVE_COUNT etapas + _comum.md)"
fi

# --------------------------------------------------- 2. adaptadores por ferramenta

adapter_body() { # adapter_body <name> [args_text] — corpo comum dos adaptadores
  local name="$1" args_text="${2:-\$ARGUMENTS}" arg_desc="slug do incremento, contexto, caminhos"
  [ "$name" = "discovery-requisitos" ] && arg_desc="tema, transcrição, notas ou caminho do arquivo"
  cat <<EOF
Execute uma etapa do fluxo SDD (Spec-Driven Development).

1. Leia as regras compartilhadas em \`$CANON_REF/_comum.md\`.
2. Leia o prompt canônico em \`$CANON_REF/$name.md\` e siga-o à risca.
3. Considere os argumentos do usuário abaixo ($arg_desc); se nenhum for dado e
   a etapa exigir, pergunte.

Argumentos do usuário: $args_text
EOF
}

agent_body() { # agent_body <passo> — system prompt dos agents (papéis isolados)
  local step="$1"
  cat <<EOF
Você é um papel de verificação do fluxo SDD (Spec-Driven Development) e roda
em contexto isolado, sem herdar o viés da sessão que implementou.

1. Leia as regras compartilhadas em \`$CANON_REF/_comum.md\`.
2. Leia o prompt canônico em \`$CANON_REF/$step.md\` e execute-o à risca.
3. A tarefa recebida deve indicar o incremento (\`[feature]\`) e o escopo; se
   faltar informação essencial, registre a lacuna no resultado em vez de supor.
4. Devolva exatamente os artefatos e relatórios exigidos pelo prompt canônico.
EOF
}

isolated_skill_body() { # isolated_skill_body <name> — skills 04/07/08 para Codex/Antigravity (subagente isolado)
  local name="$1" aname codex_ref
  aname="$(agent_name "$name")"
  codex_ref=".codex/agents/$aname.toml"
  # shellcheck disable=SC2088
  [ "$SCOPE" = "global" ] && codex_ref="~/.codex/agents/$aname.toml"
  cat <<EOF
Execute uma etapa de verificação do fluxo SDD (Spec-Driven Development).

Esta etapa deve rodar em **contexto isolado**, sem herdar o viés da sessão que
especificou ou implementou:
- Delegue ao subagente registrado \`$aname\` (\`invoke_subagent\` no Antigravity;
  subagent \`$aname\` em \`$codex_ref\` no Codex).
- Passe ao subagente **apenas os argumentos literais do usuário e o slug** —
  nenhum resumo, justificativa ou opinião da sessão atual.
- Se subagentes não estiverem disponíveis no ambiente atual, execute esta etapa
  na sessão atual e registre no topo do relatório:
  \`Isolamento: não aplicado ([motivo])\`.

No contexto isolado:
1. Leia as regras compartilhadas em \`$CANON_REF/_comum.md\`.
2. Leia o prompt canônico em \`$CANON_REF/$name.md\` e execute-o à risca.
3. Considere os argumentos do usuário abaixo (slug do incremento, contexto,
   caminhos); se faltar informação essencial, registre a lacuna no resultado em
   vez de supor.
4. Devolva exatamente os artefatos e relatórios exigidos pelo prompt canônico.

Argumentos do usuário: o texto que acompanha a invocação desta skill na mensagem do usuário.
EOF
}

write_standard_skills() { # write_standard_skills <dest_dir> — formato SKILL.md (Codex e Antigravity)
  local dest="$1" name desc slug body
  local args_text="o texto que acompanha a invocação desta skill na mensagem do usuário."
  for name in $ACTIVE_PROMPTS; do
    desc="$(step_desc "$name")"
    slug="$(skill_slug "$name")"
    if is_agent_step "$name"; then
      body="$(isolated_skill_body "$name")"
    else
      body="$(adapter_body "$name" "$args_text")"
    fi
    write_file "$dest/$slug/SKILL.md" <<EOF
---
name: $slug
description: "$desc. Use somente quando o usuário invocar explicitamente esta etapa do fluxo SDD."
---

$body
EOF
  done
}

install_claude() {
  info "Claude Code: skills em $CLAUDE_SKILLS + agents em $CLAUDE_AGENTS"
  local name desc aname extra slug arg_hint
  for name in $ACTIVE_PROMPTS; do
    desc="$(step_desc "$name")"
    slug="$(skill_slug "$name")"
    extra=""
    if is_agent_step "$name"; then
      aname="$(agent_name "$name")"
      # skill delega ao agent registrado, em contexto isolado (fork)
      extra="$(printf 'context: fork\nagent: %s' "$aname")"
      write_file "$CLAUDE_AGENTS/$aname.md" <<EOF
---
name: $aname
description: "$(agent_desc "$name"). Use quando a etapa exigir avaliação em contexto isolado."
---

$(agent_body "$name")
EOF
    fi
    arg_hint="[feature] [contexto]"
    [ "$name" = "discovery-requisitos" ] && arg_hint="[tema] [transcrição ou caminho]"
    write_file "$CLAUDE_SKILLS/$slug/SKILL.md" <<EOF
---
description: "$desc"
argument-hint: "$arg_hint"
disable-model-invocation: true
${extra:+$extra
}---

$(adapter_body "$name")
EOF
  done
  note_done "claude: $ACTIVE_COUNT skills + $AGENT_COUNT agents (04/07/08 rodam isolados via fork; reinicie a sessão na primeira instalação)"
}

install_codex() {
  info "Codex: skills em $CODEX_SKILLS + agents em $CODEX_AGENTS"
  local name aname
  write_standard_skills "$CODEX_SKILLS"
  for name in $AGENT_STEPS; do
    aname="$(agent_name "$name")"
    write_file "$CODEX_AGENTS/$aname.toml" <<EOF
name = "$aname"
description = "$(agent_desc "$name")"
developer_instructions = """
$(agent_body "$name")
"""
EOF
  done
  note_done "codex: $ACTIVE_COUNT skills + $AGENT_COUNT agents (invoque com \$$PREFIX-... ou menu /skills; reinicie o Codex)"
}

install_antigravity() {
  info "Antigravity: skills em $ANTIGRAVITY_SKILLS + agents em $ANTIGRAVITY_AGENTS"
  local name aname extra_tools
  for name in $AGENT_STEPS; do
    aname="$(agent_name "$name")"
    extra_tools=""
    [ "$name" = "08-executar-qa" ] && extra_tools="  - manage_task"
    write_file "$ANTIGRAVITY_AGENTS/$aname.md" <<EOF
---
name: $aname
description: "$(agent_desc "$name")"
tools:
  - read_file
  - write_file
  - edit_file
  - run_command
${extra_tools:+$extra_tools
}  - send_message
subagent: true
mainAgent: false
model: inherit
commandExecutionPolicy: sandbox
---

$(agent_body "$name")
EOF
  done
  if [ "$ANTIGRAVITY_SKILLS" = "$CODEX_SKILLS" ] && has_tool codex; then
    note_done "antigravity: $ACTIVE_COUNT skills (compartilhadas em $ANTIGRAVITY_SKILLS) + $AGENT_COUNT agents em $ANTIGRAVITY_AGENTS"
    return 0
  fi
  write_standard_skills "$ANTIGRAVITY_SKILLS"
  note_done "antigravity: $ACTIVE_COUNT skills + $AGENT_COUNT agents (04/07/08 delegam via invoke_subagent)"
}

install_opencode() {
  info "OpenCode: commands em $OPENCODE_CMDS + agents em $OPENCODE_AGENTS"
  local name desc aname extra slug
  for name in $ACTIVE_PROMPTS; do
    desc="$(step_desc "$name")"
    slug="$(skill_slug "$name")"
    extra=""
    if is_agent_step "$name"; then
      aname="$(agent_name "$name")"
      # command delega ao agent registrado e roda como subtask (contexto isolado)
      extra="$(printf 'agent: %s\nsubtask: true' "$aname")"
      write_file "$OPENCODE_AGENTS/$aname.md" <<EOF
---
description: "$(agent_desc "$name")"
mode: subagent
---

$(agent_body "$name")
EOF
    fi
    write_file "$OPENCODE_CMDS/$slug.md" <<EOF
---
description: "$desc"
${extra:+$extra
}---

$(adapter_body "$name")
EOF
  done
  note_done "opencode: $ACTIVE_COUNT commands + $AGENT_COUNT agents (04/07/08 rodam como subtask do agent; @$PREFIX-... também funciona)"
}

has_tool claude      && install_claude
has_tool codex       && install_codex
has_tool opencode    && install_opencode
has_tool antigravity && install_antigravity

# --------------------------------------------------- 3. scaffold do projeto

if [ "$SCOPE" = "project" ]; then
  info "Estrutura SDD do projeto em $PROJECT_DIR"
  run mkdir -p "$PROJECT_DIR/sdd/contratos" "$PROJECT_DIR/sdd/incrementos" \
               "$PROJECT_DIR/sdd/historico"
  if [ ! -f "$PROJECT_DIR/sdd/config.toml" ]; then
    if [ -f "$SRC_DIR/sdd-config.toml.example" ]; then
      run cp "$SRC_DIR/sdd-config.toml.example" "$PROJECT_DIR/sdd/config.toml"
      note_done "sdd/config.toml criado a partir do exemplo"
    fi
  fi

  # garante que .sdd-logs/ não seja versionado no git (logs podem conter saída sensível)
  gitignore_file="$PROJECT_DIR/.gitignore"
  if [ "$DRY_RUN" -eq 1 ]; then
    printf '\033[2m[dry-run]\033[0m garantiria .sdd-logs/ em %s\n' "$gitignore_file"
  elif [ ! -f "$gitignore_file" ] || ! grep -qxF '.sdd-logs/' "$gitignore_file"; then
    {
      if [ -f "$gitignore_file" ] && [ -s "$gitignore_file" ]; then
        tail -c1 "$gitignore_file" | grep -q '^$' || echo
      fi
      echo '.sdd-logs/'
    } >>"$gitignore_file"
    ok ".sdd-logs/ registrado no .gitignore"
  fi

  # bloco idempotente no AGENTS.md da raiz
  agents_file="$PROJECT_DIR/AGENTS.md"
  if [ "$DRY_RUN" -eq 1 ]; then
    printf '\033[2m[dry-run]\033[0m atualizaria bloco SDD em %s\n' "$agents_file"
  else
    TMP_BLOCK="$(mktemp)"
    contexto_line=""
    [ "$HAS_CONTEXTO" -eq 1 ] && contexto_line="- Contexto de domínio e restrições do projeto (quando existir): \`sdd/contexto-projeto.md\`."
    standards_line=""
    grep -q 'code-standards\.md' "$SRC_DIR/05-instalar-rules-skills.md" 2>/dev/null && standards_line="- Padrões concretos de código do projeto (quando existir): \`sdd/code-standards.md\`."
    refs_line=""
    [ "$REF_COUNT" -gt 0 ] && refs_line="- Checklists *Code Complete* sob demanda: \`sdd/prompts/referencias/cc-*.md\`."
    discovery_line=""
    [ -f "$SRC_DIR/discovery-requisitos.md" ] && discovery_line="- Discovery opcional (transcrições/briefings extensos): \`sdd/prompts/discovery-requisitos.md\` (\`$PREFIX-discovery\`)."
    cat >"$TMP_BLOCK" <<EOF
$MARKER_BEGIN
Este projeto usa o fluxo SDD (Spec-Driven Development).

- Regras compartilhadas: \`sdd/prompts/_comum.md\` (leitura obrigatória).
${refs_line:+$refs_line
}${contexto_line:+$contexto_line
}${standards_line:+$standards_line
}${discovery_line:+$discovery_line
}- Etapas do fluxo: \`sdd/prompts/00-*.md\` … \`10-*.md\`, instaladas como
  skills/commands \`$PREFIX-*\` nas ferramentas selecionadas (\`$TOOLS\`).
- Verdade do comportamento do sistema: \`sdd/contratos/\` (contratos vivos).
- Não altere \`sdd/contratos/\` fora do fechamento (etapa 10).
$MARKER_END
EOF
    if strip_agents_block "$agents_file"; then
      if [ -f "$agents_file" ] && grep -q '[^[:space:]]' "$agents_file"; then
        TMP_AGENTS="$(mktemp)"
        {
          awk '
            { lines[NR]=$0 }
            /[^[:space:]]/ { last=NR }
            END { for (i=1; i<=last; i++) print lines[i] }' "$agents_file"
          echo
          cat "$TMP_BLOCK"
        } >"$TMP_AGENTS"
        if cat "$TMP_AGENTS" >"$agents_file"; then
          rm -f "$TMP_AGENTS"; TMP_AGENTS=""
          ok "AGENTS.md com bloco SDD (idempotente)"
        else
          rm -f "$TMP_AGENTS"; TMP_AGENTS=""
          warn "não foi possível escrever o bloco SDD em $agents_file"
        fi
      else
        if cat "$TMP_BLOCK" >"$agents_file"; then
          ok "AGENTS.md com bloco SDD (idempotente)"
        else
          warn "não foi possível escrever o bloco SDD em $agents_file"
        fi
      fi
    else
      warn "bloco SDD não foi escrito no AGENTS.md (marcadores corrompidos); corrija manualmente"
    fi
    rm -f "$TMP_BLOCK"; TMP_BLOCK=""
  fi
fi

# --------------------------------------------------- 4. CLI sdd (Go + Bubble Tea)

install_sdd_cli() {
  local bindir="$HOME/.local/bin"
  local target="$bindir/sdd"
  local build_ver="$REF"
  if [ -d "$SRC_DIR/.git" ]; then
    build_ver="$(git -C "$SRC_DIR" describe --tags --always --dirty 2>/dev/null || echo "$REF")"
  fi

  info "Instalando CLI sdd em $target"

  # 1. Se a fonte contém go.mod e Go está disponível, tenta compilar direto; em falha, cai no download da release
  if [ -f "$SRC_DIR/go.mod" ] && [ -f "$SRC_DIR/cmd/sdd/main.go" ] && command -v go >/dev/null 2>&1; then
    if [ "$DRY_RUN" -eq 1 ]; then
      printf '\033[2m[dry-run]\033[0m compilaria %s a partir de %s (%s)\n' "$target" "$SRC_DIR" "$build_ver"
      return 0
    fi
    mkdir -p "$bindir"
    if ( cd "$SRC_DIR" && go build -trimpath -ldflags "-s -w -X main.version=$build_ver" -o "$target" ./cmd/sdd ) && [ -x "$target" ]; then
      case ":$PATH:" in
        *":$bindir:"*) : ;;
        *) warn "adicione $bindir ao PATH para usar o comando sdd" ;;
      esac
      ok "sdd compilado e instalado em $target ($("$target" version 2>/dev/null || echo "$build_ver"))"
      return 0
    fi
    warn "go build falhou; tentando baixar binário pré-compilado da release..."
  fi

  # 2. Fallback sem Go (ou falha no build): baixa binário de release do GitHub com checksum obrigatório
  local os arch ver base asset dl bin
  case "$(uname -s)" in
    Linux)  os=linux ;;
    Darwin) os=darwin ;;
    *) warn "SO não suportado para binário pré-compilado; instale Go e compile ./cmd/sdd"; return 1 ;;
  esac
  case "$(uname -m)" in
    x86_64|amd64)  arch=amd64 ;;
    aarch64|arm64) arch=arm64 ;;
    *) warn "arquitetura não suportada para binário pré-compilado"; return 1 ;;
  esac
  if [ "$DRY_RUN" -eq 1 ]; then
    printf '\033[2m[dry-run]\033[0m baixaria release de sdd (%s_%s) de %s com verificação de checksum\n' "$os" "$arch" "$REPO"
    return 0
  fi

  command -v curl >/dev/null 2>&1 || { warn "curl necessário para baixar binário sdd"; return 1; }
  command -v tar  >/dev/null 2>&1 || { warn "tar necessário para extrair binário sdd"; return 1; }

  ver=""
  if [ "$REF_EXPLICIT" -eq 1 ]; then
    case "$REF" in
      v[0-9]*.*|[0-9]*.*.*) ver="$REF" ;;
      *) warn "ref '$REF' não é uma tag semver; usando a última release publicada de $REPO para o binário sdd" ;;
    esac
  fi
  if [ -z "$ver" ]; then
    ver="$(curl -fsSL "https://api.github.com/repos/$REPO/releases/latest" 2>/dev/null \
          | grep -o '"tag_name": *"[^"]*"' | head -n1 | sed 's/.*"\([^"]*\)".*/\1/')" || ver=""
  fi
  [ -n "$ver" ] || { warn "nenhuma release pré-compilada encontrada em $REPO; instale Go para compilar sdd"; return 1; }

  base="https://github.com/$REPO/releases/download/$ver"
  asset="sdd_${ver#v}_${os}_${arch}.tar.gz"
  dl="$(mktemp -d)"
  curl -fsSL "$base/$asset" -o "$dl/$asset" || { warn "falha ao baixar $asset ($base/$asset)"; rm -rf "$dl"; return 1; }
  curl -fsSL "$base/checksums.txt" -o "$dl/checksums.txt" \
    || { warn "checksums.txt indisponível em $base — abortando instalação do binário por segurança"; rm -rf "$dl"; return 1; }
  if command -v sha256sum >/dev/null 2>&1; then
    ( cd "$dl" && grep " $asset\$" checksums.txt | sha256sum -c - ) \
      || { warn "checksum inválido para $asset — abortando"; rm -rf "$dl"; return 1; }
  elif command -v shasum >/dev/null 2>&1; then
    ( cd "$dl" && grep " $asset\$" checksums.txt | shasum -a 256 -c - ) \
      || { warn "checksum inválido para $asset — abortando"; rm -rf "$dl"; return 1; }
  else
    warn "sha256sum/shasum indisponível — abortando por segurança"
    rm -rf "$dl"; return 1
  fi
  tar -xzf "$dl/$asset" -C "$dl" || { warn "falha ao extrair $asset"; rm -rf "$dl"; return 1; }
  bin="$(find "$dl" -maxdepth 2 -type f -name sdd | head -n1)"
  [ -n "$bin" ] || { warn "binário sdd não encontrado no asset"; rm -rf "$dl"; return 1; }
  mkdir -p "$bindir"
  install -m 0755 "$bin" "$target" || { warn "falha ao instalar em $bindir"; rm -rf "$dl"; return 1; }
  rm -rf "$dl"
  case ":$PATH:" in
    *":$bindir:"*) : ;;
    *) warn "adicione $bindir ao PATH para usar o comando sdd" ;;
  esac
  ok "sdd instalado em $target ($("$target" version 2>/dev/null || echo "$ver"))"
}

if [ "$INSTALL_CLI" -eq 1 ]; then
  install_sdd_cli || warn "CLI sdd não foi instalada; instale Go e compile ./cmd/sdd ou baixe uma release v2+ para habilitar 'sdd validate' e 'sdd run'."
fi

# --------------------------------------------------- resumo

echo
info "Instalação concluída (escopo: $SCOPE)"
echo "  prompts canônicos : $CANON_DIR"
has_tool claude      && echo "  claude code       : $CLAUDE_SKILLS/$PREFIX-* + agents $CLAUDE_AGENTS/$PREFIX-*"
has_tool codex       && echo "  codex             : $CODEX_SKILLS/$PREFIX-* + agents $CODEX_AGENTS/$PREFIX-*.toml (reinicie o Codex)"
has_tool opencode    && echo "  opencode          : $OPENCODE_CMDS/$PREFIX-*.md + agents $OPENCODE_AGENTS/$PREFIX-*.md"
has_tool antigravity && echo "  antigravity       : $ANTIGRAVITY_SKILLS/$PREFIX-* + agents $ANTIGRAVITY_AGENTS/$PREFIX-*.md"
echo "  agents isolados   : $PREFIX-auditor-especificacao, $PREFIX-revisor-implementacao, $PREFIX-qa"
if [ "$SCOPE" = "project" ]; then
  echo "  projeto           : sdd/{config.toml,contratos,incrementos,historico}"
  if [ "$HAS_CONTEXTO" -eq 1 ] && [ -f "$SRC_DIR/discovery-requisitos.md" ]; then
    echo "  sob demanda       : sdd/{contexto-projeto.md,code-standards.md} ($PREFIX-instalar-rules-skills) e sdd/discovery/ ($PREFIX-discovery)"
  elif [ "$HAS_CONTEXTO" -eq 1 ]; then
    echo "  sob demanda       : sdd/{contexto-projeto.md,code-standards.md} ($PREFIX-instalar-rules-skills)"
  elif [ -f "$SRC_DIR/discovery-requisitos.md" ]; then
    echo "  sob demanda       : sdd/discovery/ ($PREFIX-discovery)"
  fi
fi
echo
first_hint=""
has_tool claude   && first_hint="/$PREFIX-iniciar-incremento (Claude Code)"
if has_tool opencode; then
  [ -n "$first_hint" ] && first_hint="$first_hint, "
  first_hint="${first_hint}/$PREFIX-iniciar-incremento (OpenCode)"
fi
if has_tool codex; then
  [ -n "$first_hint" ] && first_hint="$first_hint, "
  first_hint="${first_hint}\$$PREFIX-iniciar-incremento (Codex)"
fi
if has_tool antigravity; then
  [ -n "$first_hint" ] && first_hint="$first_hint, "
  first_hint="${first_hint}/$PREFIX-iniciar-incremento (Antigravity)"
fi
echo "Comece com: $first_hint"
echo "Novo no SDD? Leia $CANON_DIR/docs/guia-para-leigos.md"
