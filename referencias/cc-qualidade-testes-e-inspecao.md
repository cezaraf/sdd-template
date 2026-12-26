# Referência CC — Qualidade, Testes de Desenvolvedor, Anomalias de Dados e Inspeção

> Fonte: *Code Complete, 2nd Ed.* (Steve McConnell, Cap. 20, 21 e 22) + `cc-quality-practices`, `build-agent` e `post-gate-agent` (`code-foundations`).
> Quando carregar: `02-criar-techspec`, `03-criar-tasks`, `04-auditar-especificacao`, `06-executar-task`, `07-revisar-implementacao` e `08-executar-qa`.

## Tese central

1. **Nenhuma técnica isolada de detecção de defeitos ultrapassa ~75% de eficácia** (testes unitários sozinhos detectam ~15–50%; inspeção formal com checklist ~45–70%; combinação disciplinada supera ~85–95% — Cap. 20–21). Por isso o SDD combina auditoria prévia (`04`), gates estáticos + testes (`06`), inspeção independente em contexto isolado (`07`) e QA como consumidor (`08`).
2. **Organizações maduras mantêm cerca de 5 *dirty tests* (caminhos de erro, dados ruins, limites) para cada 1 *clean test* (caminho feliz)** (Cap. 22, p. 533). Suítes que testam apenas o *happy path* deixam a maior parte dos bugs em produção.
3. **Qualidade interna sustenta qualidade externa**: baixa legibilidade/testabilidade (interna) impede corrigir defeitos com segurança e degrada confiabilidade/corretude (externa).

---

## 1. Geração Estruturada de Casos de Teste (Cap. 22 — `03`, `06` e `08`)

Ao planejar (`TST-*` no `03`) e implementar (`06`) testes para uma rotina, endpoint ou componente:

1. **Requisitos e Cenários (`SCN-*`)**: ao menos 1 teste automatizado verificando comportamento intencional (`entrada → saída esperada`, nunca espelhando cegamente a implementação) para cada `SCN-*` automatizável — esse é o **piso, nunca o teto**.
2. **Cobertura Estrutural Mínima (Fórmula de McCabe)**:
   $$\text{Mínimo de casos de caminho} = 1 + \text{contagem}(\texttt{if}, \texttt{while}, \texttt{for}, \texttt{and/&&}, \texttt{or/||}, \texttt{case})$$
   *(some `+1` se `switch`/`match` não tiver `default` explícito).*
3. **Testes de Fronteira (*Boundary Testing*)**:
   - **Fronteiras simples**: exatamente **abaixo**, **no limite** e **acima** de cada fronteira numérica, temporal, de tamanho ou paginação (`min - 1`, `min`, `min + 1`, `max - 1`, `max`, `max + 1` — caça *off-by-one*).
   - **Configurações extremas normais**: lista com `0` itens, `1` item e capacidade máxima esperada.
   - **Fronteiras compostas**: combinações de entradas válidas que, somadas/multiplicadas, atingem zero, limite máximo ou overflow.
4. ***Dirty Tests* (alvo ~5:1 contra *clean tests* em código com lógica/entrada)**:
   - **Dados de menos / vazios**: `null`/`nil`, string vazia, só espaços, payload vazio, array `[]`, arquivo de 0 bytes.
   - **Dados demais**: string/payload/lote acima do máximo permitido.
   - **Tipo/formato inválido**: texto onde se espera número, JSON truncado, enum desconhecido, encoding inválido.
   - **Tamanho/faixa errados**: negativos, zero em divisor, datas invertidas, IDs inexistentes ou de outro tenant.
   - **Estado inválido / ordem errada**: recurso não inicializado, chamada duplicada (idempotência), timeout/erro da dependência mockada na fronteira externa, compatibilidade com formato legado/migração.
5. ***Test Anchoring* (Ancoragem de Testes)**:
   - Assim que um teste passa, ele está **ancorado**: o conjunto de testes verdes **só cresce**. Quebra de teste existente é regressão *stop-and-fix*, jamais contornada apagando, pulando (`skip`) ou afrouxando asserção.

---

## 2. Padrões de Anomalia de Fluxo de Dados (Cap. 22, p. 509–510 — `06` e `07`)

Inspecione o ciclo de vida das variáveis locais (`Entered` → `Defined` → `Used` → `Killed` → `Exited`):

