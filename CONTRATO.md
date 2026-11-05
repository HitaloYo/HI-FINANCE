# CONTRATO COMPARTILHADO: RH - DIGITAL

## 1. Metadados do Projeto
- **Nome do Projeto:** RH - DIGITAL
- **Objetivo:** Aplicação local com três módulos: Talent Hub (perfis e currículos com exportação PDF/DOCX), Financeiro e Planejamento, e Lista de Afazeres.
- **Ambiente de Execução:** Localhost, uso pessoal, um único usuário, sem autenticação.
- **Política de Dados:** Todos os dados vêm do SQLite (`rh_digital.db`). Nenhum dado fixo no frontend. Dados de exemplo apenas via comando opcional de seed (`go run ./cmd/seed`).
- **Idioma:** Código e identificadores conforme este contrato; textos da interface e documentação em português do Brasil.

---

## 2. Stack Tecnológica

### Backend
- **Linguagem:** Go 1.21+
- **Framework:** Fiber v2 (`github.com/gofiber/fiber/v2`)
- **ORM:** GORM (`gorm.io/gorm`)
- **Banco de Dados:** SQLite sem CGO via `github.com/glebarez/sqlite`, arquivo `rh_digital.db`
- **Exportação PDF:** `github.com/go-pdf/fpdf`
- **Exportação DOCX:** `github.com/fumiama/go-docx` (DOCX nativo e editável)
- **Porta:** 8080
- **CORS:** `http://localhost:3000`

### Frontend
- **Framework:** Nuxt 3 (Vue 3 Composition API, TypeScript)
- **Modo de Renderização:** SPA (`ssr: false`)
- **Estilização:** Tailwind CSS
- **Ícones:** `lucide-vue-next`
- **Gráficos:** Chart.js com `vue-chartjs` (gráfico Donut)
- **Gerenciamento de Estado:** Pinia sincronizado com a API
- **Porta:** 3000

---

## 3. Estrutura de Diretórios
```
rh-digital/
├── CONTRATO.md
├── backend/
│   ├── cmd/server/main.go
│   ├── cmd/seed/main.go
│   ├── internal/models/
│   ├── internal/database/
│   ├── internal/handlers/
│   ├── internal/services/exporter/      (pdf.go, docx.go)
│   ├── internal/services/finance/       (saldos, sync de mês, viabilidade)
│   └── uploads/avatars/
└── frontend/
    ├── nuxt.config.ts
    ├── tailwind.config.ts
    └── stores/ composables/ components/ pages/ layouts/
```

---

## 4. Convenções de API
- Prefixo `/api`. Campos JSON em camelCase (ex.: `nomeCompleto`, `mesReferencia`).
- Datas de calendário como string `YYYY-MM-DD`. Mês de referência como `YYYY-MM`.
- Valores monetários armazenados e trafegados em centavos (`int64`), nunca float. O frontend formata para R$.
- Erros no formato `{"error": "mensagem legível"}` com status correto: 400 validação, 404 não encontrado, 500 interno.
- Validação nos handlers: campos obrigatórios, valores maiores ou iguais a zero, enums válidos.
- Atualização de currículo e exclusões em cascata dentro de transação.
- Upload de foto: apenas `image/jpeg`, `image/png`, `image/webp`; máximo 5 MB; nome gerado (UUID); servida em `/uploads/avatars/{arquivo}`. Ao trocar a foto ou excluir o perfil, apagar o arquivo antigo do disco.

---

## 5. Modelos de Dados (SQLite / GORM)

### Módulo Talent Hub
- **Profile:** `ID`, `NomeCompleto`, `Email`, `Telefone`, `LinkedIn`, `GitHub`, `Cidade`, `FotoURL`, `CreatedAt`, `UpdatedAt`.
  - Relação: HasMany `Resume` (CASCADE).
- **Resume:** `ID`, `ProfileID`, `TituloCurriculo`, `ResumoProfissional` (text), `CreatedAt`, `UpdatedAt`.
  - Relação: HasMany `Education`, `Experience`, `Skill` (CASCADE).
- **Education:** `ID`, `ResumeID`, `Instituicao`, `Curso`, `Nivel` (`Tecnico` | `Superior` | `PosGraduacao`), `DataInicio`, `DataConclusaoOuPrevisao`, `EmAndamento` (bool).
- **Experience:** `ID`, `ResumeID`, `Empresa`, `Cargo`, `DataInicio`, `DataFim`, `Atual` (bool), `DescricaoAtividades` (text).
- **Skill:** `ID`, `ResumeID`, `Nome`, `Tipo` (`HardSkill` | `SoftSkill`), `Nivel` (`Basico` | `Intermediario` | `Avancado`).

