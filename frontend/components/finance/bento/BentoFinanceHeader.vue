<template>
  <header class="bg-surface rounded-3xl p-4 sm:p-5 border border-slate-200/80 shadow-bento flex flex-col md:flex-row md:items-center justify-between gap-4">
    <!-- Seletor de Mês à Esquerda -->
    <div class="flex items-center gap-3">
      <div class="w-10 h-10 rounded-2xl bg-color1 flex items-center justify-center text-color4 shrink-0">
        <Calendar class="w-5 h-5 text-color4" />
      </div>
      <div>
        <span class="text-[10px] font-bold text-slate-400 uppercase tracking-wider block">Mês de Referência</span>
        <div class="flex items-center gap-1.5">
          <button
            type="button"
            @click="mudarMes(-1)"
            class="p-1 rounded-full hover:bg-slate-100 text-slate-400 hover:text-color4 transition active:scale-90 cursor-pointer"
            aria-label="Mês anterior"
          >
            <ChevronLeft class="w-4 h-4" />
          </button>
          <span class="text-sm sm:text-base font-extrabold text-color4 min-w-[110px] text-center">
            {{ formatMonthBR(financeStore.currentMonth) }}
          </span>
          <button
            type="button"
            @click="mudarMes(1)"
            class="p-1 rounded-full hover:bg-slate-100 text-slate-400 hover:text-color4 transition active:scale-90 cursor-pointer"
            aria-label="Próximo mês"
          >
            <ChevronRight class="w-4 h-4" />
          </button>
        </div>
      </div>
    </div>

    <!-- Controles à Direita na Ordem Estrita -->
    <div class="flex items-center gap-2 flex-wrap">
      <!-- 1. Alternância: Visão Geral / Por Carteira -->
      <div class="flex items-center p-1 bg-color1/80 border border-slate-200/60 rounded-full gap-1">
        <button
          type="button"
          @click="$emit('update:visao', 'geral')"
          class="px-3 py-1.5 rounded-full text-xs font-semibold transition active:scale-95 cursor-pointer"
          :class="visao === 'geral' ? 'bg-color5 text-color4 border border-cyan-300/70 shadow-2xs' : 'text-slate-600 hover:text-color4'"
        >
          Visão Geral
        </button>
        <button
          type="button"
          @click="$emit('update:visao', 'carteiras')"
          class="px-3 py-1.5 rounded-full text-xs font-semibold transition active:scale-95 cursor-pointer"
          :class="visao === 'carteiras' ? 'bg-color5 text-color4 border border-cyan-300/70 shadow-2xs' : 'text-slate-600 hover:text-color4'"
        >
          Por Carteira
        </button>
      </div>

      <!-- Seletor Compacto de Carteiras (Sempre acessível para origem de dados) -->
      <div class="relative">
        <select
          :value="financeStore.selectedWallet"
          @change="onSelectWallet($event)"
          class="h-9 px-3 pr-7 rounded-full bg-color1/70 hover:bg-color1 border border-slate-200/80 text-xs font-semibold text-color4 outline-none cursor-pointer appearance-none transition focus:border-color5"
          aria-label="Selecionar carteira de origem"
        >
          <option
            v-for="c in listaCarteiras"
            :key="c.id"
            :value="c.id"
          >
            {{ c.nome }}: {{ financeStore.hideSensitiveValues ? '••••' : formatBRL(c.saldo) }}
          </option>
        </select>
        <ChevronDown class="w-3.5 h-3.5 text-slate-400 absolute right-2.5 top-1/2 -translate-y-1/2 pointer-events-none" />
      </div>

      <!-- 2. Botão de Ocultar Valores (Olho) -->
      <button
        type="button"
        @click="financeStore.togglePrivacy()"
        class="w-9 h-9 rounded-full bg-color1 hover:bg-slate-200 border border-slate-200/80 text-color4 flex items-center justify-center transition active:scale-90 cursor-pointer"
        :aria-label="financeStore.hideSensitiveValues ? 'Mostrar valores' : 'Ocultar valores'"
        :title="financeStore.hideSensitiveValues ? 'Mostrar valores' : 'Ocultar valores'"
      >
        <EyeOff v-if="financeStore.hideSensitiveValues" class="w-4 h-4 text-color4" />
        <Eye v-else class="w-4 h-4 text-color4" />
      </button>

      <!-- 3. Botão Cartões (ícone no mobile, com texto no desktop) -->
      <button
        type="button"
        @click="$emit('abrirCartoes')"
        class="h-9 px-3 rounded-full bg-color1 hover:bg-slate-200 border border-slate-200/80 text-color4 text-xs font-semibold flex items-center gap-1.5 transition active:scale-95 cursor-pointer"
        aria-label="Cartões de crédito"
        title="Gerenciar cartões de crédito"
      >
        <CreditCard class="w-4 h-4 text-color4" />
        <span class="hidden md:inline">Cartões</span>
      </button>

      <!-- 4. Botão Configurações (ícone no mobile, com texto no desktop) -->
      <button
        type="button"
        @click="$emit('abrirConfiguracoes')"
        class="h-9 px-3 rounded-full bg-color1 hover:bg-slate-200 border border-slate-200/80 text-color4 text-xs font-semibold flex items-center gap-1.5 transition active:scale-95 cursor-pointer"
        aria-label="Configurações financeiras"
        title="Configurações financeiras"
      >
        <Settings class="w-4 h-4 text-color4" />
        <span class="hidden md:inline">Configurações</span>
      </button>

      <!-- 5. Botão Principal "+ Novo" -->
      <NovoMenu
        @nova-renda="$emit('novaRenda')"
        @nova-despesa="$emit('novaDespesa')"
        @novo-devedor="$emit('novoDevedor')"
      />
    </div>
  </header>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Calendar, ChevronLeft, ChevronRight, ChevronDown, CreditCard, Settings, Eye, EyeOff } from 'lucide-vue-next'
