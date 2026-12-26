# Referência CC — Fluxo de Controle, Condicionais, Laços e Métodos Orientados a Tabelas

> Fonte: *Code Complete, 2nd Ed.* (Steve McConnell, Cap. 14, 15, 16, 17, 18 e 19) + `cc-control-flow-quality` (`code-foundations`).
> Quando carregar: `06-executar-task`, `07-revisar-implementacao` e `09-corrigir-bugs`.

## Tese central

Fluxo de controle confuso é a principal fonte local de defeitos de lógica. O leitor deve enxergar o caminho nominal imediatamente, verificar cada condição sem álgebra booleana mental e ter certeza absoluta de que todo laço ou recursão termina.

---

## 1. Limiares Empíricos de Controle

| Métrica | Limiar | Regra de decisão |
| --- | --- | --- |
| **Profundidade máxima de aninhamento** | `≤ 3` níveis (Yourdon 1986) | `4+` níveis → achatar com *guard clauses*, extração de rotina, predicado nomeado ou tabela |
| **Complexidade ciclomática (McCabe)** | `1–5` ótimo · `6–10` atenção · `11–20` exige justificativa · `20+` refatorar obrigatoriamente | Fórmula: `1 + contagem(if/while/for/&&/||/case)`. Faixa `11–20` só é aceita se for *flat dispatch* exaustivo (`switch`/`match` sem aninhamento interno e cada braço com `≤ 3` linhas) |
| **Cláusula `else`** | Avaliar sempre (50–80% dos `if` precisam tratar o caso complementar, Elshoff 1976) | Se omitida fora de *guard clause*, confirmar que o complemento é genuinamente *no-op* |
| **Limite de entidades mentais** | `5–9` itens simultâneos (Miller 1956) | Quebrar expressões e blocos que obrigam a manter mais estados na cabeça |

---

## 2. Padrões Estruturais Obrigatórios

1. **Guard Clauses na entrada + Caso Nominal no `if` do corpo**:
   - No topo da rotina, valide e saia cedo nos casos inválidos/vazios (`if (!valido) return erro`).
   - Dentro do corpo, coloque o caminho normal no bloco `if` e a exceção/desvio no `else`.
2. **Expressões Booleanas Simplificadas**:
   - Extraia condições compostas para **variáveis booleanas intermediárias** ou **funções booleanas nomeadas** (mesmo que chamadas uma única vez — CC p. 433).
   - Escreva condições de forma **positiva** (`if (isValid)` em vez de `if (!isInvalid)`) e parentetize expressões com operadores mistos.
3. **Ordem da Reta Numérica (*Number-Line Ordering*)**:
   - Dentro da faixa: `MIN <= x && x <= MAX` (variável visivelmente entre os limites).
   - Fora da faixa: `x < MIN || MAX < x` (variável visivelmente fora dos limites).
4. **Comparações Implícitas vs Explícitas**:
   - Booleanos: implícito (`if (isReady)`, nunca `if (isReady == true)`).
   - Números, strings e ponteiros: explícito contra zero/vazio/`nil` (`while (balance != 0)`, `if (ptr != nil)`).
5. **Métodos Orientados a Tabelas (Cap. 18)**:
   - Considere substituir lógica condicional ou herança por uma **tabela/mapa validado** ao escrever o `4º+` ramo classificando o mesmo tipo de entrada, quando regras mudam com frequência ou quando o mesmo mapeamento se repete.
   - Modos de acesso: **direto** (chave indexa direto), **indexado** (espaço esparso → índice compacto → tabela) ou **degrau (*stair-step*)** (faixas de valores ordenadas, ex.: alíquotas/notas, cuidando exatamente das fronteiras `<` vs `<=`).

---

## 3. Checklists de Fluxo de Controle

### 3.1 Código Sequencial (Cap. 14)
- [ ] `SC-01`: Dependências de ordem entre instruções ficam óbvias pela estrutura, nomes e parâmetros (ex.: `inicializarX` → `calcularX(dadosInicializados)`)?
- [ ] `SC-02`: O código lê linearmente de cima para baixo, agrupando linhas relacionadas e extraindo grupos independentes em rotinas próprias?

