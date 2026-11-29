# Especificação: new-dev-ai

## 1. Objetivo & Contexto
* **O que faz**: Aplicação CLI em Go que gera um scaffold enxuto para projetos desenvolvidos com **Antigravity App**, **EGM global** e **ECC modular**. Clona o repositório template (`https://github.com/willycornelissen/new-dev-ai`), executa `scripts/setup-global.sh` (a menos que `--skip-global-setup` seja passado) para garantir que os plugins e skills globais estejam instalados em `~/.gemini/config/`, aplica opcionalmente perfis de stack (`--stack`) de `stacks/<perfil>/` dentro de `.agents/`, remove artefatos exclusivos do template (`app/`, `stacks/`, `global/`, `scripts/`, `quickstart.md`, `Antigravity+EGM+ECC.md` e `.git/`), garante `docs/designs/.gitkeep`, inicializa um novo repositório Git e preserva o `README.md` do template.
* **Para quem**: Desenvolvedores utilizando o Antigravity App com skills e plugins globais sincronizados automaticamente ao criar novos projetos.
* **O que NÃO faz (Não-Objetivos / Out of Scope)**:
  - Não copia todas as stacks do ECC para o novo projeto quando `--stack` não é informado (mantém apenas o Core agnóstico e `hooks.json`).

## 2. Entradas, Saídas e Interfaces (I/O)
* **Argumento Posicional**: `<nome-do-projeto>` (validado contra path traversal, flags e caracteres inválidos).
* **Flags**:
  - `--dir <caminho>`: Diretório de destino (padrão: `<nome-do-projeto>`).
  - `--repo <url>`: URL ou caminho Git do template (padrão: `https://github.com/willycornelissen/new-dev-ai`).
  - `--stack <perfis>`: Lista separada por vírgula ou repetida com perfis válidos (`go`, `ts-react`, `node-backend`, `python`, `rust`).
  - `--skip-global-setup`: Pula a execução automática de `scripts/setup-global.sh`.
* **Saídas**: Diretório criado com `.agents/` enxuto (+ stacks selecionadas), `.agents/hooks.json`, `AGENTS.md`, `docs/designs/.gitkeep`, `.git/` inicializado e o `README.md` do template preservado.
* **Exemplos de Uso**:
  ```bash
  ./new-dev-ai hello-world
  ./new-dev-ai minha-api --stack go
  ./new-dev-ai meu-app --stack ts-react,node-backend --dir /caminho/para/meu-app
  ```
