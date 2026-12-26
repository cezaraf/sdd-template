# Referência CC — Processo de Pseudocódigo (PPP), Layout, Código Autodocumentado e Clareza

> Fonte: *Code Complete, 2nd Ed.* (Steve McConnell, Cap. 9, 31 e 32) + `cc-pseudocode-programming` e `code-clarity-and-docs` (`code-foundations`).
> Quando carregar: `06-executar-task` (rotinas não triviais, algoritmos novos, módulos públicos, documentação) e `07-revisar-implementacao`.

## Tese central

Escreva código **primeiro para leitores humanos** e só em segundo lugar para o compilador. Iterar em intenção (pseudocódigo e comentários de interface antes do corpo) é muito mais barato do que depurar código mal concebido. **Regra da obviedade:** se um revisor diz que seu código não é óbvio, ele não é óbvio — reescreva o design/código em vez de remendá-lo com comentário.

---

## 1. Pseudocode Programming Process (PPP — Cap. 9)

Aplique o PPP antes de codificar qualquer rotina **não trivial**.
*Isentas apenas:* acessor trivial sem lógica, *pass-through* puro sem transformação, *one-liner* com zero decisões/laços cuja assinatura já diz tudo, ou algoritmo já especificado passo a passo na TechSpec. *(Se você está em dúvida se é trivial, não é trivial — desenhe antes.)*

### Passos do PPP
1. **Pré-requisitos e problema**: confirme onde a rotina se encaixa na TechSpec/impacto contratual e **o que ela esconde**.
2. **Contrato**: defina entradas, saídas, invariantes, pré-condições e pós-condições.
3. **Nomeie antes de codificar**: se for difícil dar um nome claro e sem `"e"`, o propósito está nebuloso — refine o design agora.
4. **Planeje os testes antes do corpo**: liste casos normais, fronteiras e entradas sujas (*dirty tests*) que validarão a rotina.
5. **Pesquise reúso**: verifique stdlib, utilitários e padrões existentes no repositório antes de escrever do zero.
6. **Planeje modos de falha**: para cada falha possível, decida como o chamador fica sabendo (erro tipado, `Result`, exceção, estado observável).
7. **Escreva pseudocódigo no nível de intenção**: linguagem natural (sem sintaxe da linguagem-alvo, sem ponteiros/tipos brutos), descrevendo *o que* cada passo faz no domínio.
8. **Compare ao menos uma alternativa** para algoritmos ou estruturas críticas e fique com a mais simples e verificável.
9. **Refine até o código surgir quase automaticamente**: se você trava pensando *"como implemento esta linha?"*, decomponha mais o pseudocódigo (ou extraia sub-rotina aplicando PPP recursivamente).
10. **Traduza em código (`Stub → Implement → Validate`)**: converta o esqueleto em código limpo; remova comentários que o próprio código já tornou óbvios e preserve apenas os comentários que ainda agregam **intenção, porquê, restrição ou contrato**.
11. **Verifique mentalmente todos os caminhos**: esteja apto a explicar **POR QUÊ** o código funciona (feliz, erro, limite) — *"parece funcionar"* não basta.
12. **Compile/analise limpo**: elimine 100% dos erros e warnings do compilador/linter/typechecker.

---

## 2. Fluxo *Comments-First* e Qualidade de Comentários (Cap. 32 + `code-clarity-and-docs`)

### Interface vs Implementação
| Comentário de Interface (declaração pública) | Comentário de Implementação (interno ao corpo) |
| --- | --- |
| Obrigatório em tipos, módulos e funções públicas novas | Opcional — usar apenas onde o código sozinho não expressa o *porquê* |
| Define a abstração, contrato, unidades, erros e pré-condições | Explica racional de algoritmo, invariante sutil, workaround ou referência (RFC/bug) |
| **Jamais** vaza detalhes internos de implementação | Não repete mecanicamente o que a linha seguinte faz |

### O Teste das "Palavras Diferentes"
Se o comentário usa as mesmas palavras do nome da rotina/variável (`// Busca usuário` acima de `buscarUsuario()`), ele tem **valor zero** — reescreva explicando o que não está no nome (`// Busca usuário ativo no cache local com fallback para o banco primário`) ou apague.

---

## 3. Checklists de PPP, Layout e Código Autodocumentado

### 3.1 Checklist PPP (Cap. 9, p. 233–234)
- [ ] `PPP-01`: O problema, o contrato e o modo como cada falha chega ao chamador foram definidos antes de codificar?
- [ ] `PPP-02`: Bibliotecas padrão e módulos existentes do projeto foram verificados para evitar reinventar a roda?
- [ ] `PPP-03`: Para rotinas complexas, o pseudocódigo foi escrito em nível de intenção (independente de sintaxe) e ao menos uma alternativa foi ponderada?
- [ ] `PPP-04`: É possível explicar **por que** a rotina funciona traçando todos os caminhos, e ela compila/passa no linter sem nenhum warning?

### 3.2 Checklist de Layout e Estilo Visual (Cap. 31)
- [ ] `LAY-01`: A formatação ilumina a **estrutura lógica** do código e segue rigorosamente o formatador/padrão oficial do repositório (`gofmt`, `prettier`, `ruff`, etc.)?
- [ ] `LAY-02`: Há **no máximo uma instrução por linha** e **uma declaração de dado por linha**, sem efeitos colaterais escondidos na mesma linha?
- [ ] `LAY-03`: Blocos sequenciais distintos dentro de uma rotina são separados por linhas em branco ("parágrafos lógicos")?
- [ ] `LAY-04`: Argumentos de chamadas longas e expressões complexas são quebrados de forma legível e consistente?
- [ ] `LAY-05`: A relação entre arquivos e classes/módulos é clara e previsível, agrupando rotinas relacionadas?

### 3.3 Checklist de Código Autodocumentado e Sincronia de Docs (Cap. 32)
- [ ] `DOC-01`: Código ardiloso ou obscuro foi **reescrito para ficar simples**, em vez de apenas comentado (*nunca documente código ruim — conserte-o*)?
- [ ] `DOC-02`: Comentários explicam **POR QUÊ** (intenção, decisão, trade-off, armadilha, workaround de bug externo) e passam no **Teste das Palavras Diferentes**?
- [ ] `DOC-03`: Declarações de variáveis/campos não óbvios deixam claros: **unidades** (`ms`, `bytes`, `centavos`), **limites** (inclusivo/exclusivo), **significado de `null`/`nil`**, **ownership/ciclo de vida** e **invariantes**?
- [ ] `DOC-04`: **Zero comentários obsoletos/mentirosos**, zero código morto comentado e zero comentários de fim de linha triviais?
- [ ] `DOC-05`: Uma pessoa (ou agente em sessão limpa) consegue usar a interface pública sem precisar ler a implementação interna (caixa-preta)?
- [ ] `DOC-06`: Documentos afetados pela mudança (`README.md`, `AGENTS.md`/`CLAUDE.md`, `sdd/code-standards.md`, ajuda de CLI/API) permanecem 100% fiéis ao comportamento real implementado (deixando `sdd/contratos/` exclusivamente para o passo `10`)?
