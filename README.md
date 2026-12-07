# Hi-Finance

Aplicação web local de finanças pessoais em reais (BRL) com arquitetura cliente-servidor (API REST em Go + interface SPA em Nuxt 3 e persistência real em SQLite), estruturada com estratégia completa de garantia da qualidade nos três níveis da Pirâmide de Testes: Unitários (com Test Doubles), Integração e Ponta a Ponta (E2E).

## Identificação da Equipe

| Nome Completo | Matrícula | Usuário Git |
| --- | --- | --- |
| Henrique Hemã de Araujo Oliveira | PI23200502 | `tiersp4ce` |
| Luís André Ribeiro Fausto | PI23200368 | `Andre Freire` |
| Hítalo Gustavo Feitosa Bastos | PI23200500 | `hitaloyo` / `Hitalo` |
| Ismael Nicolas da Silva Sousa | PI23200389 | `Ismael Nicolas` |
| Wallisson Gomes da Costa | PI23200158 | `Wallisson Dev` |
| Kayo Bruno Martins de Souza | PI23200011 | `Kayo Bruno` |
| João Pedro Holanda Santos | PI23200383 | `JoaopedroCODES` |
| Walker Hudson de Sousa Ferreira | PI23200189 | `REKL4W` |

## Descrição do Sistema e Módulos Implementados

O Hi-Finance centraliza o controle financeiro mensal com múltiplos módulos interligados e persistência em SQLite (`backend/hi_finance.db`):

- **Resumo Financeiro e Carteiras (`/financeiro`):** cálculo de saldo livre, previsão mensal, contas pendentes, receitas por carteira (Salário, VA, VR, VT) e gastos por categoria.
- **Lançamentos e Contas a Pagar (`/financeiro/lancamentos`, `/financeiro/contas`):** cadastro, edição, filtragem, quitação de receitas/despesas e gestão de devedores (rateio de despesas).
- **Cartões de Crédito e Faturas (`/financeiro/cartoes`):** cadastro de cartões com paleta WCAG, lançamento de faturas e sincronização automática da fatura como conta a pagar.
- **Importação de Extratos e Faturas (`/financeiro/extratos`):** leitura e classificação automática de arquivos OFX e CSV (inclusive em lote), deduplicação entre formatos e regras de categorização aprendidas.
- **Metas, Reservas e Ajustes (`/financeiro/metas`, `/financeiro/ajustes`):** planejamento de compras futuras, aportes, categorias personalizadas e configuração de carteiras.
- **Contabilidade em Partidas Dobradas e Processamento Assíncrono (Backend):** transações em lote parceladas com rateio entre pessoas (`POST /api/transactions/batch`) e barramento de eventos (`EventBus` + `ReceiptWorker`).
- **Talent Hub (`/talent-hub`):** módulo auxiliar de perfis e currículos com exportação em PDF/DOCX, acessível diretamente por rota.

## Mapeamento da Suíte de Testes (Pirâmide de Testes)

A suíte conta com **34 testes unitários** (24 no frontend e 10 no backend), **10 testes de integração** no backend (rotas HTTP, barramento assíncrono e persistência SQLite) e **3 cenários E2E** multi-páginas com Playwright.

