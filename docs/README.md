# Auditoria Técnica — Hi-Finance

> **Data:** 2026-12-02  
> **Escopo:** Backend (`backend/` em Go 1.27 / Fiber v2 / GORM / SQLite) e Frontend (`frontend/` em Nuxt 3.15 / Vue 3.5 / Pinia 2.3 / Tailwind CSS 3.4).  
> **Nota de Stack:** O frontend utiliza **Nuxt 3 + Vue 3**, e **não Next.js/React**. As análises de boas práticas foram adaptadas para avaliar os pilares equivalentes de SSR/CSR, data fetching, performance, tipagem e acessibilidade.

---

## Documentos Gerados

| Documento | Conteúdo Principal |
|---|---|
| [seguranca.md](./seguranca.md) | Auditoria AppSec / OWASP Top 10 (Auth/BOLA, Uploads, Bind/Headers, Error Disclosure, WebSocket, Dependências) |
| [arquitetura.md](./arquitetura.md) | Camadas Backend, Transações ACID, Constraints/Índices, N+1, Concorrência SQLite/EventBus e Pinia/Composables |
| [api.md](./api.md) | Inventário de rotas (`main.go` vs `CONTRATO.md` vs Frontend), REST, Status Codes, Paginação, Idempotência e `useApi.ts` |
| [testes.md](./testes.md) | Execução real da suíte, qualidade dos 5 arquivos de teste existentes e lacunas de cobertura |
| [frontend-boas-praticas.md](./frontend-boas-praticas.md) | Nuxt 3 vs Next.js, SSR/CSR, Data Fetching, Code Splitting, Assets, TypeScript `strict`, Acessibilidade e UX |

---

## Resumo Executivo de Prioridades

### Crítico
1. **Ausência total de Autenticação e Controle de Acesso (BOLA/BFLA):** Todas as rotas `/api/*` e `/uploads` estão abertas sem middleware de autenticação ou isolamento por usuário (`backend/cmd/server/main.go:48, 59-159`).

### Alto
1. **Upload de arquivos sem validação de Magic Bytes + Static Serving direto (Stored XSS):** `UploadReceipt` (`backend/internal/handlers/receipts.go:59-71`) aceita qualquer extensão (`.html`, `.svg`, `.js`), e `profiles.go:165-192` confia apenas no `Content-Type`/extensão.
2. **Bind `0.0.0.0`, sem Rate Limiting e sem Headers de Segurança:** `backend/cmd/server/main.go:23, 36-45, 167`.
3. **Mutações multi-tabela sem Transação ACID e erros descartados:** 9 fluxos críticos (`cards.go`, `deposits.go`, `expenses.go`, `statements.go`, `sync.go`) executam múltiplas alterações sem `db.Transaction` e ignoram `.Error`.
4. **Constraints de Banco Ausentes:** Faltam Foreign Keys explícitas, `uniqueIndex` compostos (`CreditCardInvoice`, `GoalDeposit`, `Profile.Email`), `CHECK` constraints e Soft Deletes.
5. **Concorrência SQLite / EventBus / WebSocket:** `database.go:24-34` sem `WAL` e `busy_timeout`; `hub.go:53-72` segura `RLock` durante I/O e não remove conexões quebradas; `eventbus.go:54-61` descarta eventos quando o canal enche.
6. **Divergência de Porta e Contrato:** `CONTRATO.md:21` e `useApi.ts:3` usam `8080`, enquanto `main.go:164` e `nuxt.config.ts:16` usam `8081`. `CONTRATO.md` documenta apenas 1 rota e cita módulo `Task` inexistente; `ReceiptHandler`/`WSHandler` são código órfão não registrado em `main.go`.
7. **Suíte Go bloqueada localmente + Baixa Cobertura de Testes:** `backend/go.mod:3` exige `go 1.27.0` enquanto o ambiente local possui `go1.26.5` (bloqueando `go test ./...`); 0 testes em Handlers HTTP (2.386 linhas), Finance Core/Sync (496 linhas), Exporters (566 linhas), Pinia Stores (711 linhas), Componentes Vue e E2E.

---

## Status de Execução de Testes (Observado)

| Suíte | Comando | Resultado | Observação |
|---|---|---|---|
| Backend Go | `cd backend && go test ./...` | **Falhou (exit 1)** | Tentou baixar `go1.27.0` e falhou por certificado TLS; com `GOTOOLCHAIN=local`, bloqueado por `go 1.27.0` vs `go1.26.5` instalado |
| Frontend JS | `cd frontend && node --test tests/usePaletaCartao.test.mjs` | **Passou (5/5)** | Único teste no frontend; `frontend/package.json` não possui script `"test"` |

---

## Análise das Skills Disponíveis vs. Projeto

### Skills que se aplicam diretamente e foram usadas como referência
- **`security-and-hardening` / `owasp-top-10-testing`:** Cobertura sólida para auditar OWASP Top 10, uploads, headers, segredos e validação de entrada.
- **`api-and-interface-design`:** Alinhada à revisão de contratos REST, status codes, paginação, idempotência e fronteiras backend/frontend.
- **`writing-unit-tests`:** Aplicável à avaliação de determinismo, padrão AAA, fronteiras de mock e cobertura de regras de negócio.
- **`documentation-and-adrs`:** Útil para corrigir o drift entre `CONTRATO.md` e a implementação real.
- **`a11y-debugging` / `design-taste-frontend` / `minimalist-ui`:** Úteis para auditar acessibilidade (WCAG/ARIA) e ergonomia no frontend.

### Lacunas de Skills Identificadas para este Repositório
1. **Stack Frontend (Nuxt 3 / Vue 3 / Pinia):** O ambiente possui skills específicas de React/Next.js (`vercel-react-best-practices`, `vercel-composition-patterns`, `tanstack-query-best-practices`, `shadcn-ui`), mas **não possui uma skill dedicada a Nuxt 3 / Vue 3 / Pinia**. Por isso, recomendações específicas de Nuxt (ex.: `useAsyncData` vs `useFetch`, `routeRules`, `@nuxt/fonts`, `Lazy*` components) dependem de conhecimento geral em vez de checklist automatizado.
2. **Stack Backend (Go / Fiber / GORM / SQLite):** Não há uma skill específica para **Go + Fiber + GORM/SQLite** (padrões de `context.Context`, `errgroup`, tuning de SQLite WAL, migrations versionadas em Go).
3. **Testes E2E e Frontend:** Embora exista `playwright-best-practices`, o projeto ainda não possui Playwright nem Vitest configurados.
