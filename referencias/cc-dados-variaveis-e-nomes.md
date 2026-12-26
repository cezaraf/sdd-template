# Referência CC — Variáveis, Poder dos Nomes e Tipos de Dados

> Fonte: *Code Complete, 2nd Ed.* (Steve McConnell, Cap. 10, 11, 12 e 13) + regras de dados e tipos (`ciembor/agent-rules-books` e `code-clarity-and-docs`).
> Quando carregar: `06-executar-task`, `07-revisar-implementacao` e `09-corrigir-bugs`.

## Tese central

Representações de dados claras tornam estados inválidos difíceis ou impossíveis de expressar. Variáveis com escopo amplo, tempo de vida longo, nomes vagos, *magic numbers* ou múltiplos papéis multiplicam defeitos silenciosos de estado.

---

## 1. Uso Geral de Variáveis e Escopo (Cap. 10)

- **Minimize *Span* e *Live Time***: mantenha a distância entre referências sucessivas (*span*) e o total de linhas entre a primeira e a última referência (*live time*) o menor possível. Quanto menor a janela de vulnerabilidade, menor a chance de corrupção acidental.
- **Princípio da Proximidade**: declare e inicialize cada variável imediatamente antes do bloco que a utiliza.

### Checklist de Variáveis (Cap. 10)
- [ ] `VAR-01`: Toda variável é inicializada na declaração ou imediatamente antes do primeiro uso?
- [ ] `VAR-02`: Contadores, acumuladores e buffers usados em laços ou rotinas repetidas são **reinicializados** corretamente a cada ciclo?
- [ ] `VAR-03`: Todas as variáveis possuem o **menor escopo possível** (local ao bloco > local à rotina > privado da classe > módulo > nunca global sem necessidade estrita)?
- [ ] `VAR-04`: As referências a uma mesma variável estão agrupadas próximas umas das outras (baixo *live time*)?
- [ ] `VAR-05`: **Cada variável tem um único propósito**? (Proibido reaproveitar `temp`/`result` para dois significados distintos ou embutir valor sentinela mágico dentro de um inteiro de negócio, como `-1` significando "erro" e `-2` "pendente".)
- [ ] `VAR-06`: Todas as variáveis declaradas são efetivamente lidas/utilizadas (zero variáveis mortas e zero warnings do compilador/linter)?
- [ ] `VAR-07`: O momento de *binding* de valores (constante em compilação vs configuração vs runtime) equilibra flexibilidade sem introduzir complexidade oculta?

---

## 2. O Poder dos Nomes de Variáveis (Cap. 11)

Um bom nome exige duas propriedades simultâneas:
1. **Precisão** (*Teste de isolamento*): alguém vendo o nome sem o restante do código adivinha exatamente o que ele representa?
2. **Consistência**: (a) sempre usar este nome para este conceito; (b) nunca usá-lo para outro conceito; (c) instâncias com o mesmo nome se comportam de modo equivalente.

### Regras práticas de nomenclatura
- **Domínio do problema > solução da linguagem**: prefira `contaClienteAtiva` / `activeCustomerAccount` a `recPtr` / `dictData` / `arr2`.
- **Qualificadores computados no final**: coloque `Total`, `Sum`, `Average`, `Max`, `Min`, `Count`, `Index` no **fim** do nome (`receitaTotal` / `revenueTotal`, `latenciaMaxMs`), mantendo a entidade principal na frente e evitando `Num` (ambíguo entre contagem total e índice atual: use `customerCount` para quantidade e `customerIndex` para posição).
- **Booleanos afirmativos e inequívocos**: use nomes cujo estado `true` seja imediatamente óbvio (`isReady`, `hasPendingInvoice`, `canApprove`, `cursorVisible`) — evite nomes neutros (`status`, `flag`, `process`, `blinkStatus`) e negações (`isNotInvalid`, `disableSsl = false`).
- **Índices de laço**: `i`, `j`, `k` só são aceitáveis em laços simples de 1–2 linhas não aninhados; em laços mais longos ou aninhados, use nomes descritivos (`monthIdx`, `payCodeIdx`, `itemIdx`) para impedir *index cross-talk*.

