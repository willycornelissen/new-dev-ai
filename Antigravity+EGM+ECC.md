# Processo de Engenharia Assistido por IA: Antigravity App + EGM + ECC Enxuto

Este guia descreve o fluxo de trabalho v2 integrando os recursos nativos do **Antigravity App**, o **EGM (*Elephant-Goldfish Model*)** instalado globalmente e um **ECC (*Everything Claude Code*) enxuto e modular** por projeto.

---

## 1. Por que a Arquitetura Mudou?

No modelo anterior, cada repositório copiava o pacote completo do ECC (68+ agentes, 125+ skills, 120+ rules e 94 workflows legados) além do plugin EGM dentro de `.agents/`. No **Antigravity App**, isso gerava estouro do orçamento de contexto (*context budget overflow*), ocultando skills úteis e duplicando recursos que o próprio Antigravity já oferece nativamente.

A arquitetura v2 resolve isso com **duas camadas** e **guardrails determinísticos**:

```mermaid
flowchart LR
    subgraph Global["Camada Global (~/.gemini/config/)"]
        EGM["Plugin EGM (Goldfish + /egm-*)"]
        Plugins["Plugins Transversais (chrome-devtools, figma, firebase, stitch)"]
        Native["Comandos Nativos (/plan, /grill-me, /boost, /goal, /browser, /compact, /learn)"]
    end

    subgraph Template["Repositório Template (new-dev-ai)"]
        Stacks["stacks/ (go, ts-react, node-backend, python, rust)"]
        CLI["CLI new-dev-ai --stack"]
    end

    subgraph Project["Workspace do Projeto (.agents/)"]
        Core["ECC Core (6 agentes, 7 skills, 6 rules)"]
        StackSel["Apenas a Stack Selecionada"]
        Hooks["hooks.json + guardrails.py (PreToolUse)"]
        Designs["docs/designs/ (Specs EGM)"]
    end

    Global --> Project
    CLI -->|"executa setup-global.sh"| Global
    CLI -->|"copia Core + --stack"| Project
    Stacks --> CLI
```

---

## 2. Ciclo de Vida Integrado (v2)

```mermaid
flowchart TD
    subgraph F1["Fase I: Ideação & Design Técnico (EGM Global + Antigravity)"]
        Idea["Ideia / Requisito"] --> BS["1. /egm-brainstorm ou /grill-me"]
        BS --> Brief["Premissas Alinhadas (concepts_brief.md)"]
        Brief --> Draft["2. /egm-draft (docs/designs/*.md)"]
        Draft --> Canvas["Revisão Visual (Artifact / plan-canvas)"]
    end

    subgraph F2["Fase II: Estresse Imparcial (Goldfish Swarm)"]
        Canvas --> Review["3. /egm-review (egm-synthesizer ou run_workflow)"]
        Review --> Z["egm-zoom-out (YAGNI & Simplicidade)"]
        Review --> D["egm-design (Escalabilidade & Riscos)"]
        Review --> IR["egm-implementation-readiness (Acionabilidade)"]
        Review --> SC["egm-style & egm-comprehension (Clareza)"]
        Z & D & IR & SC --> Approved["Design Doc Aprovado"]
    end

    subgraph F3["Fase III: Planejamento Nativo & TDD (Antigravity + ECC Enxuto)"]
        Approved --> Plan["4. /plan ou /boost (Dois Modelos: Plan/Execute)"]
        Plan --> TDD["5. Ciclo TDD (tdd-guide / tdd-workflow)"]
        TDD -->|"PreToolUse"| Guard["hooks.json (guardrails.py)"]
        TDD -->|"Erro de build"| Resolve["build-error-resolver / *-build-resolver"]
        Resolve --> TDD
    end

    subgraph F4["Fase IV: Auditoria, UI & Fechamento"]
        TDD --> Audit["6. code-reviewer + security-reviewer + *-reviewer"]
        Audit --> UI["/browser + chrome-devtools-plugin (A11y / Perf)"]
        UI --> Drift["7. /egm-drift-report (Design vs. Código)"]
        Drift --> PR["verification-loop + git-workflow + PR"]
    end
```

---

## 3. Passo a Passo no Antigravity App

### Passo 1: Ideação e Alinhamento (`/egm-brainstorm` + `/grill-me`)
- **Objetivo**: Explorar o problema, descartar falsas premissas e fechar trade-offs antes de escrever código.
- **Como usar**:
  - Acione `/egm-brainstorm <ideia>` para debate crítico (*no glazing*) com o Elefante.
  - Quando surgirem decisões arquiteturais abertas com múltiplos caminhos válidos, use o comando nativo **`/grill-me`** para uma entrevista estruturada rápida até fechar o escopo.
- **Saída**: `concepts_brief.md` (ou decisões registradas na conversa/artifact).

### Passo 2: Redação do Design Doc (`/egm-draft` + `plan-canvas`)
- **Objetivo**: Consolidar arquitetura, contratos de API, esquema de dados, arquivos impactados e estratégia de testes.
- **Como usar**:
  - Execute `/egm-draft` para gerar `docs/designs/<feature>.md`.
  - Para revisar e comentar seções visuais ou planos longos diretamente no navegador local, use a skill **`plan-canvas`** (ou `generative_ui` para diagramas e comparações interativas).
- **Saída**: `docs/designs/<feature>.md`.

