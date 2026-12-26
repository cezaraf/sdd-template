# Referência CC — Programação Defensiva, Barricadas, Asserções e Tratamento de Erros

> Fonte: *Code Complete, 2nd Ed.* (Steve McConnell, Cap. 8) + `cc-defensive-programming` (`code-foundations`).
> Quando carregar: `02-criar-techspec`, `04-auditar-especificacao`, `06-executar-task`, `07-revisar-implementacao`, `08-executar-qa` e `09-corrigir-bugs` (obrigatória em toda task com `security_sensitive: true` ou entrada externa).

## Tese central

Código defensivo impede que falhas pequenas se propaguem até corromper dados persistidos ou virar falhas misteriosas longe da origem ("lixo entra, nada corrompido sai — falha diagnosticável sai").

### Os 4 Invariantes Inegociáveis
1. **Zero código executável com efeito colateral dentro de `assert`**: asserções podem ser desativadas em produção; se a ação real estiver dentro do `assert(...)`, ela desaparece em produção.
2. **Zero blocos `catch` vazios e zero `catch-log-continue` silencioso**: capturar erro, opcionalmente logar e prosseguir devolvendo sucesso aparente esconde bugs graves e corrompe fluxos seguintes.
3. **Toda entrada externa é validada na fronteira**: dados de usuário, HTTP/RPC/CLI, arquivos, variáveis de ambiente, filas, banco de dados e **até APIs internas de outros serviços do próprio time** são entradas externas não confiáveis.
4. **Asserções apenas para bugs do programador; tratamento de erro para condições possíveis em runtime**: nunca use `assert` para validar input externo ou falha de rede/disco.

---

## 1. Arquitetura de Barricadas e *Defense-in-Depth*

1. **Defina a Barricada**: coloque a validação e sanitização na camada externa (handlers HTTP/CLI, consumidores de fila, adaptadores de API/arquivo, métodos públicos da fachada/classe).
2. **Fora / Na Barricada → Tratamento de Erro**: rejeite entradas malformadas com erros explícitos de validação/domínio (usando *allowlists*, nunca *denylists* frágeis).
3. **Dentro da Barricada → Asserções e Invariantes**: rotinas privadas/internas assumem dados já saneados pela barricada e verificam invariantes do programador com asserções/contratos leves.
4. **Exceção obrigatória (*Defense-in-Depth* para Segurança)**: caminhos críticos de segurança (**autenticação, autorização/RBAC, isolamento multi-tenant, criptografia, billing, PII/LGPD e execução de comandos**) **nunca** confiam cegamente na barricada anterior — validam novamente perto do recurso protegido.

---

## 2. Matriz Asserção vs Tratamento de Erro e Corretude vs Robustez

| Condição | Asserção / Invariante | Tratamento de Erro |
| --- | --- | --- |
| Condição impossível se o código estiver correto (bug interno) | **Sim** | Não |
| Falha esperada em runtime (rede, I/O, input inválido, timeout, regra de negócio) | Não | **Sim** |
| Fronteira interna cruzando rede, processo ou armazenamento | **Sim** (invariantes pós-parse) | **Sim** (validação completa) |
| Caminho crítico de segurança (`auth`, `crypto`, `PII`, `RBAC`) | **Sim** | **Sim** (*defense-in-depth*) |

### Decisão Arquitetural: Corretude vs Robustez (definir na TechSpec `02`)
- **Corretude** (*nunca devolver resultado impreciso; preferir abortar/rejeitar a retornar dado errado*): obrigatório em finanças, billing, permissões, integridade de contratos, saúde e pipelines de dados.
- **Robustez** (*continuar operando com degradação graciosa mesmo sob falha parcial*): adequado para UI não crítica, previews, telemetria secundária e caches descartáveis.
- É proibido deixar cada rotina decidir *ad hoc* entre corretude e robustez.

---

## 3. Checklists de Programação Defensiva, Exceções e Segurança

