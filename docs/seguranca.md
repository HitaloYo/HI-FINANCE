# Auditoria de Segurança (AppSec) — Hi-Finance

Auditoria estática (somente leitura) realizada sobre `backend/` (Go / Fiber / GORM / SQLite) e `frontend/` (Nuxt 3 / Vue 3), alinhada ao OWASP Top 10.

---

## Resumo por Severidade

| # | Severidade | Achado | Localização Principal |
|---|---|---|---|
| 1 | **Crítica** | Ausência total de autenticação e controle de acesso (BOLA/BFLA) | `backend/cmd/server/main.go:48, 59-159` |
| 2 | **Alta** | Upload sem validação de Magic Bytes e serving estático direto (Stored XSS) | `backend/internal/handlers/receipts.go:59-71`, `profiles.go:165-192` |
| 3 | **Alta** | Bind em `0.0.0.0`, ausência de Rate Limiting e Headers de Segurança | `backend/cmd/server/main.go:23, 36-45, 167` |
| 4 | **Média** | Exposição de mensagens de erro internas nas respostas HTTP | `backend/cmd/server/main.go:25-33`, handlers diversos |
| 5 | **Média** | WebSocket sem validação de `Origin` (CSWSH) e `Broadcast` com lock/leak | `backend/internal/handlers/receipts.go:115-131`, `hub.go:53-72` |
| 6 | **Média** | Risco de `panic` por slice out-of-bounds e listagens sem paginação | `backend/internal/handlers/transactions.go:38-40` |
| 7 | **Baixa** | Fallback divergente de `apiBase`, `getFileUrl` aberto e sem CSP | `frontend/composables/useApi.ts:3, 71`, `nuxt.config.ts:16` |

---

## Achados Detalhados

### 1. [Crítica] Ausência total de Autenticação, Autorização e Controle de Acesso (BOLA/BFLA)
- **Localização:** `backend/cmd/server/main.go:48, 59-159` e `backend/internal/handlers/receipts.go:115-131`
- **Evidência:**
  ```go
  app.Static("/uploads", "./uploads") // linha 48
  api := app.Group("/api")            // linha 59 - sem middleware de auth
  profiles := api.Group("/profiles")  // linhas 71-76
  fin := api.Group("/finance")        // linhas 89-147
  txs := api.Group("/transactions")   // linhas 150-151
  accounts := api.Group("/accounts")  // linhas 154-159
  ```
- **Risco (OWASP A01:2021 – Broken Access Control / A07:2021 – Auth Failures):** Qualquer cliente que alcance a API pode listar, criar, alterar ou excluir perfis/currículos (PII), extratos bancários, faturas, despesas, rendas, devedores e acessar arquivos em `/uploads` sem autenticação ou verificação de propriedade.
- **Recomendação:** Implementar middleware de autenticação (JWT ou sessão com cookie `HttpOnly`, `Secure`, `SameSite=Lax/Strict`) em todas as rotas `/api/*` (exceto `/api/health`), associar registros a `user_id`, validar propriedade nas queries (`WHERE id = ? AND user_id = ?`) e substituir `app.Static("/uploads", ...)` por endpoint autenticado.

---

### 2. [Alta] Upload de arquivos sem validação de conteúdo (Magic Bytes) e exposição direta em `/uploads` (Stored XSS)
- **Localização:** `backend/internal/handlers/receipts.go:59-71` e `backend/internal/handlers/profiles.go:165-192`
- **Evidência (`receipts.go:59-67`):**
  ```go
  jobID := uuid.New().String()
  ext := strings.ToLower(filepath.Ext(file.Filename))
  if ext == "" {
      ext = ".jpg"
  }
  saveFileName := fmt.Sprintf("%s%s", jobID, ext)
  savePath := filepath.Join(uploadDir, saveFileName)
  if err := c.SaveFile(file, savePath); err != nil {
  ```
  **Evidência (`profiles.go:166-188`):**
  ```go
  contentType := file.Header.Get("Content-Type")
  ...
  if !extValida {
      extLower := strings.ToLower(filepath.Ext(file.Filename))
      if extLower == ".jpg" || extLower == ".jpeg" || extLower == ".png" || extLower == ".webp" {
          extValida = true
  ```
- **Risco (OWASP A04:2021 – Insecure Design / A03:2021 – Injection / Stored XSS):** `UploadReceipt` aceita qualquer extensão (`.html`, `.svg`, `.js`), e `app.Static("/uploads", "./uploads")` (`main.go:48`) serve esses arquivos diretamente no navegador, viabilizando Stored XSS na origem da API. Em `profiles.go`, a checagem confia no header `Content-Type` enviado pelo cliente ou apenas na extensão, sem verificar magic bytes; arquivos adulterados ainda são passados a `fpdf.ImageOptions` (`backend/internal/services/exporter/pdf.go:31-35`).
- **Recomendação:** Aplicar allowlist estrita de extensões em `UploadReceipt` (`.jpg`, `.jpeg`, `.png`, `.webp`, `.pdf`), inspecionar os primeiros 512 bytes com `http.DetectContentType` e decodificar imagens (`image.DecodeConfig`) antes de persistir. Servir uploads com `Content-Disposition: attachment` e `X-Content-Type-Options: nosniff`.

---

### 3. [Alta] Bind em todas as interfaces (`0.0.0.0`), ausência de Rate Limiting e Headers de Segurança
- **Localização:** `backend/cmd/server/main.go:23, 36-45, 167`
- **Evidência:**
  ```go
  ServerHeader: "Hi-Finance-Fiber", // linha 23
  ...
  app.Use(recover.New())
  app.Use(logger.New(...))
  app.Use(cors.New(...))            // linhas 37-45: sem helmet, sem limiter
  ...
  if err := app.Listen(":" + port); err != nil { // linha 167: bind em 0.0.0.0
  ```