### 3.2 Condicionais e `switch`/`match` (Cap. 15)
- [ ] `IT-01`: O caminho nominal do código fica evidente e livre de formato "seta" (`if` dentro de `if` dentro de `if`)?
- [ ] `IT-02`: Condições testam corretamente as fronteiras de igualdade (`<` vs `<=`, `>` vs `>=`)?
- [ ] `IT-03`: Cadeias `if-else-if` colocam os casos mais comuns primeiro, cobrem todos os casos e encapsulam testes complexos em chamadas booleanas legíveis?
- [ ] `CS-01`: Em `switch`/`case` ou *pattern matching*, os braços estão ordenados com critério claro (frequência, ordem lógica/alfabética) e cada braço é curto (chamando rotina se necessário)?
- [ ] `CS-02`: O `switch` testa uma variável/discriminador real do domínio (nunca uma flag fabricada artificialmente)?
- [ ] `CS-03`: **A cláusula `default` (ou `else` final) é usada para detectar e reportar/rejeitar valores inesperados**, em vez de um `default` vazio que engole erros silenciosamente?
- [ ] `CS-04`: Em linguagens com *fall-through* implícito (C/C++/Java/JS), todo `case` encerra explicitamente ou documenta o *fall-through* intencional?

### 3.3 Laços (Cap. 16)
- [ ] `LP-01`: A escolha do laço reflete a natureza da iteração (`foreach`/`for range` para coleções; `for` contado quando o total é conhecido; `while` quando depende de condição dinâmica; laço com saída `break` quando evita código duplicado antes e no fim do laço)?
- [ ] `LP-02`: A inicialização fica imediatamente antes do laço e o cabeçalho do `for` contém **apenas** controle de iteração (sem lógica de negócio espremida ali)?
- [ ] `LP-03`: **O laço executa uma e apenas uma função**, cabe em uma tela e limita o aninhamento interno a `≤ 3` níveis (extraindo corpo longo para rotina)?
- [ ] `LP-04`: Se erros por item dentro de um laço em lote são capturados com `continue`, cada falha é **registrada com contexto, contabilizada e o lote aborta/sinaliza se ultrapassar limiar** (nunca descarta itens falhos em silêncio)?
- [ ] `LP-05`: O código dentro do `for` **nunca modifica manualmente a variável de índice**, nunca usa ponto flutuante como índice, não reaproveita o índice após o término do laço e dá nomes significativos aos índices em laços longos/aninhados?
- [ ] `LP-06`: **A condição de parada é óbvia e garantida sob todos os caminhos possíveis** (incluindo *safety counter*/timeout quando houver risco externo de laço infinito)?

### 3.4 Estruturas Incomuns, Tabelas e Controle Moderno (Cap. 17–19)
- [ ] `UC-01`: Múltiplos `return` só são usados quando genuinamente aumentam a legibilidade (*guard clauses*), evitando saídas surpresa escondidas no meio de lógica densa?
- [ ] `UC-02`: Toda recursão possui caso-base garantido, progride em direção a ele a cada chamada, fica confinada a uma única rotina, respeita o limite da pilha (ou usa contador/limite máximo de profundidade) e é mais clara que uma iteração simples?
- [ ] `UC-03`: `goto` é evitado (salvo idioma estrito de limpeza em C medido/justificado, apenas para frente e com no máximo um rótulo usado)?
- [ ] `TD-01`: Tabelas de dados/decisão foram consideradas no lugar de `4+` ramos repetitivos, mantendo a tabela legível, sincronizada com as regras, validada e com cálculo de chave isolado?
- [ ] `CI-01`: Expressões lógicas usam `true`/`false` reais, evitam efeitos colaterais dentro de condições (`if (a = next())`), seguem a ordem da reta numérica e mantêm McCabe `≤ 10` (ou justificam *flat dispatch* `≤ 20`)?
- [ ] `MC-01`: Fluxos assíncronos modernos achatam callbacks com `async/await`, tratam erros/cancelamentos explicitamente e escolhem conscientemente entre execução sequencial, `Promise.all` / fan-out paralelo e `allSettled`?
