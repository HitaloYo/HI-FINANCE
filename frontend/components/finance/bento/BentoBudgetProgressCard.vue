<template>
  <div class="bg-surface rounded-3xl p-5 sm:p-6 border border-slate-200/80 shadow-bento flex flex-col justify-between h-full">
    <div>
      <!-- Topo: Título Limpo -->
      <div class="flex items-center justify-between pb-2 border-b border-slate-100 mb-3">
        <h3 class="text-base font-extrabold text-color4">Gastos por categoria</h3>
        <span v-if="categoriasComProgresso.length > 0" class="text-xs font-semibold text-slate-400">
          {{ categoriasComProgresso.length }} {{ categoriasComProgresso.length === 1 ? 'categoria' : 'categorias' }}
        </span>
      </div>

      <!-- Lista de Categorias com Altura Natural -->
      <div class="space-y-3 max-h-[320px] overflow-y-auto pr-1 scrollbar-thin">
        <div
          v-for="cat in categoriasComProgresso"
          :key="cat.nomeOriginal"
          class="space-y-1.5"
        >
          <!-- Cabeçalho da Linha: Nome Amigável e Valor -->
          <div class="flex items-center justify-between text-xs font-semibold">
            <span class="text-color4 truncate">{{ cat.nomeFormatado }}</span>
            <div class="flex items-center gap-1.5 text-right shrink-0">
              <span class="text-color4 font-bold">{{ formatBRL(cat.gastoCentavos) }}</span>
              <span class="text-[10px] text-slate-400">({{ cat.percentual }}%)</span>
            </div>
          </div>

          <!-- Barra de Progresso com Cor Única de Saída (#fb0c06) -->
          <div class="w-full h-2 rounded-full bg-color1 overflow-hidden">
            <div
              class="h-full rounded-full bg-color3 transition-all duration-500"
              :style="{ width: `${Math.min(cat.percentual, 100)}%` }"
            />
          </div>
        </div>

        <!-- Estado Vazio -->
        <EstadoVazio
          v-if="categoriasComProgresso.length === 0"
          mensagem="Nenhuma despesa registrada neste mês"
        />
      </div>
    </div>

    <!-- Rodapé: Total Geral de Gastos -->
    <div v-if="categoriasComProgresso.length > 0" class="pt-3 border-t border-slate-100 flex items-center justify-between text-xs mt-3">
      <span class="font-semibold text-slate-400">Total de saídas:</span>
      <span class="font-extrabold text-color3 text-sm">
        {{ formatBRL(financeStore.summary?.totalDespesasMes || 0) }}
      </span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useFinanceStore } from '~/stores/finance'
import { formatBRL } from '~/composables/useFormat'
import { formatCategoriaLabel } from '~/utils/categoriaLabel'
import EstadoVazio from '~/components/finance/EstadoVazio.vue'

const financeStore = useFinanceStore()

const categoriasComProgresso = computed(() => {
  const sum = financeStore.summary
  if (!sum || !sum.gastosPorCategoria || sum.gastosPorCategoria.length === 0) {
    return []
  }

  return sum.gastosPorCategoria.map((gc) => {
    return {
      nomeOriginal: gc.categoria,
      nomeFormatado: formatCategoriaLabel(gc.categoria),
      gastoCentavos: gc.total,
      percentual: gc.percentual
    }
  })
})
</script>
