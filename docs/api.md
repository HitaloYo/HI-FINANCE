# Análise da API e Contratos — Hi-Finance

Auditoria comparativa entre `backend/cmd/server/main.go`, `backend/internal/handlers/*.go`, `CONTRATO.md` e os consumidores no frontend (`frontend/composables/useApi.ts`, `frontend/stores/*.ts`).

---

## 1. Inventário de Rotas e Aderência ao Contrato

- **Total de endpoints ativos:** 63 rotas HTTP em `backend/cmd/server/main.go:62-159` + `STATIC /uploads` (`main.go:48`).
- **Aderência ao `CONTRATO.md`:** Muito baixa.
  - Apenas `POST /api/finance/sync-month` (`CONTRATO.md:100`) e `/uploads/avatars/{arquivo}` (`CONTRATO.md:63`) são explicitamente especificados no contrato.
  - Não estão documentados no `CONTRATO.md`: Cartões, Faturas, Aportes (`GoalDeposit`), Extratos (`OFX/CSV`), Regras (`StatementRule`), Importação em Lote, `FinanceConfig`, `ExpenseCategory`, Transações Contábeis, Contas/Devedores nem `ReceiptJob`.
  - **Módulo fantasma:** `CONTRATO.md:5, 84` especifica o módulo **Lista de Afazeres (`Task`)**, que não existe no backend.
- **Código órfão:** `backend/internal/handlers/receipts.go:21-131` implementa `UploadReceipt`, `GetJobStatus` e `WSHandler`, mas nenhuma rota `/receipts` ou `/ws` está registrada em `backend/cmd/server/main.go`.
- **Conflito de porta e CORS:**
  - `CONTRATO.md:21` e `frontend/composables/useApi.ts:3` usam porta `8080`, mas `backend/cmd/server/main.go:164` sobe na porta `8081` e `frontend/nuxt.config.ts:16` aponta para `http://localhost:8081`.
  - `CONTRATO.md:22` restringe CORS a `http://localhost:3000`, enquanto `main.go:42` libera `localhost:3000`, `127.0.0.1:3000`, `localhost:3001` e `127.0.0.1:3001`.
- **OpenAPI / Swagger:** Inexistente no projeto (nenhum `openapi.*`, `swagger.*` ou anotações Swag).
- **Chamada fora das stores:** `frontend/pages/financeiro/ajustes.vue:219` chama `useApi().get('/api/accounts')` diretamente no componente.

---

## 2. Semântica REST e Status Codes

| Problema | Ocorrências | Impacto / Recomendação |
|---|---|---|
| **Ausência de `422 Unprocessable Entity`** | `transactions.go:45, 50`, `finance.go:47, 120`, `expenses.go:39, 139`, `deposits.go:55` | Erros de regra de negócio/validação retornam `400 Bad Request` indistintamente. Padronizar `400` para payload malformado e `422` para validação semântica. |
| **`POST` retornando `200 OK` na criação** | `SaveGoalDeposit` (`deposits.go:104`), `SaveInvoice` (`cards.go:196`), `CreateDebtor` (`accounts.go:70-75` faz upsert silencioso) | Retornar `201 Created` quando um novo recurso é criado (ou usar `PUT` para upsert idempotente). |
| **Erro de banco tratado como `400` fixo** | `CreateCategory` (`categories.go:81-83`) | Qualquer erro do banco retorna `400 "Categoria com este nome já existe"` em vez de distinguir `409 Conflict` de `500`. (`StatementHandler.Upload` em `statements.go:48-49` usa `409` corretamente). |
| **Inconsistência em `DELETE`** | `DeleteDebtor` (`accounts.go:162-164`) retorna `200 OK` com JSON; demais handlers retornam `204 No Content`. | Padronizar `204 No Content`. Além disso, `DeleteIncome`, `DeleteExpense`, `DeleteFuturePurchase`, `DeleteCard`, `DeleteCategory` e `DeleteRule` retornam `204` mesmo se o ID não existir (sem checar `RowsAffected`). |
| **`PUT` com semântica mista** | `UpdateProfile` (`profiles.go:96-105`) | Preserva `NomeCompleto`/`Email` se vazios, mas sobrescreve `Telefone`, `LinkedIn`, `GitHub` e `Cidade` com `""` se omitidos. |

