# Referência CC — Otimização de Performance (*Measure-First*), Padrões de Código e *Craftsmanship*

> Fonte: *Code Complete, 2nd Ed.* (Steve McConnell, Cap. 25, 26, 28, 30 e 33–35) + `performance-optimization` e `code-standards` (`code-foundations`).
> Quando carregar: `02-criar-techspec` (requisitos de latência/volume), `05-instalar-rules-skills` (geração/atualização de `sdd/code-standards.md`), `06-executar-task` (tasks com `RNF` de performance) e `07-revisar-implementacao`.

## Parte A — Otimização de Performance *Measure-First* (Cap. 25 e 26)

### Evidências empíricas que proíbem otimização no chute
- **Corretude precede velocidade**: código rápido e errado não tem valor.
- **Regra `< 4% → > 50%`** (Knuth 1971): menos de 4% do código responde por mais de 50% do tempo de execução — otimizar fora do *hot spot* medido desperdiça esforço e degrada legibilidade.
- **`> 50%` das micro-otimizações sem medição têm efeito nulo ou pioram o desempenho** (CC p. 607).
- **Ordem de grandeza de custos (CC p. 591)**: I/O em disco/rede custa `~1.000x a 10.000x` um acesso à memória — tirar I/O e queries `N+1` de dentro de laços vence qualquer truque sintático.

### Árvore de Decisão em 7 Gates (obrigatória antes de *Code Tuning*)

Cada passo é um portão; pular um passo invalida o seguinte:

```text
1. O programa já está correto, completo e com testes verdes?
   NÃO → Corrija primeiro. PARE a otimização.
2. Você MEDIU (profiler/benchmark repetível) e localizou o gargalo real + dimensão (latência, throughput, CPU, memória, I/O)?
   NÃO → Meça e registre o baseline primeiro. Proibido adivinhar.
3. O requisito/SLA foi confirmado (não inventado)?
   NÃO → Confirmar requisito antes de sacrificar simplicidade.
4. Uma mudança arquitetural/de design resolve? (batch de I/O, eliminar N+1, cache, paginação, assincronia)
   SIM → Corrija no design. Remedir e encerrar.
5. Um algoritmo ou estrutura de dados melhor resolve? (ex.: O(n²) → hash map O(n), índice no banco)
   SIM → Troque algoritmo/estrutura. Remedir e encerrar.
6. Configuração de runtime/compilador/query planner resolve?
   SIM → Ajuste configuração. Remedir e encerrar.
7. O código está comprovadamente no < 4% que consome > 50% do tempo?
   NÃO → NÃO faça micro-tuning aqui.
   SIM → Execute o Procedimento de Code Tuning abaixo.
```

### Procedimento Estrito de *Code Tuning* (Cap. 26)
1. Salve a versão funcional e o número de baseline na mesma carga de trabalho.
2. Aplique **exatamente UMA técnica por vez** (múltiplas mudanças impedem saber o que ajudou e o que piorou):
   - *Lógica*: parar de testar assim que souber a resposta (curto-circuito/`break`), ordenar testes pela frequência real, substituir lógica pesada por lookup em tabela, avaliação *lazy*.
   - *Laços*: *unswitching* (tirar `if` invariante de dentro do laço), *jamming/fusion* de laços sobre a mesma faixa, minimizar trabalho/alocações/I/O dentro do laço, laço mais movimentado por dentro, respeitar localidade de memória (row-major).
   - *Dados e expressões*: preferir inteiros a float quando adequado, reduzir dimensões/indireções críticas, cachear/pré-computar cálculos caros repetidos, redução de força algébrica.
3. Remeça na mesma carga com múltiplas execuções para descontar variância.
4. **Regra de retenção**: mantenha a mudança **somente** se houver ganho mensurável significativo que justifique o custo de leitura, **ou** se deixar o código mais simples e ao menos tão rápido. Caso contrário, **reverta imediatamente** (nunca troque manutenibilidade por `< 10%` de ganho irrelevante).

