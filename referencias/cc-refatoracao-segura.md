# Referência CC — Refatoração Segura, Código Smells e Rigor em Mudanças Pequenas

> Fonte: *Code Complete, 2nd Ed.* (Steve McConnell, Cap. 24, p. 563–586) + `cc-refactoring-guidance` (`code-foundations`).
> Quando carregar: `06-executar-task` (tasks `type: refactor` ou limpeza estrutural) e `09-corrigir-bugs`.

## Tese central

Refatoração é uma **mudança na estrutura interna que preserva 100% do comportamento observável** sobre código que **já está funcionando**. Três evidências empíricas citadas por McConnell governam toda refatoração:

| Evidência empírica | Dado | Consequência prática |
| --- | --- | --- |
| **Taxa de erro em mudanças mínimas** | Pico em patches de **1 a 5 linhas** (Weinberg 1983) | Nunca relaxe testes, *desk-check* ou review porque a mudança "é de uma linha só" |
| **Sucesso na 1ª tentativa** | **< 50%** para qualquer modificação não trivial (Yourdon 1986b) | Retestar após cada micro-passo atômico é obrigatório |
| **Efeito da revisão em 1 linha** | Cai de **55% → 2%** de erro (Freedman & Weinberg 1982) | Mesmo refatorações e fixes minúsculos passam por verificação completa |

---

## 1. As Três Leis da Refatoração no SDD

1. ***Fix First, Then Refactor* (Nunca misture conserto com refatoração)**:
   - Se o código atual tem bug ou teste falhando, alterar o código é **correção de comportamento**, não refatoração.
   - Primeiro estabilize/corrija o comportamento e valide os testes; só depois refatore a estrutura em etapa/passo separado. *"Aproveitei o bugfix para limpar o módulo inteiro"* é um anti-padrão clássico gerador de regressões.
2. **Refatore *em direção a* um padrão existente do projeto**:
   - Antes de reestruturar, pesquise como o repositório já resolve esse desenho (`sdd/code-standards.md` e arquivos exemplares). Consistência vence preferência estética individual.
3. **Decisão Refatorar vs Reescrever**:
   - O código funciona hoje? **NÃO** → corrija antes.
   - A base arquitetural é sã? **NÃO** → escale como decisão arquitetural (`TechSpec`/`ADR`), não disfarce reescrita de refatoração.
   - A mudança tocaria **> 30% do módulo** de uma só vez? **SIM** → evite *big-bang refactoring*; fatie em tasks incrementais no SDD ou proponha redesenho formal.

---

## 2. Catálogo de *Code Smells* de Construção (Cap. 24, p. 564–569)

Sinais objetivos que justificam refatoração (dentro do escopo da task, ou registrados como sugestão/dívida quando fora de escopo):

- **Código duplicado (`CS-01`)**: mesma regra/validação copiada — extrair rotina ou tipo único (DRY sobre conhecimento de negócio).
- **Rotina excessivamente longa (`CS-02`)**: difícil de compreender de ponta a ponta (`> 100–200` linhas) ou misturando fases.
- **Laço longo ou aninhamento profundo (`CS-03`)**: `4+` níveis → *guard clauses* ou extração de rotina.
- **Classe/módulo com baixa coesão (`CS-04`)**: agrupa responsabilidades sem relação ou vira *god object*.
- **Interface com níveis mistos de abstração (`CS-05`)**: métodos públicos de alto nível ao lado de detalhes crus de armazenamento/serialização.
- **Lista longa de parâmetros (`CS-06`)**: `> 7` parâmetros → agrupar dados coesos em *parameter object* / struct de domínio.
- **Cirurgia de escopeta (*Shotgun Surgery*, `CS-07`)**: uma mudança simples exige editar vários lugares em paralelo — centralizar abstração/tabela.
- **Dados primitivos soltos / arrays paralelos (`CS-08`)**: dados que sempre andam juntos sem struct/classe própria.
- **Inveja de dados (*Feature Envy*, `CS-09`)**: rotina manipula mais os dados de outro objeto do que os do próprio módulo.
- **Código obrigatório de *Setup/Takedown* no chamador (`CS-10`)**: obriga todo cliente a chamar `prepare()` antes e `cleanup()` depois — encapsular dentro da interface.
- ***Tramp Data* (`CS-11`)**: parâmetro passado por uma cadeia de 3+ rotinas só para chegar à última — rever fronteira ou dependência.
- **Código especulativo "para o futuro" (`CS-12`)**: parâmetros, hooks, classes abstratas ou flags sem nenhum consumidor real hoje — remover (YAGNI).

---

## 3. Processo Seguro de Refatoração Passo a Passo (Cap. 24, p. 579–581)

- [ ] `REF-01`: **Rede de segurança antes de começar**: estado limpo/recuperável no controle de versão e testes cobrindo a área tocada? *(Se o código legado não tiver testes, escreva **testes de caracterização** do comportamento atual antes de mover uma única linha.)*
- [ ] `REF-02`: **Plano de micro-passos**: as transformações foram listadas antes de executar, mantendo um *parking lot* (anotação fora da task) para ideias fora do escopo da task atual?
- [ ] `REF-03`: **Atômico e um por vez**: cada passo aplica **uma única** transformação estrutural (um rename, um extract, uma inversão de guarda), nunca três técnicas misturadas?
- [ ] `REF-04`: **Reteste imediato e reversão rápida**: compilador/linter estrito + testes rodam após cada passo; se quebrar de forma inesperada, **desfaça o passo imediatamente** e dê um passo menor em vez de mergulhar em longa sessão de debug?
- [ ] `REF-05`: **Preservação contratual**: `sdd/contratos/` e o comportamento externo observável permanecem intactos (nenhum teste precisou mudar suas asserções de negócio)?
- [ ] `REF-06`: **Disciplina de mudança pequena**: mesmo alterações de `1–5` linhas passaram por *desk-check* cuidadoso, suíte de regressão completa e verificação sem atalhos?
