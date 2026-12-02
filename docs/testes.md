# Auditoria de Testes e Garantia de Qualidade — Hi-Finance

Avaliação da suíte de testes existente, execução real dos comandos disponíveis e mapeamento de cobertura faltante no backend e frontend.

---

## 1. Execução Real Observada

| Alvo | Comando Executado | Resultado | Detalhes |
|---|---|---|---|
| **Backend (Go)** | `cd backend && go test ./...` | **Falhou (exit 1)** | `go.mod:3` exige `go 1.27.0`; o ambiente possui `go1.26.5`. O download automático falhou por erro de TLS no proxy Go, e `GOTOOLCHAIN=local` recusou rodar por incompatibilidade de versão. |
| **Frontend (Node)** | `cd frontend && node --test tests/usePaletaCartao.test.mjs` | **Passou (5/5)** | Todos os 5 testes unitários de `usePaletaCartao.ts` passaram em ~178ms. |

> **Bloqueio de Pipeline:** `frontend/package.json:5-11` não possui script `"test"`, `"lint"` nem `"typecheck"`. No backend, exigir `go 1.27.0` impede execução local com `go1.26.5`.

---

## 2. Análise dos 5 Arquivos de Teste Existentes

1. **`backend/internal/services/accounting/double_entry_test.go` (76 linhas)**
   - **Cobertura:** `TestValidateAndCalculate_Sucesso` (L7-50) e `TestValidateAndCalculate_FalhaDivergencia` (L52-76).
   - **Avaliação:** Determinístico, sem I/O externo, segue AAA. **Lacunas:** não testa parcelamentos (`TotalInstallments > 1`), splits vazios, valores zero/negativos nem arredondamento de centavos.

2. **`backend/internal/services/eventbus/eventbus_test.go` (35 linhas)**
   - **Cobertura:** `TestEventBus_PubSub` (L9-35).
   - **Avaliação:** Usa singleton global `GetBus()` (L10) — risco de interferência entre testes — e `time.After(1 * time.Second)` (L24). Não testa múltiplos inscritos, canal cheio, concorrência nem `ReceiptWorker`.

3. **`backend/internal/services/statement/fatura_test.go` (154 linhas)**
   - **Cobertura:** `TestLerFaturaOFX`, `TestLerFaturaCSV`, `TestLoteFaturaEExtrato`, `TestFaturaFuturaFicaAberta`, `TestFaturaDepoisDoExtratoReaproveitaPagamento`.
   - **Avaliação:** Excelente teste de integração usando SQLite temporário isolado por `t.TempDir()` (L28-39), dados sintéticos e verificação de reimportação/idempotência (L122-126). **Ponto de atenção:** `TestFaturaFuturaFicaAberta` (L131) usa ano hardcoded `"2099-01"` em vez de clock injetado.

4. **`backend/internal/services/statement/statement_test.go` (229 linhas)**
   - **Cobertura:** Parsing (`TestParseValor`, `TestParseData`), leitura OFX/CSV, categorização com aprendizado de regras (`TestInterpretarECategorizar`), fluxo completo (`TestFluxoCompleto`) e filtro por mês (`TestMesEscolhidoFiltraLinhas`).
   - **Avaliação:** Bom uso de table-driven tests (L31-40, 44-48, 85-100) e banco em memória isolado (`novoBanco`, L106-114). `TestFluxoCompleto` (L116-200) concentra muitas fases em um único teste de ~84 linhas.

5. **`frontend/tests/usePaletaCartao.test.mjs` (68 linhas)**
   - **Cobertura:** 5 testes com `node:test` + `node:assert/strict` verificando contraste WCAG (`>= 4.5:1`) nas 30 cores, cores claras/escuras, `normalizarHexCartao` e `normalizarBandeira`.
   - **Avaliação:** Rápido, determinístico e com boas asserções. Depende de suporte do Node para importar `.ts` diretamente (`../composables/usePaletaCartao.ts` na L10) e não está integrado a um script `npm test`.

---

## 3. Módulos Críticos Sem Nenhum Teste (0% de Cobertura)

### Backend
- **Handlers HTTP (11 arquivos, ~2.386 linhas):** `accounts.go`, `cards.go`, `categories.go`, `deposits.go`, `expenses.go`, `finance.go`, `profiles.go`, `receipts.go`, `resumes.go`, `statements.go`, `transactions.go` — nenhum teste de rota, status code, validação ou contrato JSON.
- **Finance Core & Sync (3 arquivos, ~496 linhas):** `backend/internal/services/finance/summary.go` (cálculo de saldo livre, projetado e rateios), `sync.go` (replicação mensal de recorrências) e `types.go`.
- **Exporters (3 arquivos, ~566 linhas):** `exporter/docx.go`, `exporter/finance_pdf.go`, `exporter/pdf.go`.
- **Database, Models & WebSocket:** `backend/internal/database/database.go`, `backend/internal/models/*.go` (~389 linhas) e `backend/internal/services/websocket/hub.go`.

### Frontend
- **Pinia Stores (5 stores, ~711 linhas):** `stores/finance.ts` (318 linhas), `stores/statements.ts` (156), `stores/resumes.ts` (116), `stores/profiles.ts` (76), `stores/receipts.ts` (45).
- **Composables & Utils (10 de 11 arquivos sem teste):** `useApi.ts`, `useCarteiras.ts`, `useColors.ts`, `useFinUI.ts`, `useFormat.ts`, `useScrollLock.ts`, `useToast.ts`, `utils/datas.ts`, `utils/categoriaLabel.ts`, `utils/reserva.ts`.
- **Componentes Vue, Páginas e E2E (0 testes):** Não há `vitest`, `@vue/test-utils`, Testing Library nem `playwright` configurados em `frontend/package.json`.

---

## 4. Plano Recomendado (Pirâmide de Testes)
1. **Imediato:** Alinhar `go.mod` ou toolchain do ambiente para destravar `go test ./...` no CI/local; adicionar `"test": "node --test tests/*.test.mjs"` e `"typecheck": "nuxt typecheck"` em `frontend/package.json`.
2. **Base Unitária:** Cobrir `services/finance/summary.go` e `sync.go`, casos de borda de `double_entry.go`, e `frontend/utils/*.ts` + `useFormat.ts` + `useApi.ts` (com mock de `fetch`).
3. **Integração Backend:** Testes com `app.Test(...)` do Fiber + SQLite em memória para os handlers críticos (`cards.go`, `deposits.go`, `transactions.go`, `statements.go`, `profiles.go` upload).
4. **E2E Enxuto:** Configurar Playwright para 3–4 fluxos críticos (criar despesa/receita, importar extrato OFX/CSV, registrar fatura/aporte, criar currículo).