### Checklist de Performance (`PERF`)
- [ ] `PERF-01`: Existe requisito real (`RNF-*`) e medição de baseline (`antes`) identificando o *hot spot* específico antes de qualquer otimização?
- [ ] `PERF-02`: Soluções fundamentais (eliminar I/O em laço / `N+1`, cache, índice, algoritmo/estrutura de dados) foram priorizadas sobre micro-tuning?
- [ ] `PERF-03`: Cada ajuste de *code tuning* foi feito isoladamente, remedido (`depois`) na mesma carga e revertido se não trouxe ganho real?
- [ ] `PERF-04`: Qualquer perda inevitável de legibilidade em *hot path* crítico ficou isolada em rotina bem encapsulada e comentada com o benchmark/motivo?

---

## Parte B — Padrões de Código do Projeto para Agentes (`sdd/code-standards.md`, `code-standards`)

LLMs sem guia concreto regridem para a "média genérica da internet", gerando dialetos diferentes a cada task (violação das regras de consistência dos Cap. 4 e 31). O passo `05-instalar-rules-skills.md` gera e mantém `sdd/code-standards.md` escaneando o código real do repositório.

### Cabeçalho de frescor e regra de atualização
```markdown
<!-- base-commit: <HEAD sha> -->
<!-- atualizado-em: YYYY-MM-DD -->
# Padrões de Código do Projeto
```
- `0` commits desde `base-commit` → **Pular** (atual).
- `1–20` commits → **Atualização incremental** (`git diff <base-commit>..HEAD`, ajustar apenas seções afetadas).
- `21+` commits ou arquivo ausente → **Varredura completa** (amostrando em largura pelo repositório).

### As 9 Seções Contrastivas (meta: `< 300` linhas, puro sinal)
1. **Padrões Proibidos (*DO / DON'T*)**: anti-padrões reais do repo (configs de lint, histórico de bugs, regras de arquitetura) com explicação do *porquê* e alternativa correta.
2. **Exemplos Contrastivos Principais**: 2–3 pares curtos `CERTO` vs `ERRADO` extraídos do próprio código.
3. **Tratamento de Erros**: estratégia concreta do projeto (`Result`, `fmt.Errorf("%w")`, classes de erro, códigos HTTP, logging).
4. **Imports e Direção de Dependência**: quem pode importar quem entre camadas/pacotes.
5. **Padrões de Teste**: runner, helpers, fixtures, convenção de nomes citando `SCN-*` e política de mocks na fronteira.
6. **Convenções de Nomes**: arquivos, tipos, funções, variáveis e constantes específicos do projeto.
7. **Organização de Arquivos**: onde cada novo artefato nasce e regras de co-localização.
8. **Decisões Tecnológicas Não Óbvias**: escolhas e restrições que desviam do default comum da stack.
9. **Arquivos Exemplares (*Gold Standards*)**: caminhos reais do repositório que servem de modelo para novas tasks.

**Regras de qualidade de `sdd/code-standards.md` (`STD`)**:
- [ ] `STD-01`: Toda seção incluída contém ao menos um **snippet real ou ponteiro para arquivo do projeto** (zero prosa genérica como *"use bons nomes"*).
- [ ] `STD-02`: Regra enunciada em 1 frase imperativa separada do exemplo, explicando **por que** o padrão existe.
- [ ] `STD-03`: Omitir seções que não se aplicam ao repositório; manter abaixo de `300` linhas e sem segredos.

---

## Parte C — Temas de *Software Craftsmanship* (Cap. 33–35)

Cinco princípios transversais de McConnell que fecham o livro e orientam todas as etapas do SDD:
1. **Conquiste a complexidade**: divida sistemas em subsistemas independentes, mantenha rotinas curtas e focadas, escreva em termos do domínio do problema e reduza o que um mantenedor precisa carregar na memória de trabalho.
2. **Escolha um processo consciente**: cerimônia leve (`small`) para baixo risco, rigor arquitetural completo (`medium`/`large`) quando o custo de errar é alto.
3. **Escreva programas para pessoas primeiro, computadores segundo**: código é lido dezenas de vezes mais do que é escrito.
4. **Programe *para* a sua linguagem, não limitado *nela***: estabeleça convenções de engenharia (barricadas, tipos, contratos, asserções) mesmo quando a linguagem não as impuser sozinha.
5. **Humildade intelectual e evidência**: desconfie de código "esperto", acolha auditorias e reviews isolados (`04`, `07`, `08`) como aliados contra pontos cegos e decida com base em testes, rastreabilidade e medição.
