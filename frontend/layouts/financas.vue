<template>
  <div class="min-h-screen bg-slate-50 font-ui text-slate-900 lg:flex">
    <!-- Barra lateral (desktop) -->
    <aside class="hidden lg:flex lg:flex-col w-56 shrink-0 border-r border-slate-200 bg-white h-screen sticky top-0">
      <div class="h-14 flex items-center px-5 border-b border-slate-200">
        <span class="text-[15px] font-semibold tracking-tight text-brand">Hi-Finance</span>
      </div>
      <nav class="flex-1 p-3 space-y-0.5" aria-label="Seções">
        <NuxtLink
          v-for="item in navegacao"
          :key="item.to"
          :to="item.to"
          class="flex items-center gap-2.5 px-3 h-9 rounded-md text-sm transition-colors"
          :class="ativo(item.to) ? 'bg-brand-soft text-brand font-medium' : 'text-slate-600 hover:bg-slate-100 hover:text-slate-900'"
        >
          <component :is="item.icone" class="w-4 h-4" />
          <span>{{ item.nome }}</span>
          <span v-if="item.to === '/financeiro/contas' && pendentesVencidas > 0" class="ml-auto etiqueta bg-rose-100 text-rose-800">{{ pendentesVencidas }}</span>
        </NuxtLink>
      </nav>
      <div class="p-3 border-t border-slate-200">
        <button type="button" class="w-full flex items-center gap-2.5 px-3 h-9 rounded-md text-sm text-slate-600 hover:bg-slate-100" @click="store.togglePrivacy()">
          <EyeOff v-if="store.hideSensitiveValues" class="w-4 h-4" />
          <Eye v-else class="w-4 h-4" />
          {{ store.hideSensitiveValues ? 'Mostrar valores' : 'Ocultar valores' }}
        </button>
      </div>
    </aside>

    <div class="flex-1 min-w-0 flex flex-col">
      <!-- Barra superior -->
      <header class="sticky top-0 z-30 bg-white border-b border-slate-200">
        <div class="h-14 px-4 lg:px-6 flex items-center gap-3">
          <span class="lg:hidden text-[15px] font-semibold tracking-tight text-brand mr-auto">Hi-Finance</span>
          <h1 class="hidden lg:block text-[15px] font-semibold mr-auto">{{ tituloPagina }}</h1>
          <FinUiSeletorMes />
          <button type="button" class="btn-icone lg:hidden" :aria-label="store.hideSensitiveValues ? 'Mostrar valores' : 'Ocultar valores'" @click="store.togglePrivacy()">
            <EyeOff v-if="store.hideSensitiveValues" class="w-4 h-4" />
            <Eye v-else class="w-4 h-4" />
          </button>
          <div ref="menuRef" class="relative">
            <button type="button" class="btn" :aria-expanded="menuAberto" @click="menuAberto = !menuAberto">
              <Plus class="w-4 h-4" /> <span class="hidden sm:inline">Adicionar</span>
            </button>
            <div v-if="menuAberto" class="absolute right-0 mt-1 w-64 bg-white border border-slate-200 rounded-md shadow-lg py-1 z-40">
              <button v-for="op in opcoesNovo" :key="op.nome" type="button" class="w-full text-left px-3 py-2 hover:bg-slate-50" @click="escolherNovo(op.acao)">
                <span class="block text-sm text-slate-900">{{ op.nome }}</span>
                <span class="block text-xs text-slate-500">{{ op.desc }}</span>
              </button>
            </div>
          </div>
        </div>
        <!-- Navegação (mobile) -->
        <nav class="lg:hidden flex gap-1 px-3 pb-2 overflow-x-auto" aria-label="Seções">
          <NuxtLink
            v-for="item in navegacao"
            :key="item.to"
            :to="item.to"
            class="px-3 h-8 inline-flex items-center rounded-md text-sm whitespace-nowrap"
            :class="ativo(item.to) ? 'bg-brand-soft text-brand font-medium' : 'text-slate-600'"
          >{{ item.nome }}</NuxtLink>
        </nav>
      </header>

      <main class="flex-1 p-4 lg:p-6 max-w-6xl w-full">
        <slot />
      </main>
    </div>

    <FinFormsHost />
    <FinUiConfirmacao />
    <ToastContainer />
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Activity, LayoutGrid, List, CalendarClock, FileUp, CreditCard, Target, Settings, Eye, EyeOff, Plus } from 'lucide-vue-next'
import { useFinanceStore } from '~/stores/finance'
import { useFinUI } from '~/composables/useFinUI'
import { diasAte } from '~/utils/datas'
import ToastContainer from '~/components/ToastContainer.vue'

const store = useFinanceStore()
const ui = useFinUI()
const route = useRoute()
const router = useRouter()

const navegacao = [
  { nome: 'Resumo', to: '/financeiro', icone: LayoutGrid },
  { nome: 'Saúde', to: '/financeiro/saude', icone: Activity },
  { nome: 'Lançamentos', to: '/financeiro/lancamentos', icone: List },
  { nome: 'Contas a pagar', to: '/financeiro/contas', icone: CalendarClock },
  { nome: 'Importar', to: '/financeiro/extratos', icone: FileUp },
  { nome: 'Cartões', to: '/financeiro/cartoes', icone: CreditCard },
  { nome: 'Metas', to: '/financeiro/metas', icone: Target },
  { nome: 'Ajustes', to: '/financeiro/ajustes', icone: Settings }
]

const opcoesNovo = [
  { nome: 'Despesa', desc: 'Conta, compra ou assinatura', acao: 'despesa' },
  { nome: 'Receita', desc: 'Salário, vale ou entrada extra', acao: 'receita' },
  { nome: 'Compra parcelada ou dividida', desc: 'Em até 12x e/ou rachada com outras pessoas', acao: 'compra' },
  { nome: 'Importar extratos e faturas', desc: 'Arquivos OFX ou CSV, vários de uma vez', acao: 'extrato' }
] as const

function ativo(to: string) {
  if (to === '/financeiro') return route.path === '/financeiro' || route.path === '/financeiro/'
  return route.path.startsWith(to)
}

const tituloPagina = computed(() => {
  const item = [...navegacao].reverse().find(n => ativo(n.to))
  return item?.nome ?? 'Hi-Finance'
})

const pendentesVencidas = computed(() =>
  (store.summary?.contasPendentes || []).filter(c => diasAte(c.dataVencimento) < 0).length
)

const menuAberto = ref(false)
const menuRef = ref<HTMLElement | null>(null)
function escolherNovo(acao: string) {
  menuAberto.value = false
  if (acao === 'extrato') router.push('/financeiro/extratos')
  else ui.abrir(acao as any)
}
function cliqueFora(e: MouseEvent) {
  if (menuRef.value && !menuRef.value.contains(e.target as Node)) menuAberto.value = false
}

onMounted(async () => {
  document.addEventListener('click', cliqueFora)
  if (!store.summary) await store.syncAndFetch()
  store.fetchCategories().catch(() => {})
})
onBeforeUnmount(() => document.removeEventListener('click', cliqueFora))
</script>
