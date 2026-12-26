# Referência CC — Design na Construção, Classes e Rotinas de Alta Qualidade

> Fonte: *Code Complete, 2nd Ed.* (Steve McConnell, Cap. 5, 6 e 7) + `cc-routine-and-class-design` e `cc-foundations` (`code-foundations`).
> Quando carregar: `02-criar-techspec`, `06-executar-task`, `07-revisar-implementacao` e `09-corrigir-bugs`.

## Tese central (Imperativo Técnico Primário)

Gerenciar a complexidade é o imperativo técnico número um da construção de software (Cap. 5). Testes verdes no dia 1 **não** absolvem dívida estrutural: herança que quebra LSP, rotinas com baixa coesão, listas longas de parâmetros e acoplamento oculto cobram juros altos na próxima alteração.

---

## 1. Limiares Empíricos e Vocabulário de Design

| Métrica | Limiar de referência | Fonte / Ação |
| --- | --- | --- |
| **Parâmetros por rotina** | `1–5` ideal · `6–7` aceitável · `8–9` alerta (justificar) · `10+` violação | Miller 1956 / Basili & Perricone (`> 5` eleva taxa de erro) → extrair *parameter object* ou dividir rotina |
| **Profundidade de herança** | `≤ 2` ideal · `3` alerta · `4+` violação · `6+` severo | CC p. 143–148 → preferir **contenção/composição por padrão** |
| **Membros de dados por classe** | `≤ 7` membros de estado | CC Cap. 6 → acima disso, verificar se há duas abstrações misturadas |
| **Fan-out por rotina** | `≤ 7` rotinas chamadas diretamente | Card et al. → menor fan-out correlaciona com menos defeitos |
| **Comprimento de rotina** | Guiado pela coesão funcional; `≤ 100–200` linhas | Basili & Perricone 1984 → acima de `200` linhas exige decomposição |

### Espectro de Coesão (da melhor para a pior)

**Teste rápido:** você consegue descrever o que a rotina faz **sem usar `"e"` nem `"depois"`**? (Card et al. 1986: 50% das rotinas de alta coesão ficaram livres de falhas vs apenas 18% das de baixa coesão.)

| Nível | Tipo | Definição | Veredito |
| --- | --- | --- | --- |
| 1 | **Funcional** | Realiza **uma e apenas uma** operação clara no seu nível de abstração | **ACEITAR (alvo padrão)** |
| 2 | **Sequencial** | Operações em ordem obrigatória compartilhando dados passo a passo | Aceitar com cautela (avaliar extração) |
| 3 | **Comunicacional** | Operações independentes que apenas leem/usam o mesmo dado | Aceitar com cautela (dividir em rotinas chamadas por nível superior) |
| 4 | **Temporal** | Agrupadas por ocorrerem no mesmo instante (ex.: `startup`/`shutdown`) | Aceitar **só** se orquestrar chamadas a *doers*; corrigir se fizer o trabalho direto |
| 5 | **Procedural** | Ordem ditada por fluxo externo (ex.: UI), sem compartilhar dados | **REJEITAR** |
| 6 | **Lógica** | Flag de controle (`mode`/`boolean`) escolhe entre operações distintas | **REJEITAR** (uma rotina por operação) |
| 7 | **Coincidental** | Operações sem relação discernível (`utils` saco de gatos) | **REDESENHAR** |

### Tipos de Acoplamento (do melhor para o pior)

1. **Acoplamento de dados simples (alvo)**: passa apenas os dados primitivos/tipados necessários.
2. **Acoplamento de estrutura/carimbo (*stamp*)**: passa um objeto/struct composto do qual só parte é usada — aceitável com moderação; cuidado para não criar dependência desnecessária do grafo inteiro.
3. **Acoplamento de controle**: um módulo passa flag dizendo ao outro *como* agir internamente — reduzir.
4. **Acoplamento comum/global**: módulos compartilham estado global mutável — minimizar drasticamente.
5. **Acoplamento de conteúdo/interno**: um módulo altera ou lê detalhes internos privados de outro — **eliminar**.

---

## 2. Contenção vs Herança e Teste LSP (Cap. 6)

**Regra padrão: prefira contenção/composição (*has-a*) a herança (*is-a*).** Contenção é fácil de ajustar depois; herança errada contamina toda a árvore de chamadas.

- Compartilha apenas **dados** → contenha um objeto comum.
- Compartilha apenas **assinaturas comportamentais** → implemente uma **interface/protocolo**, sem herança de implementação.
- Compartilha **dados e comportamento** → herde **somente** se passar nos dois testes abaixo simultaneamente:
  1. **Semântico**: *"A é literalmente um B"* faz sentido óbvio no domínio?
  2. **LSP (Substituição de Liskov)**: todo ponto que usa `B` funciona com `A` sem overrides vazios ("override que não faz nada"), sem pré-condições mais fortes, sem novas exceções fora do contrato de `B` e sem campos `protected` expondo estado interno da base.

