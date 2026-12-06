# Hi-Finance

Aplicação local de finanças pessoais em reais (BRL), com visão mensal de saldos, receitas, despesas e gastos por categoria e controle de faturas.

## Funcionalidades principais 

- Acompanhe saldos por carteira, contas pagas e a pagar, cartões de crédito e faturas.
- Organize metas financeiras, reservas e aportes.
- Importe extratos bancários e faturas de cartão em OFX ou CSV, inclusive em lote. A importação distribui os arquivos por mês, ignora movimentações de extrato já importadas e permite atualizar faturas em aberto ao reenviá-las.

A página inicial redireciona para `/financeiro`. O Talent Hub, módulo de perfis e currículos, está em pausa e segue acessível em `/talent-hub` por acesso direto.

## Como executar localmente

### Pré-requisitos

- Go 1.27.0 ou superior, conforme [backend/go.mod](backend/go.mod).
- Node.js 20.19 ou superior na série 20, ou Node.js 22.12 ou superior, conforme a versão do Nuxt fixada no [package-lock.json](frontend/package-lock.json).
- npm para instalar as dependências do frontend.

### 1. Inicie o backend

Em um terminal aberto na raiz do repositório, execute:

```sh
cd backend
go run ./cmd/server
```

A API usa a porta `8081` por padrão. Confira se ela está rodando em [localhost:8081/api/health](http://localhost:8081/api/health). O servidor inicializa o SQLite em `backend/hi_finance.db` e aplica as migrações automaticamente.

### 2. Inicie o frontend

Em outro terminal aberto na raiz do repositório, execute:

```sh
cd frontend
npm ci
npm run dev
```

Abra [localhost:3000](http://localhost:3000). No PowerShell, se a política de execução bloquear o script do npm, use `npm.cmd ci` e `npm.cmd run dev`.

### Configuração local

| Variável | Onde definir | Padrão |
| --- | --- | --- |
| `PORT` | Ambiente do backend | `8081` |
| `NUXT_PUBLIC_API_BASE` | Ambiente do frontend ou `frontend/.env` | `http://localhost:8081` |

Ao mudar a porta do backend, ajuste `NUXT_PUBLIC_API_BASE` para a URL correspondente, sem o sufixo `/api`. O CORS do backend aceita `localhost` e `127.0.0.1` nas portas `3000` e `3001`. Use a aplicação em ambiente local, pois a API não exige autenticação.

## Testes

No diretório `backend/`, execute `go test ./...`. No diretório `frontend/`, execute `node --test tests/usePaletaCartao.test.mjs`. Para gerar o build do frontend, execute `npm run build` no mesmo diretório.

## Estrutura e documentação

| Caminho | Conteúdo |
| --- | --- |
| [backend/](backend/) | API em Go com Fiber v2, GORM e SQLite sem CGO. |
| [frontend/](frontend/) | Aplicação Nuxt 3 com Vue 3, TypeScript, Tailwind CSS, Pinia e Chart.js. |
| [CONTRATO.md](CONTRATO.md) | Especificação e regras de negócio. |
| [docs/](docs/) | Auditoria técnica de arquitetura, API, segurança e testes. |
| [RELATORIOS/](RELATORIOS/) | Histórico de auditoria e conformidade técnica. |
