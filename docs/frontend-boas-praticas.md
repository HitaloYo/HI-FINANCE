# Boas Práticas Frontend — Nuxt 3 / Vue 3 (Comparativo com Next.js)

> **Esclarecimento de Stack:** O frontend do Hi-Finance **não utiliza Next.js/React**. Conforme `frontend/package.json:12-25` e `frontend/nuxt.config.ts:2-10`, o projeto é construído com **Nuxt 3 (`^3.15.4`) + Vue 3 (`^3.5.13`) + Pinia (`^2.3.1`) + Tailwind CSS (`^3.4.17`)**.  
> Abaixo estão avaliados os pilares equivalentes às boas práticas modernas de Next.js/Web aplicados ao ecossistema Nuxt 3.

---

## 1. Renderização e SSR (`ssr: false`)
- **Achado:** `frontend/nuxt.config.ts:5` define `ssr: false`, operando como **SPA pura (Client-Side Rendering)** em vez de SSR/RSC.
- **Impacto:** O HTML inicial chega vazio até o bundle JS hidratar (`frontend/pages/financeiro/index.vue:122` exibe `"Carregando…"` até `store.summary` carregar), prejudicando FCP/LCP e SEO.
- **Redirecionamento na raiz:** `frontend/pages/index.vue:4` executa `await navigateTo('/financeiro', { replace: true })` apenas no client. O equivalente recomendado em Nuxt é configurar `routeRules: { '/': { redirect: '/financeiro' } }` em `nuxt.config.ts`.

---

## 2. Data Fetching (`useFetch` / `useAsyncData` vs `fetch()` no `onMounted`)
- **Achado:** Nenhuma página usa `useFetch` ou `useAsyncData` (equivalentes Nuxt para deduplicação de payload e SSR). Todas as requisições ocorrem via `fetch()` nativo (`frontend/composables/useApi.ts:13-16`) dentro de `onMounted`:
  - `frontend/layouts/financas.vue:132-136`
  - `frontend/layouts/default.vue:170-172`
  - `frontend/pages/financeiro/index.vue:180-183`
  - `frontend/pages/talent-hub.vue:215-222`
- **Problemas:**
  - Erros silenciados com `.catch(() => {})` (`layouts/financas.vue:135`, `pages/financeiro/index.vue:181`), deixando o usuário sem feedback em falhas de rede.
  - Ausência de timeout (`AbortController`) e deduplicação de requisições em `useApi.ts:13-16`.
  - Fallback divergente: `frontend/nuxt.config.ts:16` usa `'http://localhost:8081'`, enquanto `frontend/composables/useApi.ts:3` usa `'http://localhost:8080'`.

---

## 3. Code Splitting e Dependências Não Utilizadas
- **Positivo:** Roteamento por arquivos em `frontend/pages/**` gera code splitting automático por rota via Vite.
- **Modais sem Lazy Loading:** Modais globais montados nos layouts não usam prefixo `Lazy*` do Nuxt nem `defineAsyncComponent`: `<FinFormsHost />` (`frontend/layouts/financas.vue:70`) e `<ProfileModal />` (`frontend/layouts/default.vue:107-112`).
- **Dependências mortas no `package.json`:** `frontend/package.json:15, 20` declara `chart.js` (`^4.4.8`) e `vue-chartjs` (`^5.3.2`), porém **não há nenhuma importação** de ambos em todo o `frontend/` (os gráficos em `frontend/pages/financeiro/index.vue:96-98, 116` são feitos com `div`s Tailwind).

---

## 4. Otimização de Fontes, Imagens e SEO
- **Fontes bloqueantes:** `frontend/nuxt.config.ts:27-31` carrega Google Fonts (`Inter` e `Plus Jakarta Sans`) via `<link rel="stylesheet">` externo em `app.head.link`, em vez de usar `@nuxt/fonts` ou self-hosting (equivalente a `next/font`).
- **Imagens sem otimização:** `frontend/layouts/default.vue:11-16`, `frontend/pages/talent-hub.vue:7-12` e `frontend/components/talenthub/ProfileModal.vue:23` usam `<img>` nativo sem `width`/`height` intrínsecos (risco de CLS), sem `loading="lazy"` e com `alt="Foto"` genérico.
- **SEO / Metadados por rota:** `frontend/nuxt.config.ts:20-26` define apenas um título estático global (`'Hi-Finance | Gestão Financeira'`). Nenhuma página em `frontend/pages/**` usa `useHead` ou `useSeoMeta`.

---

## 5. TypeScript (`strict` e Tipagem)
- **Configuração permissiva:** `frontend/tsconfig.json:1` estende apenas `./.nuxt/tsconfig.json`. Não há `typescript: { strict: true, typeCheck: true }` em `nuxt.config.ts`, nem script `typecheck` ou `lint` em `frontend/package.json:5-11`.
- **Uso disseminado de `any`:**
  - `frontend/composables/useApi.ts:42, 50, 58` (`data?: any`)
  - `frontend/composables/useFinUI.ts:19, 24` (`payload: any`)
  - `frontend/stores/finance.ts:259` (`saveInvoice(cardId: number, data: any)`)
  - `frontend/pages/financeiro/lancamentos.vue:105` (`original: any`)
  - `frontend/components/fin/forms/Compra.vue:78` e `Reserva.vue:48` (`payload: any`)
  - ~17 blocos `catch (e: any)` espalhados por páginas e formulários (`cartoes.vue`, `ajustes.vue`, `talent-hub.vue`, etc.) em vez de `unknown` com type narrowing.

---

## 6. Acessibilidade (WCAG 2.1) e Ergonomia de UX
- **Pontos positivos:**
  - `frontend/components/fin/ui/Modal.vue:3, 14, 40-44` implementa `role="dialog"`, `aria-modal="true"`, `:aria-label`, botão fechar rotulado e fechamento por `Escape`.
  - Boa cobertura de `aria-label` em filtros (`lancamentos.vue:5-16`), checkboxes (`index.vue:48, 77`), botões de ícone (`ajustes.vue:32-33, 51`, `SeletorMes.vue:3, 8, 10`, `CartoesCarrossel.vue:11, 19, 91-92`) e `role="progressbar"` (`metas.vue:56`).
- **Lacunas encontradas:**
  1. **Modal sem Focus Trap e sem restauração de foco:** `Modal.vue:3-45` não prende o `Tab` dentro do diálogo nem devolve o foco ao elemento acionador ao fechar.
  2. **`div` clicável inacessível por teclado:** `frontend/layouts/default.vue:9` usa `<div @click="openProfileModalEdit">` em vez de `<button>`.
  3. **`<select>` sem rótulo acessível:** `frontend/layouts/default.vue:28-33` não possui `aria-label` nem `<label for>`.
  4. **Linha de tabela clicável sem suporte a teclado:** `frontend/pages/financeiro/lancamentos.vue:42` usa `<tr @click="editar(l)">` sem `tabindex` ou `@keydown.enter`.
  5. **Foco visível ausente em botões:** `frontend/assets/css/main.css:36-47` define `.btn`, `.btn-sec`, `.btn-perigo` e `.btn-icone` sem `focus-visible:ring-*`.
  6. **Inconsistência de diálogo no Talent Hub:** `frontend/pages/talent-hub.vue:176` e `ResumeCard.vue:109` usam `confirm(...)` nativo do navegador, enquanto o módulo financeiro usa `<FinUiConfirmacao />` (`Confirmacao.vue:1-14`).