### Módulo Financeiro
- **Income:** `ID`, `Descricao`, `ValorCentavos`, `Tipo` (`Fixa` | `Avulsa`), `CategoriaCarteira` (`Salario` | `VA` | `VR` | `VT` | `Extra`), `DiaRecebimento` (1-31), `MesReferencia` (`YYYY-MM`), `Recebido` (bool), `OrigemID` (nullable: id da renda fixa que gerou este registro).
- **Expense:** `ID`, `Descricao`, `Categoria` (`ContaMes` | `CompraItem` | `AssinaturaFixa`), `Quantidade` (default 1), `ValorUnitarioCentavos`, `ValorTotalCentavos` (calculado no backend = Quantidade x ValorUnitario), `MetodoCarteira` (`Livre` | `VA` | `VR` | `VT`), `DataVencimento` (`YYYY-MM-DD`), `MesReferencia` (`YYYY-MM`), `Quitada` (bool), `RecorrenteMensal` (bool), `OrigemID` (nullable).
- **FuturePurchase:** `ID`, `ItemDesejado`, `CustoTotalEstimadoCentavos`, `ValorJaReservadoCentavos`, `PrazoDesejado` (`YYYY-MM`, opcional), `Prioridade` (`Alta` | `Media` | `Baixa`), `CreatedAt`.

### Módulo Tasks
- **Task:** `ID`, `Titulo`, `Concluida` (bool), `CreatedAt`.

---

## 6. Regras Financeiras
1. **Saldo por carteira:** Saldo da carteira no mês M = soma das Rendas da carteira com `Recebido=true` no mês M menos soma das Despesas da carteira com `Quitada=true` no mês M. Carteiras: Livre (rendas Salario e Extra; despesas Livre), VA, VR e VT.
2. **Saldo ativo geral:** É o saldo Livre. VA, VR e VT são exibidos separadamente e não entram no saldo livre.
3. **Saldo projetado:** Mesma conta do saldo, incluindo itens ainda pendentes (previsto para o fim do mês).
4. **Sobra mensal livre:** Rendas Livres do mês (recebidas e previstas) menos despesas Livres do mês (quitadas e pendentes).
5. **Viabilidade de compra futura:**
   - `faltante = custoEstimado - valorJaReservado`
   - `mesesRestantes = meses entre o mês atual e PrazoDesejado (mínimo 1; sem prazo, usar 1 e sinalizar "sem prazo")`
   - `poupancaMensalNecessaria = faltante / mesesRestantes`
   - `cabeNoBolso = poupancaMensalNecessaria <= sobraMensalLivre`
   - Retornar também `percentualReservado`.
6. **Sync de mês:**
   - `POST /api/finance/sync-month?month=YYYY-MM` deve ser idempotente.
   - Para cada Renda Fixa e Despesa RecorrenteMensal do mês anterior mais recente, criar o registro no mês pedido somente se ainda não existir (checar OrigemID + MesReferencia).
   - Novos registros nascem com `Recebido=false` ou `Quitada=false`.
7. **Gráfico Donut:** Soma das despesas do mês agrupadas por Categoria (e, no detalhe, por carteira), com percentual.
8. **Barras de progresso de renda:** `recebido / previsto`, por renda e por categoria.

---

## 7. Design System
- **Paleta de Cores:**
  - `color1`: `#e7edea` (Fundo geral e fundo de inputs e cards secundários)
  - `color2`: `#ffc52c` (Destaques, pílula ativa, barras de progresso, botões de ação e edição)
  - `color3`: `#fb0c06` (Alertas, pendente ou inadimplente, saídas financeiras e botões de exclusão)
  - `color4`: `#030d4f` (Tipografia primária, títulos, botões primários escuros)
  - `color5`: `#ceecef` (Cards de destaque secundário, badges informativos e fundos de gráficos)
  - `surface`: `#ffffff` (Fundo padrão dos cards internos do Bento Grid)
- **Estilo:** Apple / macOS moderno em Bento Grid com `rounded-3xl`, sombras suaves, `gap-6`, `p-6`, seletores em pílulas (`rounded-full`).