import { useFinanceStore } from '~/stores/finance'
import { formatMonthBR, formatBRL } from '~/composables/useFormat'
import NovoMenu from '~/components/finance/NovoMenu.vue'

defineProps<{
  visao: 'geral' | 'carteiras'
}>()

const emit = defineEmits<{
  (e: 'update:visao', v: 'geral' | 'carteiras'): void
  (e: 'abrirCartoes'): void
  (e: 'abrirConfiguracoes'): void
  (e: 'novaRenda'): void
  (e: 'novaDespesa'): void
  (e: 'novoDevedor'): void
}>()

const financeStore = useFinanceStore()

type CarteiraTipo = 'Livre' | 'VA' | 'VR' | 'VT'

const listaCarteiras = computed(() => {
  const sum = financeStore.summary
  const cfg = financeStore.config
  const itens: { id: CarteiraTipo; nome: string; saldo: number }[] = [
    { id: 'Livre', nome: 'Conta Livre', saldo: sum?.saldoLivre || 0 }
  ]
  if (cfg?.ativaVA) {
    itens.push({ id: 'VA', nome: 'Vale Alimentação', saldo: sum?.saldoVA || 0 })
  }
  if (cfg?.ativaVR) {
    itens.push({ id: 'VR', nome: 'Vale Refeição', saldo: sum?.saldoVR || 0 })
  }
  if (cfg?.ativaVT) {
    itens.push({ id: 'VT', nome: 'Vale Transporte', saldo: sum?.saldoVT || 0 })
  }
  return itens
})

function onSelectWallet(event: Event) {
  const target = event.target as HTMLSelectElement
  financeStore.setWallet(target.value as CarteiraTipo)
}

function mudarMes(delta: number) {
  const [ano, mes] = financeStore.currentMonth.split('-').map(Number)
  const data = new Date(ano, mes - 1 + delta, 1)
  const novoMes = `${data.getFullYear()}-${String(data.getMonth() + 1).padStart(2, '0')}`
  financeStore.setMonth(novoMes)
}
</script>
