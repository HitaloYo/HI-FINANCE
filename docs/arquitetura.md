# Auditoria de Arquitetura e Qualidade de Código — Hi-Finance

Auditoria estática (somente leitura) das camadas do backend (`backend/`) e do gerenciamento de estado/composables no frontend (`frontend/stores/`, `frontend/composables/`).

---

## 1. Estrutura de Camadas no Backend

### [Alto] Violação de SRP e acoplamento direto de Handlers ao `*gorm.DB`
Quase todos os handlers recebem `*gorm.DB` diretamente e executam queries GORM e regras de negócio inline, sem camada de serviço/repositório:
- `backend/internal/handlers/accounts.go:13-20` (`AccountHandler{db *gorm.DB}`): lógica e queries em `ListAccounts` (L23-31), `CreateDebtor` (L51-93), `UpdateDebtor` (L96-130) e `DeleteDebtor` (L133-165).
- `backend/internal/handlers/finance.go:15-21` (`FinanceHandler{db *gorm.DB}`): CRUD inline em `ToggleIncomeReceived` (L58-75), `ToggleExpensePaid` (L78-95), `CreateIncome` (L113-134), `UpdateIncome` (L137-168), `DeleteIncome` (L171-182).
- `backend/internal/handlers/expenses.go`: `ListExpenses` (L17-29), `CreateExpense` (L32-59), `UpdateExpense` (L62-101), `DeleteExpense` (L104-120), `DeleteFuturePurchase` (L183-203).
- `backend/internal/handlers/cards.go`: `ListCards` (L15-34), `SaveInvoice` (L133-197), `syncInvoiceExpense` (L199-233), `DeleteCard` (L98-119), `DeleteInvoice` (L261-282).
- `backend/internal/handlers/deposits.go`: `SaveGoalDeposit` (L37-108) e `syncDepositExpense` (L111-160).
- `backend/internal/handlers/profiles.go:17-23` e `resumes.go:16-22`: manipulam disco e transações GORM diretamente (`UpdateResume` em `resumes.go:90-164`).
- `backend/internal/handlers/transactions.go:26-202` (`BatchCreateTransactions`): orquestração de parcelamento, criação de `AccountingTransaction`, `AccountingEntry` e `Expense` implementada dentro do handler em vez de `internal/services/accounting/`.
- `StatementHandler` (`backend/internal/handlers/statements.go:16-22`): delega parte do fluxo para `services/statement`, mas consulta/altera `h.db` diretamente em `List` (L57-67), `Get` (L70-83), `ListRules` (L128-132), `DeleteRule` (L134-141), `ListInvoices` (L181-194), `GetInvoice` (L197-209) e `UpdateInvoiceItem` (L213-242).

### [Médio] Ausência de Inversão de Dependências (DIP) e estado global no DB
- Handlers e serviços dependem de tipos concretos (`*gorm.DB`, `*eventbus.EventBus`, `*wsService.Hub`) sem interfaces de repositório/porta, dificultando testes unitários isolados.
- `backend/internal/database/database.go:15, 111` mantém a variável global `var DB *gorm.DB`, apesar de `backend/cmd/server/main.go:18, 51-56` já injetar `db` via construtores.

### [Médio] Módulos órfãos / desconectados do entrypoint
- `ReceiptHandler` (`backend/internal/handlers/receipts.go:21-131`), `ReceiptWorker` (`backend/internal/services/eventbus/worker.go:16-120`) e `websocket.Hub` (`backend/internal/services/websocket/hub.go:13-90`) não são instanciados nem registrados em `backend/cmd/server/main.go:50-160`.

---

## 2. Camada de Dados (`internal/models/`, `internal/database/`)