Se qualquer resposta for **NÃO** (ou profundidade `≥ 3`), use contenção.

---

## 3. Checklists de Design, Classes e Rotinas

### 3.1 Práticas e Metas de Design na Construção (Cap. 5)
- [ ] `DP-01`: Mais de uma alternativa de design/decomposição foi considerada em vez de aceitar o primeiro rascunho impulsivo?
- [ ] `DP-02`: O problema foi olhado tanto *top-down* (fluxo/orquestração) quanto *bottom-up* (blocos concretos reutilizáveis)?
- [ ] `DP-03`: Partes arriscadas ou desconhecidas foram validadas com código mínimo antes de comprometer a estrutura?
- [ ] `DP-04`: O design chegou ao ponto em que a implementação parece óbvia e direta?
- [ ] `DG-01`: O design respeita a estratificação em camadas (domínio, aplicação, persistência, UI/transporte) sem pular camadas?
- [ ] `DG-02`: As classes/módulos foram desenhados para interação mínima entre si (mudanças ficam isoladas, sem *change amplification*)?
- [ ] `DG-03`: O design é enxuto (todas as partes são estritamente necessárias ao escopo atual, zero generalidade especulativa)?
- [ ] `DG-04`: Usa técnicas padrão e compreensíveis da stack, minimizando complexidade acidental e carga na memória de trabalho?

### 3.2 Qualidade de Classes e Módulos (Cap. 6)
- [ ] `CQ-01`: A interface pública da classe/módulo apresenta **um único nível consistente de abstração** (não mistura método de negócio com manipulação de byte/SQL)?
- [ ] `CQ-02`: Fica claro **"o que esta classe/módulo esconde"** (detalhes de representação, cache, formato, I/O)?
- [ ] `CQ-03`: Detalhes de implementação estão encapsulados (sem campos públicos mutáveis nem dados `protected` na classe base)?
- [ ] `CQ-04`: Se houver herança, passa no teste semântico + LSP estrito, sem overrides vazios e com profundidade `< 3`?
- [ ] `CQ-05`: O código evita cadeias de navegação profunda `a.getB().getC().doSomething()` (**Lei de Demeter**)?
- [ ] `CQ-06`: A classe mantém `≤ 7` membros de estado e evita misturar persistência, formatação, regra de negócio e transporte no mesmo tipo (*god class*)?
- [ ] `CQ-07`: Construtores inicializam todos os membros deixando o objeto em invariante válido (preferindo cópia profunda a rasa até medição provar o contrário)?

### 3.3 Rotinas de Alta Qualidade e Passagem de Parâmetros (Cap. 7)
- [ ] `RP-01`: A razão para criar a rotina é sólida (reduzir complexidade, introduzir abstração legível, evitar duplicação, esconder ordem/ponteiro/regra, facilitar portabilidade)?
- [ ] `RP-02`: O nome é um **verbo + objeto forte** para procedimento com efeito (`recalcularSaldoFatura()`) ou **descrição exata do retorno** para função pura (`totalFaturaLiquido()`), evitando verbos vazios (`processData`, `handle`, `doWork`)?
- [ ] `RP-03`: O nome descreve **tudo** que a rotina faz — sem efeitos colaterais ocultos?
- [ ] `RP-04`: A rotina possui **coesão funcional** (separa setup, validação, cálculo puro e efeitos colaterais quando conceitualmente distintos)?
- [ ] `PP-01`: A lista de parâmetros apresenta abstração consistente e segue ordem previsível (`entrada → entrada/saída → saída`), consistente entre rotinas similares?
- [ ] `PP-02`: A rotina tem `≤ 7` parâmetros (contando opcionais/defaults) e **não usa flags booleanas** para alternar modo de operação?
- [ ] `PP-03`: Todos os parâmetros declarados são efetivamente utilizados?
- [ ] `PP-04`: Parâmetros de entrada **não** são sobrescritos como variáveis locais de trabalho?
- [ ] `PP-05`: Pressupostos de interface (unidades, faixas, nulabilidade, pré/pós-condições) estão explícitos nos tipos ou documentados?
- [ ] `PP-06`: Funções retornam valor válido em **todos** os caminhos possíveis e, quando podem falhar, **a falha é distinguível de um retorno vazio/zero/`null` legítimo** (`Result`, tupla `(T, error)`, union discriminada ou exceção de domínio)?