### 3.1 Geral e Barricadas (Cap. 8, p. 211)
- [ ] `GC-01`: Toda rotina na fronteira protege-se contra dados de entrada inválidos (tipo, faixa, tamanho, formato, nulabilidade, encoding)?
- [ ] `GC-02`: Asserções/checagens de invariantes documentam pré-condições e pós-condições importantes sem conter código com efeito colateral?
- [ ] `GC-03`: Asserções são usadas exclusivamente para condições que jamais deveriam ocorrer (bugs), e nunca para erros operacionais esperados?
- [ ] `GH-01`: O projeto/TechSpec define um conjunto padronizado de técnicas de erro e explicita se o fluxo prioriza **corretude** ou **robustez**?
- [ ] `GH-02`: Barricadas claras contêm o dano de entradas ruins na borda, evitando espalhar validações redundantes caóticas pelo núcleo?
- [ ] `GS-01`: Em desenvolvimento/teste, aplica-se **programação ofensiva** (falhas ruidosas, warnings estritos, `default` estridente) para expor defeitos cedo, sem vazar detalhes sensíveis em produção?

### 3.2 Exceções, `Result` e Propagação de Erros (Cap. 8, p. 211–212)
- [ ] `EC-01`: Todos os erros/exceções são lançados ou retornados **no nível de abstração da interface** (ex.: `PedidoNaoEncontrado` em vez de `sql.ErrNoRows` cru vazando para a camada de UI)?
- [ ] `EC-02`: Cada erro preserva contexto diagnóstico suficiente (operação, identificador seguro, causa encadeada/`wrap`) sem engolir a causa original?
- [ ] `EC-03`: O código está livre de blocos `catch` vazios (ou, no raro caso legítimo, documenta explicitamente por que ignorar é seguro)?
- [ ] `EC-04`: O código está livre de `catch-log-continue` que oculta a falha do chamador?
- [ ] `EC-05`: **Todo fallback de erro (`catch { return null }`, `|| default`, `?? []`) permite ao chamador distinguir `"nenhum resultado encontrado"` de `"a operação falhou"`**?
- [ ] `EH-01`: Exceções nunca são usadas como fluxo de controle normal nem lançadas de forma insegura em construtores/destrutores/finalizadores?
- [ ] `SA-01`: Em código assíncrono/concorrente, nenhuma Promise/goroutine/task perde rejeições ou panics sem captura, timeouts/cancelamentos (`context`) são propagados, recursos (`defer`/`finally`/`using`) são liberados em **todos** os caminhos de erro e componentes de UI críticos possuem *error boundaries*?

### 3.3 Segurança Defensiva na Construção (Cap. 8 + Ameaças Modernas)
- [ ] `SO-01`: Validações usam **allowlists** e protegem contra SQL/NoSQL injection (queries parametrizadas), XSS/HTML injection, estouro de buffer e **integer overflow**?
- [ ] `SO-02`: Todos os códigos/valores de erro retornados por chamadas externas, I/O ou permissões são verificados (zero retorno de erro ignorado com `_` sem justificativa)?
- [ ] `SO-03`: Mensagens de erro devolvidas a clientes externos são úteis ao usuário mas **não vazam** stack traces, queries, segredos, caminhos internos ou topologia da infraestrutura?
- [ ] `SM-01`: Operações com caminhos de arquivo validam contra **Path Traversal** (normalização canônica + verificação de prefixo dentro do diretório permitido, nunca apenas filtrar `../`)?
- [ ] `SM-02`: Chamadas a URLs fornecidas direta ou indiretamente por entrada externa protegem contra **SSRF** (esquema, host allowlist, bloqueio de IPs privados/metadata)?
- [ ] `SM-03`: Execuções de subprocessos/CLI passam argumentos separados (array de args, sem shell interpolation) prevenindo **Command Injection**?
- [ ] `SM-04`: Parsing/desserialização de dados não confiáveis (JSON, YAML, XML/XXE, binários) impõe limites de tamanho/profundidade e tipos estritos?
- [ ] `SM-05`: Endpoints públicos ou sensíveis contam com autenticação/autorização verificada no servidor, isolamento por tenant/papel e proteção contra abuso/rate limit conforme a TechSpec?