### [Alto] Mutações multi-tabela sem Transação ACID e erros ignorados
Os fluxos abaixo alteram múltiplas tabelas ou registros dependentes sem `db.Transaction`, permitindo estado parcial inconsistente em caso de falha, além de descartarem erros (`_ =` ou sem checagem de `.Error`):
1. `backend/internal/handlers/cards.go:98-119` (`DeleteCard`): deleta `Expense`, `CreditCardInvoiceItem`, `CreditCardInvoice` e `CreditCard` fora de transação e descarta erros (L105-112).
2. `backend/internal/handlers/cards.go:165-233` (`SaveInvoice` + `syncInvoiceExpense`): atualiza fatura, `Expense` e `expense_id` fora de transação, ignorando erros em L211 e L231.
3. `backend/internal/handlers/cards.go:247-255` (`ToggleInvoicePaid`): atualiza fatura e `Expense` fora de transação, ignorando erro na L254.
4. `backend/internal/handlers/cards.go:272-279` (`DeleteInvoice`): remove `Expense`, itens e fatura fora de transação, ignorando erros em L273-275.
5. `backend/internal/handlers/deposits.go:66-102, 111-160` (`SaveGoalDeposit` + `syncDepositExpense`): atualiza `GoalDeposit`, `Expense` e `FuturePurchase.ValorJaReservadoCentavos` sem transação e ignora erros em L97, L121, L123, L138, L158.
6. `backend/internal/handlers/expenses.go:111-117` (`DeleteExpense`): desvincula `CreditCardInvoice`, `GoalDeposit` e `Expense.origem_id` sem transação e ignora erros em L111-113.
7. `backend/internal/handlers/expenses.go:189-200` (`DeleteFuturePurchase`): deleta `Expense`s em loop, `GoalDeposit`s e `FuturePurchase` sem transação e sem checar erros (L190-196).
8. `backend/internal/handlers/statements.go:229-240` (`UpdateInvoiceItem`): salva item, propaga categoria e cria `StatementRule` sem transação e sem checar erros (L234-239).
9. `backend/internal/services/finance/sync.go:38-101` (`SyncMonth`): cria múltiplos `Income` e `Expense` fora de transação.

*Nota positiva:* `UpdateResume` (`resumes.go:106-157`), `DeleteDebtor` (`accounts.go:142-154`), `BatchCreateTransactions` (`transactions.go:54-187`), `ImportarFatura` (`fatura.go:170-238`), `Importar` (`importer.go:90-98`), `Aplicar` (`importer.go:314-400`) e `Desfazer` (`importer.go:407-434`) usam `db.Transaction`.

### [Alto] Ausência de Foreign Keys, índices UNIQUE compostos e CHECK constraints
- Embora `backend/internal/database/database.go:32` execute `PRAGMA foreign_keys = ON;`, várias referências são apenas `*uint` sem constraint de FK no GORM:
  - `Expense.OrigemID` (`models.go:98`), `Expense.TransactionID` (`models.go:103`)
  - `Income.OrigemID` (`models.go:80`)
  - `GoalDeposit.ExpenseID` (`models.go:128`)
  - `CreditCardInvoice.ExpenseID` (`models.go:160`)
  - `AccountingTransaction.CreditCardID` (`accounting.go:42`)
  - `StatementTransaction.ExpenseID` e `IncomeID` (`statement.go:60-61`)
- Faltam `uniqueIndex` compostos para integridade de domínio:
  - `CreditCardInvoice` (`models.go:152, 154`): `(card_id, mes_referencia)` tem apenas índices simples separados.
  - `GoalDeposit` (`models.go:124-125`): `(future_purchase_id, mes_referencia)` sem índice único composto.
  - `Profile.Email` (`models.go:11`): `not null` sem `uniqueIndex`.
- Nenhum model define constraints `CHECK` (ex.: `ValorCentavos >= 0` em `Income` L74, `Quantidade > 0` em `Expense` L90, `DiaRecebimento` entre 1 e 31 em `Income` L77).

### [Médio] Ausência de Soft Deletes
Nenhum model em `backend/internal/models/` utiliza `gorm.DeletedAt` ou flag de inativação; exclusões em `DeleteExpense`, `DeleteIncome`, `DeleteCard`, `DeleteDebtor` e `DeleteProfile` são físicas (`DELETE`), removendo trilha de auditoria financeira.

### [Médio] Queries N+1 e Índices Faltantes
- `backend/internal/handlers/cards.go:27-31` (`ListCards`): consulta faturas dentro do loop de cartões em vez de `Preload`.
- `backend/internal/handlers/cards.go:106-111` (`DeleteCard`) e `expenses.go:191-195` (`DeleteFuturePurchase`): executam `DELETE` dentro de loops.
- `backend/internal/services/finance/sync.go:44-45, 70-71` (`SyncMonth`): executa `Count(&count)` por item recorrente dentro de loops.
- `backend/internal/handlers/transactions.go:68-180` (`BatchCreateTransactions`): dentro do loop parcelas × amigos (L129-151), chama `ObterOuCriarContaAmigo` e `Update` de saldo repetidamente.
- `backend/internal/services/statement/importer.go:330-398, 412-429` e `fatura.go:224-226`: executam `Save`/`Update`/`Delete` por item em loop.
- Índices faltantes: `Expense.DataVencimento` (`models.go:94`, usado em `ORDER BY` em `expenses.go:19` e `summary.go:27`), `Expense.Categoria` e `MetodoCarteira` (`models.go:89, 93`, filtrados em `fatura.go:319`).

---

