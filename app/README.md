# new-dev-ai CLI

Ferramenta de linha de comando desenvolvida em **Go (Go 1.23)** com **Cobra** para geração de scaffold enxuto e modular para projetos no **Antigravity App**, baseados no repositório [new-dev-ai](https://github.com/willycornelissen/new-dev-ai).

## 🚀 O que a ferramenta faz

1. Clona o repositório template (`https://github.com/willycornelissen/new-dev-ai` por padrão).
2. Executa `scripts/setup-global.sh` (a menos que `--skip-global-setup` seja informado) para garantir que os plugins e skills globais do Antigravity estejam instalados e atualizados em `~/.gemini/config/`.
3. Opcionalmente aplica um ou mais perfis modulares de stack (`--stack`) copiando `stacks/<perfil>/` para `.agents/`.
4. Remove os diretórios e documentos exclusivos do template (`app/`, `stacks/`, `global/`, `scripts/`, `quickstart.md`, `Antigravity+EGM+ECC.md`) e o histórico original (`.git/`).
5. Garante a estrutura `docs/designs/.gitkeep` pronta para receber Design Docs do EGM.
6. Inicializa um repositório Git limpo (`git init`) e preserva o `README.md` do template.
7. Preserva o núcleo enxuto de `.agents/` (6 agentes, 7 skills, 6 rules e `hooks.json` determinístico) e `AGENTS.md`.

---

## 📦 Como Compilar

```bash
# Na pasta app/ (requer Go 1.23+)
go build -o new-dev-ai main.go
```

---

## 💻 Como Usar

### Uso Básico (apenas ECC Core enxuto)

```bash
./new-dev-ai <nome-do-projeto>
```

### Com Perfis de Stack (`--stack`)

Perfis suportados: `go`, `ts-react`, `node-backend`, `python`, `rust`.

```bash
# Projeto Go
./new-dev-ai minha-api --stack go

# Projeto Full-Stack TypeScript (React + Node/Postgres)
./new-dev-ai meu-saas --stack ts-react,node-backend

# Múltiplas flags também são aceitas
./new-dev-ai meu-servico --stack python --stack node-backend
```

### Flags Disponíveis

```text
Flags:
      --dir string          Caminho do diretório de destino (padrão: nome do projeto)
      --repo string         URL do repositório template (padrão: "https://github.com/willycornelissen/new-dev-ai")
      --skip-global-setup   Pula a execução automática de scripts/setup-global.sh
      --stack strings       Perfis opcionais de stack ECC (go, ts-react, node-backend, python, rust)
  -h, --help                Exibe ajuda
```

---

## 🧪 Testes e Cobertura

```bash
# Executar testes unitários e de integração local (pula clone remoto real)
go test -short -v ./...

# Executar todos os testes com cobertura
go test -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
```
