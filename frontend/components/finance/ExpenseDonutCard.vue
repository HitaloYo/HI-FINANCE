<template>
  <div class="bg-surface rounded-3xl p-6 sm:p-7 border border-slate-200/80 shadow-bento flex flex-col justify-between">
    <div>
      <div class="flex items-center justify-between mb-4">
        <div>
          <span class="text-xs font-bold text-slate-400 uppercase tracking-wider block">
            Distribuição de Gastos
          </span>
          <h3 class="text-lg font-extrabold text-color4">Despesas por Categoria</h3>
        </div>
      </div>

      <!-- Gráfico Donut -->
      <div v-if="temGastos" class="relative h-48 sm:h-52 my-2 flex items-center justify-center">
        <Doughnut :data="chartData" :options="chartOptions" />
      </div>

      <div v-else class="h-48 flex items-center justify-center text-xs text-slate-400">
        Nenhuma despesa registrada para o mês selecionado.
      </div>

      <!-- Legenda com Valores e Percentuais -->
      <div v-if="temGastos" class="mt-4 space-y-2 border-t border-slate-100 pt-3">
        <div
          v-for="(item, idx) in financeStore.summary?.gastosPorCategoria || []"
          :key="item.categoria"
          class="flex items-center justify-between text-xs"
        >
          <div class="flex items-center gap-2">
            <span
              class="w-2.5 h-2.5 rounded-full"
              :style="{ backgroundColor: getCorCategoria(item, idx) }"
            />
            <span class="font-medium text-color4">{{ formatCategoria(item.categoria) }}</span>
          </div>
          <div class="flex items-center gap-2">
            <span class="font-bold text-color4">{{ formatBRL(item.total) }}</span>
            <span class="text-slate-400 text-[10px]">({{ item.percentual }}%)</span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Doughnut } from 'vue-chartjs'
import {
  Chart as ChartJS,
  Title,
  Tooltip,
  Legend,
  ArcElement,
  CategoryScale
} from 'chart.js'
import { useFinanceStore } from '~/stores/finance'
import { formatBRL } from '~/composables/useFormat'

ChartJS.register(Title, Tooltip, Legend, ArcElement, CategoryScale)

const financeStore = useFinanceStore()

const coresPaleta = [
  '#030d4f', // color4
  '#ffc52c', // color2
  '#fb0c06', // color3
  '#4ade80', // emerald
  '#38bdf8'  // sky
]

function getCorCategoria(item: any, idx: number) {
  if (item?.corHex) return item.corHex
  const cat = financeStore.categories.find(c => c.nome === item?.categoria || c.nome === formatCategoria(item?.categoria || ''))
  if (cat?.corHex) return cat.corHex
  return coresPaleta[idx % coresPaleta.length]
}

function formatCategoria(cat: string) {
  switch (cat) {
    case 'ContaMes':
      return 'Contas Fixas / Recorrentes'
    case 'CompraItem':
      return 'Gastos Avulsos / Compras'
    case 'AssinaturaFixa':
      return 'Assinaturas Fixas'
    default:
      return cat
  }
}

const temGastos = computed(() => {
  return (financeStore.summary?.gastosPorCategoria?.length || 0) > 0
})

const chartData = computed(() => {
  const lista = financeStore.summary?.gastosPorCategoria || []
  return {
    labels: lista.map(c => formatCategoria(c.categoria)),
    datasets: [
      {
        data: lista.map(c => c.total / 100),
        backgroundColor: lista.map((c, i) => getCorCategoria(c, i)),
        borderWidth: 2,
        borderColor: '#ffffff',
        hoverOffset: 4
      }
    ]
  }
})

const chartOptions = {
  responsive: true,
  maintainAspectRatio: false,
  plugins: {
    legend: {
      display: false
    },
    tooltip: {
      callbacks: {
        label: function (context: any) {
          const val = context.parsed * 100
          return ` ${formatBRL(val)}`
        }
      }
    }
  },
  cutout: '72%'
}
</script>
