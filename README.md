# Hi-Finance

Aplicação local de controle financeiro pessoal: saldos por carteira, contas pagas e a pagar, cartões e faturas, metas futuras, gráfico de categorias e **importação de extratos bancários mensais (OFX e CSV)**.

> O módulo **Talent Hub** (currículos) está em stand-by: o código continua no projeto e pode ser acessado em `/talent-hub`, mas não aparece na navegação.

Construído com **Go (Fiber v2, GORM, SQLite sem CGO)** no backend e **Nuxt 3 (Vue 3, TypeScript, Tailwind CSS, Pinia, Chart.js)** no frontend em formato **Bento Grid** estilo Apple / macOS.

---

## 🧭 Estrutura do Projeto

```
Hi-Finance/
├── CONTRATO.md           # Especificação e regras de negócio da aplicação
├── backend/              # API em Go Fiber v2 com SQLite sem CGO
│   ├── cmd/server/       # Servidor principal (porta 8081 / configurável via PORT)
│   ├── cmd/seed/         # Inicializador com perfil inicial
│   ├── internal/models/  # Modelos GORM e tags JSON
│   ├── internal/services/# Motores de exportação (PDF/DOCX) e regras financeiras
│   └── uploads/avatars/  # Armazenamento de fotos de perfis
├── frontend/             # SPA Nuxt 3 com Bento Grid
│   ├── components/       # Componentes Bento, modais e formulários dinâmicos
│   ├── composables/      # Camada de API, formatação de moeda BRL e toasts
│   ├── pages/            # Financeiro (/financeiro) e Talent Hub em stand-by (/talent-hub)
│   └── stores/           # Gerenciamento de estado reativo via Pinia
└── RELATORIOS/           # Registros de auditoria e conformidade técnica
```

---

## 🚀 Como Executar Localmente

### 1. Iniciar o Backend
```bash
cd backend
go mod tidy
go run ./cmd/server
```
A API inicializará em `http://localhost:8081`.

### 2. Iniciar o Frontend
```bash
cd frontend
npm install
npm run dev
```
Acesse a aplicação no navegador em `http://localhost:3000`.

---

## 🎨 Paleta de Cores e Design System

- `color1` (`#e7edea`): Fundo geral e inputs secundários.
- `color2` (`#ffc52c`): Destaques, botões de ação e pílulas ativas.
- `color3` (`#fb0c06`): Despesas, saídas e exclusões.
- `color4` (`#030d4f`): Tipografia primária e títulos escuros.
- `color5` (`#ceecef`): Badges informativos e fundos de destaque.
- `surface` (`#ffffff`): Fundo dos cards internos do Bento Grid.