| Anomalia | O que acontece | Defeito provável |
| --- | --- | --- |
| **Defined–Defined (`DD`)** | Variável atribuída duas vezes seguidas sem leitura entre elas | Lógica faltando, sobrescrita acidental ou código redundante |
| **Defined–Exited (`DE`)** | Variável local recebe valor e a rotina retorna sem usá-la | Código morto ou cálculo esquecido no retorno/persistência |
| **Defined–Killed (`DK`)** | Variável atribuída e imediatamente invalidada/fechada sem uso | Ordem invertida ou operação perdida |
| **Entered–Killed (`EK`)** | Recurso fechado/liberado sem nunca ter sido inicializado | Erro lógico no caminho de limpeza |
| **Entered–Used (`EU`)** | Variável lida antes de ser definida em algum ramo | Leitura não inicializada / valor lixo / `nil` panic |
| **Killed–Killed (`KK`)** | Recurso liberado/fechado duas vezes | Double-free, panic de close duplo em channel/handle |
| **Killed–Used (`KU`)** | Recurso/variável usado após `close`/`free`/cancelamento | Use-after-free, conexão fechada reutilizada |
| **Used–Defined (`UD`)** | Lida primeiro e atribuída depois no mesmo laço/bloco | Suspeito em variáveis locais (falta inicialização prévia) |

---

## 3. Protocolo de Inspeção Independente e *Anti-Overcorrection* (Cap. 21 + `post-gate-agent` — `07`)

Na preparação da inspeção encontra-se ~90% dos defeitos (Votta 1991). O revisor (`07-revisar-implementacao`) opera como crítico independente:

1. **Passo 0 — *Execute-First***: rode primeiro a suíte completa de testes, typecheck, linter, build e `sdd validate [feature]`. Nenhum requisito/cenário recebe veredito positivo apenas porque *"parece implementado a olho"*.
2. **Rastreamento por Evidência e `TRACE`**: para cada `SCN-*` e comportamento do impacto contratual, localize `arquivo:linha` e trace `entrada → caminho real no código → saída/efeito`.
3. ** Busca pelo Caso que Quebra (*Adversarial Trace*)**: testes verdes provam apenas o que o autor lembrou de testar. Sonde ativamente cinco dimensões de corretude + checklists `cc-*` carregados na task:
   - **Concorrência** (estado compartilhado, race conditions, handlers concorrentes, cancelamento);
   - **Tratamento de Erros** (I/O, rede, parsing, fallbacks que mascaram erro);
   - **Recursos** (vazamento de arquivos, conexões, transações, timers ou locks em caminhos de erro);
   - **Fronteiras** (coleções vazias/cheias, UTF-8, zero/negativos, `nil`/opcionais, *off-by-one*);
   - **Segurança e Isolamento** (inputs não confiáveis, authz/RBAC, tenant isolation, segredos).
4. **Reporte Amplo, Reprove Estreito (*Anti-Overcorrection*)**:
   - **Reprovação (`P0`/`P1`) exige demonstração concreta**: teste falhando, `TRACE` linha a linha que produz resultado errado/violação contratual, `SCN-*` sem evidência de execução (nem `@MANUAL-ONLY` válido), código inalcançável ou violação demonstrada de invariante crítico de segurança/defensivo.
   - **Não reprove por gosto pessoal ou requisito inventado**: preferências estilísticas subjetivas, otimizações sem medição ou bordas hipotéticas fora do contrato que você não conseguiu demonstrar como defeito entram como observação `P2`/`P3`, nunca como bloqueio `P0`/`P1`.

---

## 4. Checklist Rápido de Qualidade e Testes (`03`, `06`, `07`, `08`)

- [ ] `QA-01`: Objetivos de qualidade externa e interna relevantes para o incremento e seus trade-offs foram respeitados?
- [ ] `TC-01`: Todo requisito (`RF`/`RNF`/`BR`) e todo `SCN-*` automatizável tem teste próprio verificando o comportamento esperado (e não apenas *snapshot* acrítico do retorno atual)?
- [ ] `TC-02`: A quantidade de testes unitários cobre ao menos a complexidade estrutural (`1 + decisões`) das rotinas novas/alteradas?
- [ ] `TC-03`: Fronteiras simples (`abaixo`, `no limite`, `acima`) e configurações mínimas/máximas (`0`, `1`, `máx`) foram testadas?
- [ ] `TC-04`: Há cobertura deliberada de *dirty tests* (dados vazios, excessivos, tipo/formato errado, fora de faixa, falha de dependência externa), buscando equilíbrio maduro além do *happy path*?
- [ ] `TC-05`: O código novo/alterado está livre das 8 anomalias de fluxo de dados (`DD`, `DE`, `DK`, `EK`, `EU`, `KK`, `KU`, `UD`) e de código morto/inalcançável?
- [ ] `TC-06`: *Test Anchoring* preservado — nenhum teste existente foi removido, desabilitado ou enfraquecido para forçar suíte verde?