### Checklist de Nomes (Cap. 11)
- [ ] `NOM-01`: O nome descreve completa e precisamente **o quê** a entidade representa no domínio do problema?
- [ ] `NOM-02`: O tamanho do nome evita decifração sem cair em ruído (tipicamente ~`8–20` caracteres para variáveis comuns; mais curto apenas para escopo minúsculo)?
- [ ] `NOM-03`: Todas as variáveis genéricas (`temp`, `tmp`, `data`, `info`, `val`, `obj`, `flag`, `status`, `res`) foram substituídas por nomes com semântica real?
- [ ] `NOM-04`: Qualificadores (`Total`, `Max`, `Min`, `Count`, `Index`) são usados de forma consistente e sem ambiguidade com `Num`?
- [ ] `NOM-05`: Constantes nomeadas descrevem a **abstração/regra** (`MAX_LOGIN_ATTEMPTS`, `SESSION_TIMEOUT_MS`) e nunca o literal (` HUNDRED = 100`, `FIVE = 5`)?
- [ ] `NOM-06`: Tipos enumerados deixam a categoria explícita (ex.: `OrderStatus.Pending` / `Color_Red`)?
- [ ] `NOM-07`: Unidades físicas/temporais/monetárias estão explícitas no nome ou no tipo (`timeoutMs`, `amountCents`, `maxBytes`)?
- [ ] `NOM-08`: As convenções seguem o idioma idiomático da linguagem (`camelCase`, `PascalCase`, `snake_case`) distinguindo tipos, constantes, membros e locais sem prefixos húngaros de tipo primitivo (`strName`)?
- [ ] `NOM-09`: Foram evitados: nomes enganosos, nomes que diferem por 1–2 caracteres, homófonos, numerais arbitrários (`user1`, `user2`), palavras grafadas errado de propósito, abreviações que economizam só 1 letra, abreviações inconsistentes e colisões com palavras/funções padrão da linguagem?

---

## 3. Tipos de Dados Fundamentais e Incomuns (Cap. 12 e 13)

### Checklist de Tipos Fundamentais (Cap. 12)
- [ ] `TIP-01`: **Zero *magic numbers* e *magic strings*** — literais com significado de regra/limite/protocolo viraram constantes nomeadas usadas de forma uniforme?
- [ ] `TIP-02`: Todas as divisões verificam ou impedem estruturalmente **divisão por zero**?
- [ ] `TIP-03`: Conversões de tipo (*casts*/coerções) são explícitas e seguras, evitando comparações implícitas entre tipos mistos?
- [ ] `TIP-04`: **Inteiros**: expressões com divisão inteira truncam intencionalmente (ou convertem antes) e operações aritméticas (somas, multiplicações, contadores, tamanhos em bytes) estão protegidas contra **integer overflow/underflow**?
- [ ] `TIP-05`: **Ponto flutuante**: nunca usa `==` exato (usa tolerância `epsilon`), evita somar/subtrair magnitudes discrepantes e **nunca usa `float` para valores monetários** (usar inteiros em centavos ou `Decimal` exato)?
- [ ] `TIP-06`: **Strings e codificação**: respeita limites de comprimento, codificação UTF-8/runas vs bytes e evita *off-by-one* em fatias/índices?
- [ ] `TIP-07`: **Enums vs Booleanos**: substitui booleanos por tipos enumerados/uniões fechadas sempre que o domínio puder ter mais de 2 estados ou quando o argumento na chamada ficar opaco (`salvar(true, false)` → opções nomeadas/enum), validando valores fora do conjunto fechado?
- [ ] `TIP-08`: **Arrays/Coleções**: todos os acessos estão dentro dos limites (*bounds*), livres de *off-by-one* e com subscritos multidimensionais na ordem correta sem troca acidental de índices?
- [ ] `TIP-09`: **Tipos de domínio**: cria tipos/structs/value objects próprios em vez de *primitive obsession* quando dados podem mudar de representação ou carregam invariantes (ex.: `Email`, `MoneyCents`, `TenantID`)?

### Checklist de Estruturas, Dados Globais e Referências (Cap. 13)
- [ ] `TIP-10`: Grupos de dados que viajam juntos estão empacotados em `struct`/classe/registro coeso em vez de variáveis soltas ou arrays paralelos?
- [ ] `TIP-11`: **Zero estado global mutável desnecessário** e zero dados *pseudoglobais* (objetos "contexto mamute" contendo dezenas de campos desconexos repassados para todas as rotinas)?
- [ ] `TIP-12`: Quando estado compartilhado de módulo é inevitável, o acesso passa por **rotinas de acesso/classe encapsulada** em nível uniforme de abstração (com sincronização explícita se houver concorrência)?
- [ ] `TIP-13`: Ponteiros, referências anuláveis (`nil`/`null`/`Optional`) e handles externos são validados antes da desreferência, isolados em camadas bem definidas e limpos/fechados em ordem segura?