### Passo 3: Revisão Imparcial Goldfish (`/egm-review` + `run_workflow` / `/teamwork`)
- **Objetivo**: Auditar o Design Doc com subagentes de contexto limpo (*Goldfish*) que não participaram do brainstorming.
- **Subagentes acionados**: `egm-zoom-out`, `egm-comprehension`, `egm-design`, `egm-codebase-details`, `egm-style`, `egm-structural`, `egm-implementation-readiness`, coordenados pelo `egm-synthesizer`.
- **Aceleração no Antigravity**: Em especificações extensas ou revisões em lote, combine com **`run_workflow`** (fan-out paralelo em Python) ou **`/teamwork`** (board compartilhado).
- **Resolução**: Use `/egm-resolve` para incorporar os achados (Blocker / Major / Nit) até aprovação.

### Passo 4: Planejamento Operacional (`/plan` + `/boost`)
- **O que mudou**: Em vez de depender de comandos e diretórios de planejamento legados do ECC, usamos o **`/plan` nativo do Antigravity App**.
- **Por quê**: O Antigravity opera nativamente em **arquitetura Plan/Execute em dois modelos** — um modelo mais forte planeja e revisa desvios, enquanto um modelo rápido executa os passos em ordem.
- **Quando usar `/boost`**: Em tarefas complexas de engenharia ou refatorações amplas que exigem múltiplas perspectivas e verificação rigorosa.

### Passo 5: Implementação TDD + Guardrails Determinísticos (`tdd-guide` + `hooks.json`)
- **Metodologia**: Ciclo **Red → Green → Refactor** guiado por `tdd-guide` e `tdd-workflow`, mantendo cobertura $\ge 80\%$.
- **Ciclos autônomos longos**: Use **`/goal`** quando quiser que o agente trabalhe até atingir todos os critérios de verificação (testes verdes + build limpo).
- **Cura cirúrgica de build**: Erros de compilação são resolvidos com diff mínimo por `build-error-resolver` (ou o resolver da stack instalada, como `go-build-resolver`, `react-build-resolver`, `rust-build-resolver`).
- **Proteção real via `hooks.json`**: Diferente das antigas regras em texto (`*-hooks.md`), `.agents/hooks.json` executa `.agents/hooks/guardrails.py` em `PreToolUse` para bloquear deterministicamente:
  - `rm -rf` em `/`, `~` ou `$HOME`;
  - `git push --force/-f` em `main` ou `master`;
  - escrita direta ou `git commit` em stage de `.env` / `.env.local` (permitindo `.env.example`, `.env.sample`, `.env.template`);
  - vazamento de segredos conhecidos (chaves privadas, tokens AWS `AKIA...`, GitHub `ghp_`/`github_pat_`, Google `AIza...`, Slack `xox...`).

### Passo 6: Auditoria Técnica, Segurança e UI
- **Código e Segurança**: Acione `code-reviewer`, `security-reviewer`, `silent-failure-hunter` e o revisor da stack do projeto (ex.: `go-reviewer`, `typescript-reviewer`, `react-reviewer`, `python-reviewer`, `rust-reviewer`).
- **Interface, E2E e Acessibilidade**: Em projetos web, aproveite os recursos já disponíveis no Antigravity:
  - **`/browser`** (subagente `browser` nativo) para testar fluxos reais na UI;
  - **`chrome-devtools-plugin`** (`a11y-debugging`, `memory-leak-debugging`) para acessibilidade e perfil de memória;
  - **`figma`** / **`stitch`** para alinhamento com design systems e telas.

### Passo 7: Checagem de Deriva e Entrega (`/egm-drift-report` + `verification-loop` + PR)
- Execute `verification-loop` e `git-workflow` antes de finalizar.
- Execute **`/egm-drift-report docs/designs/<feature>.md`** para validar que o código implementado no Git não desviou dos contratos aprovados no Design Doc.
- Use **`/compact`** ao encerrar fases longas para liberar contexto e **`/learn`** quando descobrir uma convenção que deva persistir no projeto.

---

## 4. Matriz de Responsabilidades (RACI v2)

| Etapa | Responsável Principal | Recursos / Subagentes | Artefato / Resultado |
| :--- | :--- | :--- | :--- |
| **Ideação** | Usuário + Elefante | `/egm-brainstorm`, `/grill-me` | `concepts_brief.md` |
| **Especificação** | Elefante | `/egm-draft`, `plan-canvas` | `docs/designs/*.md` |
| **Auditoria de Spec** | `egm-synthesizer` | Personas Goldfish (`egm-*`), `run_workflow` | Spec aprovada sem lacunas |
| **Planejamento** | Antigravity Planner | `/plan`, `/boost` | Plano executável nativo |
| **Codificação & TDD** | Antigravity Executor | `tdd-guide`, stack `--stack`, `/goal` | Código + testes ($\ge 80\%$) |
| **Guardrails** | `.agents/hooks.json` | `.agents/hooks/guardrails.py` (`PreToolUse`) | Bloqueio determinístico de riscos |
| **Revisão & UI** | `code-reviewer` + `security-reviewer` | `*-reviewer`, `/browser`, `chrome-devtools-plugin` | Código auditado e validado |
| **Paridade & Entrega** | `/egm-drift-report` | `verification-loop`, `git-workflow` | Relatório de deriva + PR |

---

## 5. Regras de Convivência

1. **Separação clara**: O **EGM** (global) governa *o quê* e *por quê*; o **Antigravity App** governa o *planejamento e execução*; o **ECC Enxuto** governa a *disciplina técnica da stack*.
2. **Orçamento de contexto protegido**: Nunca importe todo o catálogo do ECC para `.agents/`. Use apenas o Core + o perfil da stack do projeto (`--stack`) ou classifique sob demanda com `agent-sort`.
3. **Sem workflows legados**: Novos comandos reutilizáveis devem ser criados como **Skills** (`.agents/skills/<nome>/SKILL.md`), nunca como arquivos em `.agents/workflows/`.
