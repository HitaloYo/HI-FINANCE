<template>
  <div class="bg-surface rounded-3xl p-6 sm:p-7 border border-slate-200/80 shadow-bento flex flex-col justify-between">
    <div>
      <!-- Topo: Título, Botão de Privacidade e Seletor Horizontal de Carteiras -->
      <div class="flex items-center justify-between gap-3 mb-5">
        <div class="flex items-center gap-2.5">
          <span class="text-xs font-bold text-slate-400 uppercase tracking-wider">
            Saldos & Carteiras
          </span>
          <button
            @click="financeStore.togglePrivacy()"
            class="p-2 rounded-2xl bg-color1 hover:bg-color2/30 border border-slate-200/90 text-color4 shadow-2xs hover:shadow-xs transition active:scale-90 flex items-center justify-center cursor-pointer"
            :title="financeStore.hideSensitiveValues ? 'Mostrar valores sensíveis' : 'Ocultar valores por privacidade'"
          >
            <EyeOff v-if="financeStore.hideSensitiveValues" class="w-5 h-5 text-color4" />
            <Eye v-else class="w-5 h-5 text-color4" />
          </button>
        </div>

        <!-- Seletor Horizontal de Carteiras (Segmented Control Horizontal) -->
        <div class="flex items-center p-1 bg-color1/80 border border-slate-200/60 rounded-full gap-1 shadow-2xs">
          <button
            v-for="w in carteirasDisponiveis"
            :key="w"
            @click="financeStore.setWallet(w)"
            class="px-3.5 py-1.5 rounded-full text-xs font-extrabold transition text-center active:scale-95 cursor-pointer"
            :class="financeStore.selectedWallet === w ? 'bg-color2 text-color4 shadow-xs' : 'text-slate-600 hover:text-color4 hover:bg-white/60'"
          >
            {{ w }}
          </button>
        </div>
      </div>

      <!-- Saldo da Carteira Ativa -->
      <div class="space-y-1 mb-6">
        <p class="text-xs font-semibold text-slate-500">
          Saldo Disponível ({{ financeStore.selectedWallet }})
        </p>
        <h2 class="text-3xl sm:text-4xl font-extrabold text-color4 tracking-tight">
          {{ financeStore.hideSensitiveValues ? '••••••••' : formatBRL(saldoAtivoCarteira) }}
        </h2>
      </div>

      <!-- Métricas Complementares em Mini-Cards Bento -->
      <div class="grid grid-cols-2 gap-3 mb-6">
        <div class="p-3.5 rounded-2xl bg-color1/50 border border-slate-200/50">
          <span class="text-[11px] font-bold text-slate-400 block mb-1">Saldo Projetado</span>
          <span class="text-sm sm:text-base font-extrabold text-color4">
            {{ financeStore.hideSensitiveValues ? '••••••••' : formatBRL(saldoProjetadoCarteira) }}
          </span>
        </div>

        <div class="p-3.5 rounded-2xl bg-color5/60 border border-cyan-200/60">
          <span class="text-[11px] font-bold text-cyan-900 block mb-1">Sobra Mensal Livre</span>
          <span class="text-sm sm:text-base font-extrabold text-color4">
            {{ financeStore.hideSensitiveValues ? '••••••••' : formatBRL(financeStore.summary?.sobraMensalLivre || 0) }}
          </span>
        </div>
      </div>
    </div>

    <!-- Botões de Ação em Pílula -->
    <div class="flex items-center gap-2 pt-4 border-t border-slate-100">
      <button
        @click="$emit('novaRenda')"
        class="flex-1 py-2.5 px-4 rounded-full bg-color2 hover:bg-amber-400 text-color4 font-bold text-xs flex items-center justify-center gap-1.5 shadow-sm transition active:scale-95"
      >
        <Plus class="w-4 h-4" />
        <span>Nova Renda</span>
      </button>

      <button
        @click="$emit('novaDespesa')"
        class="flex-1 py-2.5 px-4 rounded-full bg-color4 hover:bg-opacity-90 text-white font-bold text-xs flex items-center justify-center gap-1.5 shadow-sm transition active:scale-95"
      >
        <Minus class="w-4 h-4 text-color2" />
        <span>Nova Despesa</span>
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, watch } from 'vue'
import { Plus, Minus, Eye, EyeOff } from 'lucide-vue-next'
import { useFinanceStore } from '~/stores/finance'
import { formatBRL } from '~/composables/useFormat'

defineEmits<{
  (e: 'novaRenda'): void
  (e: 'novaDespesa'): void
}>()

const financeStore = useFinanceStore()

const carteirasDisponiveis = computed(() => {
  const lista: ('Livre' | 'VA' | 'VR' | 'VT')[] = ['Livre']
  const cfg = financeStore.config
  if (cfg?.ativaVA) lista.push('VA')
  if (cfg?.ativaVR) lista.push('VR')
  if (cfg?.ativaVT) lista.push('VT')
  return lista
})

watch(carteirasDisponiveis, (novas) => {
  if (!novas.includes(financeStore.selectedWallet)) {
    financeStore.setWallet('Livre')
  }
}, { immediate: true })

const saldoAtivoCarteira = computed(() => {
  if (!financeStore.summary) return 0
  switch (financeStore.selectedWallet) {
    case 'VA':
      return financeStore.summary.saldoVA
    case 'VR':
      return financeStore.summary.saldoVR
    case 'VT':
      return financeStore.summary.saldoVT
    default:
      return financeStore.summary.saldoLivre
  }
})

const saldoProjetadoCarteira = computed(() => {
  if (!financeStore.summary) return 0
  switch (financeStore.selectedWallet) {
    case 'VA':
      return financeStore.summary.saldoVA
    case 'VR':
      return financeStore.summary.saldoVR
    case 'VT':
      return financeStore.summary.saldoVT
    default:
      return financeStore.summary.saldoProjetadoLivre
  }
})
</script>
