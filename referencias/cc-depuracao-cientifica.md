# Referência CC — Depuração Científica e Diagnóstico de Causa Raiz

> Fonte: *Code Complete, 2nd Ed.* (Steve McConnell, Cap. 23, p. 535–561) + `cc-debugging` (`code-foundations`).
> Quando carregar: `09-corrigir-bugs` e qualquer retentativa de falha em `06-executar-task`.

## Tese central

A maior parte do tempo de depuração está em **localizar e compreender** o defeito; uma vez compreendido de verdade, o conserto costuma ser óbvio. Cerca de **50% das correções de bugs falham na primeira tentativa** (Yourdon 1986b) porque atacam sintomas por tentativa-e-erro supersticiosa. Toda edição deve testar ou aplicar uma hipótese diagnosticada — **zero adivinhação, zero mudanças aleatórias**.

---

## 1. Método Científico de Depuração em 7 Passos Obrigatórios

```text
1. STABILIZE → 2. LOCATE → 3. HYPOTHESIZE → 4. EXPERIMENT → 5. FIX → 6. TEST → 7. SEARCH
```

### Passo 1: `STABILIZE` (Reproduzir e estabilizar)
- **Pré-condição inegociável antes de editar código de produção**: execute o teste falhando ou crie uma reprodução mínima executável e **capture a saída real observada** antes de editar qualquer arquivo de implementação (`rodar falha → depois editar`, nunca `editar no escuro → depois testar`).
- Reduza ao menor caso reproduzível possível.
- Falhas intermitentes quase sempre vêm de variável/estado não inicializado, condição de corrida/tempo ou recurso compartilhado/expirado — registre entradas, ambiente e ordem exata dos eventos.

### Passo 2: `LOCATE` (Estreitar a região suspeita)
- Use busca binária no fluxo de execução para isolar onde o estado deixa de estar correto.
- Verifique primeiro **código alterado recentemente** e módulos com histórico anterior de defeitos (*defeitos se agrupam*).
- Use também testes negativos (*o que NÃO provoca o bug?*) para cortar caminhos falsos.

### Passo 3: `HYPOTHESIZE` (Formular hipótese falseável)
- Formule uma hipótese específica e verificável — não *"o problema está em `auth`"*, mas *"o contador de tentativas não zera após login válido porque `resetAttempts` opera em cópia por valor"*.
- Liste hipóteses concorrentes a partir dos logs, stack traces e tipos antes de se apegar à primeira ideia.

### Passo 4: `EXPERIMENT` (Tentar refutar antes de consertar)
- Desenhe um experimento (teste unitário focado, log cirúrgico temporário ou asserção) capaz de **refutar** a hipótese sem alterar ainda a lógica de produção.
- Atualize ou descarte a hipótese conforme a evidência observada.

### Passo 5: `FIX` (Corrigir a causa raiz, não o sintoma)
- Leia a **vizinhança completa** do código (toda a rotina/módulo e seus chamadores, não apenas a linha do stack trace).
- Identifique a camada real da causa raiz: **backend, frontend, contrato entre camadas, teste mal escrito ou ambiguidade na especificação (`impacto-contratual/` / `techspec.md`)**. Nunca mascare no consumidor um bug do provedor.
- Faça **uma mudança conceitual por vez**.
- **Separe bugfix de refatoração estrutural** (Cap. 24 — ver `cc-refatoracao-segura.md`): primeiro estabilize o comportamento correto; refatorações amplas ficam isoladas.
- Lembre-se da disciplina de mudanças pequenas: patches de `1–5` linhas têm a maior taxa de erro por excesso de confiança — faça *desk-check* linha a linha.

### Passo 6: `TEST` (Triangulação + Regressão)
- Crie **teste automatizado de regressão** que comprovadamente falhava sem a correção e passa com ela.
- **Triangule**: valide com múltiplos casos (entrada mínima, caso nominal adjacente e fronteira relacionada), não apenas o input literal do bug reportado.
- Rode todos os gates do projeto e remova qualquer instrumentação temporária de debug.

### Passo 7: `SEARCH` (Caçar defeitos irmãos agrupados)
- **Pré-condição inegociável antes de declarar o bug corrigido**: defeitos raramente aparecem sozinhos (*defects cluster*). Execute uma busca explícita (`grep`/varredura) pelo **mesmo padrão de defeito** nos outros métodos do módulo e em módulos irmãos do repositório, registrando o resultado no relatório de bugfix.

---

## 2. Varredura Rápida de Defeitos Comuns (Cap. 23)

Descarte estes clássicos logo no início da investigação:
- [ ] `CD-01`: **Off-by-one** em limites de laço, paginação ou índices (`<` vs `<=`, `len` vs `len - 1`)?
- [ ] `CD-02`: **Desreferência `null`/`nil`/`undefined`** ou valor zero não verificado?
- [ ] `CD-03`: **Variável/acumulador não inicializado** ou não reinicializado entre iterações/requisições?
- [ ] `CD-04`: **Condição de corrida (*race condition*)**, estado mutável compartilhado ou falta de `await`/sincronização?
- [ ] `CD-05`: **Precedência de operadores** enganosa ou **inversão lógica** (`if`/`else` trocados, De Morgan incorreto)?
- [ ] `CD-06`: **Comparação direta `==` em ponto flutuante**, truncamento em divisão inteira ou **overflow/conversão** silenciosa?
- [ ] `CD-07`: **Codificação de strings** (bytes vs caracteres UTF-8, timezone UTC vs local)?
- [ ] `CD-08`: **Vazamento ou uso após fechamento de recurso** (transação, arquivo, lock, cursor, contexto cancelado) em caminho de erro?
- [ ] `CD-09`: Em erros de compilação/sintaxe, olhou **as linhas anteriores** à linha reportada e corrigiu o **primeiro** erro antes de perseguir cascatas espúrias?

---

## 3. Checklist de Qualidade do Bugfix (`09-corrigir-bugs`)

- [ ] `DBG-01`: A falha foi reproduzida e sua saída real observada antes da primeira edição de código (`STABILIZE`)?
- [ ] `DBG-02`: A hipótese vencedora foi confirmada com evidência e as hipóteses rivais descartadas (`LOCATE` / `HYPOTHESIZE` / `EXPERIMENT`)?
- [ ] `DBG-03`: A correção elimina a **causa raiz** na camada/artefato correto, sem gambiarra de caso especial para esconder sintoma (`FIX`)?
- [ ] `DBG-04`: Nenhum refactoring cosmético não relacionado foi misturado ao bugfix?
- [ ] `DBG-05`: Existe teste de regressão dedicado + triangulação com casos vizinhos e suíte completa verde (`TEST`)?
- [ ] `DBG-06`: Foi realizada e documentada a busca no repositório por ocorrências irmãs do mesmo padrão de defeito (`SEARCH`)?
