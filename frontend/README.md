# RH - DIGITAL | Frontend Nuxt 3

Interface moderna em **Nuxt 3 (Vue 3 Composition API, TypeScript, SPA)** no formato **Bento Grid** estilo Apple / macOS.

---

## 🎨 Design System e Cores

- `color1`: `#e7edea` (Fundo geral e inputs)
- `color2`: `#ffc52c` (Destaques, botões primários e pílula ativa)
- `color3`: `#fb0c06` (Alertas, despesas e exclusões)
- `color4`: `#030d4f` (Tipografia primária e títulos)
- `color5`: `#ceecef` (Cards informativos e badges)
- `surface`: `#ffffff` (Fundo dos cards internos)

---

## 🚀 Como Executar

### Pré-requisitos
- Node.js 18+ (Node 24 instalado).
- Backend em execução na porta 8080 (`http://localhost:8080`).

### 1. Instalar dependências
```bash
cd frontend
npm install
```

### 2. Rodar em desenvolvimento
```bash
npm run dev
```
Acesse a aplicação em `http://localhost:3000`.

### 3. Build de produção
```bash
npm run build
```

---

## 📦 Estrutura de Pastas

```
frontend/
├── app.vue
├── nuxt.config.ts
├── tailwind.config.ts
├── assets/css/main.css
├── components/
│   ├── ToastContainer.vue
│   ├── talenthub/
│   │   ├── ProfileModal.vue
│   │   ├── ResumeCard.vue
│   │   ├── ResumeEditorModal.vue
│   │   ├── EducationFields.vue
│   │   ├── ExperienceFields.vue
│   │   └── SkillFields.vue
│   ├── finance/
│   │   ├── WalletBalanceCard.vue
│   │   ├── FuturePurchasesCard.vue
│   │   ├── ExpenseDonutCard.vue
│   │   ├── IncomesCard.vue
│   │   ├── ExpensesListCard.vue
│   │   ├── IncomeModal.vue
│   │   ├── ExpenseModal.vue
│   │   └── FuturePurchaseModal.vue
│   └── tasks/
│       └── TasksDrawer.vue
├── composables/
│   ├── useApi.ts
│   ├── useFormat.ts
│   └── useToast.ts
├── layouts/
│   └── default.vue
├── pages/
│   ├── index.vue
│   └── financeiro.vue
└── stores/
    ├── profiles.ts
    ├── resumes.ts
    ├── finance.ts
    └── tasks.ts
```