## 3. Serviços, Concorrência e Duplicação

### [Alto] Configuração SQLite, EventBus e WebSocket
- `backend/internal/database/database.go:24-34`: SQLite aberto sem `PRAGMA journal_mode=WAL`, `busy_timeout` ou `SetMaxOpenConns(1)`, aumentando risco de `SQLITE_BUSY` em escritas concorrentes.
- `backend/internal/services/eventbus/eventbus.go:39, 54-61`: `Subscribe` cria canal com buffer fixo `20`, `Publish` descarta eventos silenciosamente quando o buffer enche e não há `Unsubscribe`/`Close`.
- `backend/internal/services/websocket/hub.go:53-72`: `Broadcast` mantém `RLock` durante `conn.WriteMessage` e fecha conexões falhas sem removê-las de `h.clients`.
- `backend/internal/services/eventbus/worker.go:32-41, 68`: `ReceiptWorker` processa sequencialmente com `time.Sleep(1500 * time.Millisecond)`, sem pool nem `context.Context` para shutdown gracioso.

### [Alto] Erros de banco silenciados em serviços
- `backend/internal/services/accounting/double_entry.go:116, 126, 149`: ignora `.Error` em `First`/`Create`.
- `backend/internal/services/eventbus/worker.go:53, 59, 103, 115`: `w.db.Save(&job)` ignora `.Error`.
- `backend/internal/services/finance/summary.go:68, 70, 96` e `sync.go:24-33, 45, 71`: múltiplas queries ignoram `.Error`.
- `backend/internal/services/statement/importer.go:63-65, 119-139, 337-340, 418-427, 500-502, 512, 520` e `fatura.go:205, 253, 264, 311, 319, 322`: leituras/escritas ignoram `.Error`.

### [Médio] Duplicação de lógica e custo desnecessário
- `backend/internal/handlers/cards.go:199-233` (`syncInvoiceExpense`) vs `backend/internal/services/statement/fatura.go:304-347` (`sincronizarDespesaFatura`): lógica duplicada para sincronizar fatura ↔ despesa, gerando inclusive descrições divergentes (`inv.MesReferencia` vs `mesCurtoPT(inv.MesReferencia)`).
- `backend/internal/handlers/accounts.go:66-75` vs `backend/internal/services/accounting/double_entry.go:131-150`: duplicação do slug `"1.1.05." + slug` e lookup/criação de `Account`.
- `backend/internal/services/exporter/pdf.go:58-76` vs `docx.go:33-54`: montagem duplicada de contatos do `Profile`.
- `backend/internal/services/statement/parser.go:94-100` (`tagOFX`): compila regex (`regexp.MustCompile`) dentro de loop a cada leitura de tag.

---

## 4. Gerenciamento de Estado e Composables no Frontend

- **[Alto] Estado assíncrono e erros incompletos:**
  - `frontend/stores/receipts.ts:19-27` (`fetchDebtors`): engole exceções no `catch` e retorna `[]` silenciosamente.
  - `frontend/stores/finance.ts`: apenas `syncAndFetch` (L174-186) controla `this.loading`; ~25 outras actions não gerenciam `loading` nem `error`. O mesmo ocorre para mutações em `statements.ts`, `profiles.ts` e `resumes.ts`.
  - `frontend/stores/finance.ts:167-170` (`setMonth`): altera `currentMonth` antes do `await syncAndFetch()` sem `AbortController`, gerando risco de race condition em trocas rápidas de mês.
- **[Médio] Organização do Pinia e acoplamento:**
  - `frontend/stores/finance.ts:146-318` atua como "God Store" concentrando 7 subdomínios.
  - `frontend/stores/receipts.ts:13` (`useReceiptStore`) gerencia apenas `debtors` (`/api/accounts/debtors`), sem estado de talões.
  - `frontend/composables/useCarteiras.ts:2, 6` acopla diretamente o composable à `useFinanceStore()`.
  - `frontend/composables/useFinUI.ts:17-21` e `useToast.ts:9` mantêm estado reativo em nível de módulo sem guarda `import.meta.server` (presente apenas em `useScrollLock.ts:6`).
- **[Baixo/Médio] Refetches redundantes:**
  - `frontend/stores/finance.ts:290-305` (`createCategory`, `updateCategory`, `deleteCategory`) chamam `fetchCategories()` seguido de `fetchSummaryOnly()`, sendo que `fetchSummaryOnly` já sobrescreve `this.categories` na L191.
  - Todas as mutações em `finance.ts` refazem `fetchSummaryOnly()` completo, mesmo em toggles simples (`toggleIncome` L195, `toggleExpense` L199).