| Nível do Teste | Arquivo/Classe de Teste | O que está sendo validado | Dublê/Ferramenta utilizada |
| --- | --- | --- | --- |
| Unitário | [frontend/tests/useApi.doubles.test.mjs](frontend/tests/useApi.doubles.test.mjs) | Cliente HTTP (`useApi`): parsing JSON 200, resposta 204, propagação de erro 4xx, fallback 500, headers JSON vs `FormData`, resolução de URLs e contrato de chamadas de saída (`PATCH`/`DELETE`). | `node:test`, **Stub** (`useRuntimeConfig` e `fetch`), **Spy** (`fetchSpy`) e **Mock** (`fetchMock`) |
| Unitário | [frontend/tests/datas.test.mjs](frontend/tests/datas.test.mjs) | Formatação e aritmética de datas (`nomeMes`, `mesCurto`, `somarMes` com virada de ano, `dataBR` e entradas inválidas). | `node:test` + `node:assert/strict` |
| Unitário | [frontend/tests/usePaletaCartao.test.mjs](frontend/tests/usePaletaCartao.test.mjs) | Contraste WCAG (>= 4.5:1) nas 30 cores, luminância de cartões claros/escuros, normalização hexadecimal e de bandeiras. | `node:test` + `node:assert/strict` |
| Unitário | [frontend/tests/useFormat.test.mjs](frontend/tests/useFormat.test.mjs) | Conversões monetárias (`reaisToCentavos`, `centavosToReais`, `formatBRL`) e formatação de datas/meses (`formatDateBR`, `formatMonthBR`). | `node:test` + `node:assert/strict` |
| Unitário | [backend/internal/services/accounting/double_entry_test.go](backend/internal/services/accounting/double_entry_test.go) | Cálculo de totais, rateio por amigo e rejeição de divergência de soma nas partidas dobradas. | `testing` (Go) |
| Unitário | [backend/internal/services/eventbus/eventbus_test.go](backend/internal/services/eventbus/eventbus_test.go) | Publicação e entrega de mensagens em tópicos do `EventBus` em memória. | `testing` (Go) |
| Unitário | [backend/internal/services/statement/statement_test.go](backend/internal/services/statement/statement_test.go) (`TestParse*`, `TestLer*`, `TestInterpretar*`) | Parsing de valores BR/US, datas, leitura OFX/CSV e categorização heurística de lançamentos. | `testing` (Go) + fixtures sintéticas em memória |
| Unitário | [backend/internal/services/statement/fatura_test.go](backend/internal/services/statement/fatura_test.go) (`TestLerFaturaOFX`, `TestLerFaturaCSV`) | Detecção de fatura vs extrato, extração de cabeçalho, parcelas e exclusão de pagamentos recebidos. | `testing` (Go) + fixtures sintéticas em memória |
| Integração | [backend/internal/handlers/integration_test.go](backend/internal/handlers/integration_test.go) | Rotas HTTP reais (`POST`/`GET`/`PATCH`) integradas ao SQLite: fluxo receita -> despesa -> quitação -> resumo; validações HTTP 400/404; cartão -> fatura -> sincronização de despesa; partidas dobradas em lote com rateio e devedores. | `testing` (Go) + `Fiber app.Test` + SQLite real temporário (`t.TempDir()`) |
| Integração | [backend/internal/services/eventbus/worker_integration_test.go](backend/internal/services/eventbus/worker_integration_test.go) | Comunicação assíncrona real entre `EventBus`, `ReceiptWorker` e SQLite na falha de leitura de arquivo inexistente (`receipt:uploaded` -> persistência `failed` -> publicação `receipt:failed`). | `testing` (Go) + `EventBus` real + SQLite real temporário |
| Integração | [backend/internal/services/statement/statement_test.go](backend/internal/services/statement/statement_test.go) (`TestFluxoCompleto`, `TestMesEscolhidoFiltraLinhas`) | Persistência e fluxo completo de importação OFX/CSV, vinculação a contas a pagar, regras aprendidas, deduplicação, desfazer e filtro por mês. | `testing` (Go) + GORM + SQLite em memória |
| Integração | [backend/internal/services/statement/fatura_test.go](backend/internal/services/statement/fatura_test.go) (`TestLoteFaturaEExtrato`, `TestFaturaFuturaFicaAberta`, `TestFaturaDepoisDoExtratoReaproveitaPagamento`) | Importação em lote de fatura e extrato, criação automática de cartão, reconciliação de pagamento de fatura e idempotência na reimportação. | `testing` (Go) + GORM + SQLite real temporário (`t.TempDir()` com `t.Cleanup`) |
| E2E | [frontend/e2e/fluxos.spec.ts](frontend/e2e/fluxos.spec.ts) | (1) Caminho crítico multi-páginas (`/` -> `/financeiro` -> receita e despesa -> `/financeiro/lancamentos` -> quitação -> verificação do saldo no Resumo); (2) Fluxo de exceção na UI (valor inválido <= 0 bloqueado com toast de erro sem persistência); (3) Integração visual entre Cartões, Fatura sincronizada e Contas a pagar. | `@playwright/test` (Chromium), servidores Go + Nuxt automáticos em banco SQLite isolado, vídeo e screenshots em `frontend/test-results/` |