---

## 3. Versionamento, Paginação e Idempotência

- **Versionamento:** Não há prefixo `/v1/` nas rotas (`main.go:59` usa `/api`, apesar de `AppName: "Hi-Finance API v1.0"` na L22). Qualquer breaking change futura quebrará clientes atuais.
- **Paginação:** **Zero endpoints de listagem possuem paginação** (`limit`/`offset`/`page`). Todos executam `.Find(&slice)` sem limite (`profiles.go:28`, `resumes.go:37`, `finance.go:106`, `expenses.go:25, 125`, `deposits.go:22`, `cards.go:22`, `statements.go:63, 130, 190`, `categories.go:53`, `accounts.go:25, 36`).
- **Filtragem e Ordenação:** Apenas filtro `month` (e `card` em `ListInvoices`, `statements.go:186`) está disponível; não há suporte a `sort`/`order`.
- **Idempotência:**
  - `POST /api/finance/sync-month` (`finance.go:39`) é idempotente.
  - `POST /api/transactions/batch` (`transactions.go:26-202`) **não possui chave de idempotência**: retries duplicam lançamentos contábeis, despesas e somam novamente `saldo_centavos` (L150).
  - Endpoints `PATCH .../toggle-received` (`finance.go:58`) e `PATCH .../toggle-paid` (`finance.go:78`, `cards.go:236`) são *toggles* sem body explícito (`{ pago: boolean }`), logo não são idempotentes sob retry.

---

## 4. Padronização de Payloads e Validação

- **Slices `nil` serializados como `null`:** Handlers declaram `var lista []Model` e retornam `c.JSON(lista)` (`profiles.go:27-31`, `finance.go:105-109`, `expenses.go:24-28`, `statements.go:62-66, 129-131, 189-193`, `categories.go:52-56`, `accounts.go:24-30, 35-41`). O frontend é obrigado a fazer `res || []` em todas as stores.
- **Inconsistência de chaves:** `receipts.go:94-97` mistura `"job_id"` (snake_case) com `"fileUrl"` (camelCase), violando `CONTRATO.md:57`. Chaves de mensagem alternam entre `"mensagem"` (`finance.go:51`) e `"message"` (`accounts.go:163`, `transactions.go:197`, `receipts.go:97`).
- **Validação ausente em `Update*` e parâmetros:**
  - `UpdateIncome` (`finance.go:137-168`), `UpdateExpense` (`expenses.go:62-101`) e `UpdateFuturePurchase` (`expenses.go:153-180`) não revalidam campos obrigatórios nem valores negativos.
  - `CreateIncome` e `CreateExpense` não validam os enums (`Tipo`, `CategoriaCarteira`, `MetodoCarteira`).
  - `UpdateDebtor` (`accounts.go:97`) e `DeleteDebtor` (`accounts.go:134`) passam `c.Params("id")` diretamente para `h.db.First(&acc, id)` sem `strconv.Atoi`.

---

## 5. Resiliência no Cliente (`frontend/composables/useApi.ts`)

- **Sem Timeout / `AbortController`:** `useApi.ts:13-16` executa `fetch()` sem timeout nem sinal de cancelamento (crítico em uploads em lote de até 60 arquivos em `/api/finance/imports`).
- **Sem Retry / Backoff:** Falhas transitórias de rede ou `5xx` em `GET` não possuem retry.
- **Tratamento de erro incompleto (`useApi.ts:18-36`):** Erros de rede (`TypeError`) não são normalizados; na L35, `response.json()` é chamado sem `try/catch` caso uma resposta `2xx` (≠ `204`) venha com corpo vazio ou não-JSON.
- **Erros silenciados no consumidor:** `frontend/stores/receipts.ts:24-26` captura erros em `fetchDebtors` e retorna `[]` sem notificar o usuário.