- **Risco (OWASP A05:2021 – Security Misconfiguration):** Escutar em `0.0.0.0:8081` sem auth e sem rate limiting expõe toda a API financeira/PII para qualquer dispositivo da rede local e permite abuso/DoS em endpoints custosos (exportação PDF/DOCX, upload em lote). `ServerHeader` expõe fingerprint do servidor.
- **Recomendação:** Fazer bind padrão em `127.0.0.1:` (configurável via `HOST`), adicionar middlewares `limiter` e `helmet` (`X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy`), e remover `ServerHeader`.

---

### 4. [Média] Exposição de mensagens de erro internas nas respostas HTTP (Information Disclosure)
- **Localização:**
  - `backend/cmd/server/main.go:25-33` (`ErrorHandler` retorna `"error": err.Error()`)
  - `backend/internal/handlers/accounts.go:27, 38, 55, 88, 108, 125, 158`
  - `backend/internal/handlers/transactions.go:29, 191`
  - `backend/internal/handlers/receipts.go:69, 86`
  - `backend/internal/handlers/resumes.go:204, 235`
  - `backend/internal/handlers/profiles.go:201`
- **Evidência (`accounts.go:27`, `transactions.go:191`, `receipts.go:69`):**
  ```go
  "error": "Falha ao consultar plano de contas: " + err.Error(),
  "error": "Falha atômica ao gravar transação contábil: " + txErr.Error(),
  "error": fmt.Sprintf("Falha ao salvar arquivo no disco: %v", err),
  ```
- **Risco (OWASP A05:2021 – Security Misconfiguration):** Expõe caminhos internos de disco, estrutura SQLite/GORM e erros de bibliotecas ao cliente.
- **Recomendação:** Logar `err` completo apenas no servidor (idealmente em JSON estruturado) e retornar mensagens genéricas e seguras na resposta HTTP.

---

### 5. [Média] WebSocket sem verificação de `Origin` (CSWSH) e `Broadcast` com lock durante I/O
- **Localização:** `backend/internal/handlers/receipts.go:115-131` e `backend/internal/services/websocket/hub.go:53-72`
- **Evidência (`hub.go:54-71`):**
  ```go
  h.mu.RLock()
  defer h.mu.RUnlock()
  ...
  for conn := range h.clients {
      if err := conn.WriteMessage(websocket.TextMessage, data); err != nil {
          log.Printf("Aviso: falha ao enviar WebSocket para cliente: %v", err)
          conn.Close()
      }
  }
  ```
- **Risco (OWASP A01 / A05):** `WSHandler` não define `websocket.Config{Origins: ...}` (vulnerável a Cross-Site WebSocket Hijacking quando houver sessão/cookie). `Broadcast` mantém `RLock` durante I/O de rede e fecha conexões com erro sem removê-las de `h.clients`.
- **Recomendação:** Restringir `Origins` no upgrade WebSocket, copiar o snapshot de clientes sob lock, escrever fora do lock com `SetWriteDeadline` e remover conexões falhas do mapa.

---

### 6. [Média] Risco de `panic` por slice out-of-bounds e listagens sem paginação
- **Localização:** `backend/internal/handlers/transactions.go:38-40` e listagens sem `LIMIT` (`profiles.go:28`, `finance.go:106`, `expenses.go:25`, `statements.go:63, 190`)
- **Evidência (`transactions.go:38-40`):**
  ```go
  if req.MesReferencia == "" {
      req.MesReferencia = req.DataTransacao[:7]
  }
  ```
- **Risco (OWASP A04:2021 – Insecure Design):** `req.DataTransacao` com menos de 7 caracteres provoca `panic` (capturado pelo `recover` como 500). Listagens ilimitadas permitem exaustão de memória/CPU com crescimento do banco.
- **Recomendação:** Validar `time.Parse("2006-01-02", req.DataTransacao)` antes de fatiar e adicionar paginação (`limit`/`offset`).

---

### 7. [Baixa] Fallback divergente de `apiBase`, `getFileUrl` sem allowlist e ausência de CSP
- **Localização:** `frontend/composables/useApi.ts:3, 71` e `frontend/nuxt.config.ts:16, 20-32`
- **Evidência (`useApi.ts:3, 71`):**
  ```ts
  const apiBase = config.public.apiBase || 'http://localhost:8080' // nuxt.config.ts usa 8081
  ...
  if (path.startsWith('http://') || path.startsWith('https://')) return path
  ```
- **Risco (OWASP A05):** Fallback `8080` aponta para porta incorreta; `getFileUrl` aceita qualquer URL `http(s)://`; não há `Content-Security-Policy` configurada e Google Fonts são carregadas externamente sem SRI.
- **Recomendação:** Padronizar fallback para `http://localhost:8081`, validar origem em `getFileUrl` e configurar CSP em produção/proxy reverso.

---

## Verificações Positivas e Dependências
- **SQL Injection:** Nenhuma query SQL concatenada foi encontrada; todas as consultas GORM usam placeholders `?` (único `Exec` encontrado é `PRAGMA foreign_keys = ON;` em `backend/internal/database/database.go:32`).
- **XSS / Segredos no Frontend:** Nenhuma ocorrência de `v-html`, `innerHTML`, `outerHTML`, `document.write`, `eval(` ou tokens/chaves hardcoded em `frontend/`.
- **Dependências:** `backend/go.mod:6` usa pseudo-versão de `github.com/fumiama/go-docx` (`v0.0.0-20250506085032-0c30fd09304b`); `frontend/package-lock.json` está presente. Recomenda-se integrar `govulncheck ./...` e `npm audit` no CI.