## Instruções de Instalação e Execução

### Pré-requisitos de ambiente

- **Go** `1.27.0` ou superior (conforme [backend/go.mod](backend/go.mod)).
- **Node.js** `22.12` ou superior (suporte nativo a TypeScript em `node --test` e Nuxt 3).
- **npm** para instalação de dependências do frontend.

### 1. Instalar dependências

A partir da raiz do repositório:

```sh
cd frontend
npm ci
npx playwright install chromium
```

As dependências do backend Go são baixadas automaticamente no primeiro `go test` ou `go run` (ou manualmente com `cd backend && go mod download`).

### 2. Iniciar a aplicação localmente

**Terminal 1 (Backend - porta 8081):**

```sh
cd backend
go run ./cmd/server
```

Verifique o health check em `http://localhost:8081/api/health`. O SQLite é criado e migrado automaticamente em `backend/hi_finance.db` (ou no caminho definido pela variável `DB_PATH`).

**Terminal 2 (Frontend - porta 3000):**

```sh
cd frontend
npm run dev
```

Acesse `http://localhost:3000` (redireciona automaticamente para `/financeiro`). No PowerShell do Windows, caso a política de execução bloqueie scripts `.ps1`, use `npm.cmd` no lugar de `npm`.

| Variável | Onde definir | Padrão |
| --- | --- | --- |
| `PORT` | Ambiente do backend | `8081` |
| `DB_PATH` | Ambiente do backend | `hi_finance.db` |
| `NUXT_PUBLIC_API_BASE` | Ambiente do frontend ou `frontend/.env` | `http://localhost:8081` |

### 3. Executar a suíte de testes

#### Nível 1: Testes Unitários

```sh
# Unitários do frontend (inclui Stub, Spy e Mock)
cd frontend && npm run test:unit

# Unitários do backend (em memória)
cd backend && go test -v -count=1 ./internal/services/accounting ./internal/services/eventbus -run 'TestValidate|TestEventBus_PubSub'
cd backend && go test -v -count=1 ./internal/services/statement -run 'TestParse|TestLer|TestInterpretar'
```

#### Nível 2: Testes de Integração

```sh
# Integração HTTP (Fiber + SQLite real) e EventBus/Worker + SQLite
cd backend && go test -v -count=1 ./internal/handlers ./internal/services/eventbus -run 'TestIntegracao'

# Integração de importação de extratos e faturas com SQLite
cd backend && go test -v -count=1 ./internal/services/statement -run 'TestFluxoCompleto|TestMesEscolhido|TestLote|TestFatura'
```

#### Nível 3: Testes de Ponta a Ponta (E2E)

O Playwright sobe automaticamente o backend (porta `8082` com banco SQLite temporário limpo) e o frontend (porta `3001`), executa os 3 cenários no Chromium e grava evidências automáticas (screenshots e vídeos) em `frontend/test-results/` além do relatório HTML em `frontend/playwright-report/`.

```sh
cd frontend && npm run test:e2e
```

#### Suíte completa (todos os níveis em sequência)

```sh
(cd backend && go test -v -count=1 ./...) && (cd frontend && npm run test:unit && npm run test:e2e)
```

## Estrutura e documentação

| Caminho | Conteúdo |
| --- | --- |
| [backend/](backend/) | API em Go com Fiber v2, GORM e SQLite sem CGO. |
| [frontend/](frontend/) | Aplicação Nuxt 3 com Vue 3, TypeScript, Tailwind CSS, Pinia e Playwright. |
| [CONTRATO.md](CONTRATO.md) | Especificação e regras de negócio. |
| [docs/](docs/) | Auditoria técnica de arquitetura, API, segurança e testes. |
| [RELATORIOS/](RELATORIOS/) | Histórico de auditoria e conformidade técnica. |
