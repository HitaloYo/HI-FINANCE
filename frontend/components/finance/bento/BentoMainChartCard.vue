<template>
  <div class="bg-surface rounded-3xl p-6 sm:p-7 border border-slate-200/80 shadow-bento flex flex-col justify-between space-y-6">
    <!-- Linha de Métricas Centrais -->
    <div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
      <!-- 1. Saldo Disponível -->
      <div class="p-4 rounded-2xl bg-color1/50 border border-slate-200/60 flex flex-col justify-between">
        <span class="text-xs font-semibold text-slate-500 block">Saldo disponível</span>
        <h3 class="text-2xl sm:text-3xl font-extrabold text-color4 tracking-tight my-1">
          {{ financeStore.hideSensitiveValues ? '••••••••' : formatBRL(saldoDisponivel) }}
        </h3>
        <span class="text-[11px] text-slate-400">Saldo atual consolidado</span>
      </div>

      <!-- 2. Sobra Mensal Prevista -->
      <div class="p-4 rounded-2xl bg-color5/50 border border-cyan-200/60 flex flex-col justify-between">
        <span class="text-xs font-semibold text-color4 block">Sobra mensal prevista</span>
        <h3 class="text-2xl sm:text-3xl font-extrabold text-color4 tracking-tight my-1">
          {{ financeStore.hideSensitiveValues ? '••••••••' : formatBRL(financeStore.summary?.sobraMensalLivre || 0) }}
        </h3>
        <span class="text-[11px] text-slate-500">
          {{ sobraPositiva ? 'Superávit no período' : 'Déficit no período' }}
        </span>
      </div>

      <!-- 3. Saldo Projetado -->
      <div class="p-4 rounded-2xl bg-white border border-slate-200/80 flex flex-col justify-between">
        <span class="text-xs font-semibold text-slate-500 block">Saldo projetado</span>
        <h3 class="text-2xl sm:text-3xl font-extrabold text-color4 tracking-tight my-1">
          {{ financeStore.hideSensitiveValues ? '••••••••' : formatBRL(financeStore.summary?.saldoProjetadoLivre || 0) }}
        </h3>
        <span class="text-[11px] text-slate-400">Estimado no fim do mês</span>
      </div>
    </div>

    <!-- Área Gráfica de Fluxo Mensal -->
    <div class="pt-2">
      <!-- Título e Legenda Discreta na Mesma Linha -->
      <div class="flex items-center justify-between mb-3">
        <h4 class="text-sm font-bold text-color4">
          {{ visao === 'geral' ? 'Fluxo mensal' : 'Distribuição por carteira' }}
        </h4>

        <!-- Legenda com ponto colorido e texto neutro (apenas se houver dados) -->
        <div v-if="temMovimentacoes" class="flex items-center gap-4 text-xs text-slate-500">
          <template v-if="visao === 'geral'">
            <span class="flex items-center gap-1.5">
              <span class="w-2 h-2 rounded-full bg-emerald-500" />
              <span>Entradas</span>
            </span>
            <span class="flex items-center gap-1.5">
              <span class="w-2 h-2 rounded-full bg-color3" />
              <span>Saídas</span>
            </span>
          </template>
          <template v-else>
            <span class="flex items-center gap-1.5">
              <span class="w-2 h-2 rounded-full bg-color4" />
              <span>Saldo por carteira</span>
            </span>
          </template>
        </div>
      </div>

      <!-- Gráfico ou Estado Vazio Sem Eixos -->
      <div class="relative h-44 sm:h-52 w-full flex items-center justify-center">
        <div v-if="!temMovimentacoes" class="w-full flex items-center justify-center">
          <EstadoVazio mensagem="Sem movimentações neste mês" />
        </div>
        <Bar v-else :data="chartData" :options="chartOptions" />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Bar } from 'vue-chartjs'
import {
  Chart as ChartJS,
  Title,
  Tooltip,
  Legend,
  BarElement,
  CategoryScale,
  LinearScale
} from 'chart.js'
import { useFinanceStore } from '~/stores/finance'
import { formatBRL } from '~/composables/useFormat'
import EstadoVazio from '~/components/finance/EstadoVazio.vue'

ChartJS.register(Title, Tooltip, Legend, BarElement, CategoryScale, LinearScale)

const props = withDefaults(
  defineProps<{
    visao?: 'geral' | 'carteiras'
  }>(),
  {
    visao: 'geral'
  }
)

const financeStore = useFinanceStore()

const saldoDisponivel = computed(() => {
  return financeStore.summary?.saldoLivre || 0
})

const sobraPositiva = computed(() => {
  return (financeStore.summary?.sobraMensalLivre || 0) >= 0
})

const totalEntradasCentavos = computed(() => financeStore.summary?.totalRendasMes || 0)
const totalSaidasCentavos = computed(() => financeStore.summary?.totalDespesasMes || 0)

const temMovimentacoes = computed(() => {
  if (props.visao === 'geral') {
    return totalEntradasCentavos.value > 0 || totalSaidasCentavos.value > 0
  }
  const sum = financeStore.summary
  return (sum?.saldoLivre || 0) > 0 || (sum?.saldoVA || 0) > 0 || (sum?.saldoVR || 0) > 0 || (sum?.saldoVT || 0) > 0
})

const chartData = computed(() => {
  if (props.visao === 'geral') {
    return {
      labels: ['Mês atual'],
      datasets: [
        {
          label: 'Entradas',
          backgroundColor: '#10b981',
          borderRadius: 8,
          data: [totalEntradasCentavos.value / 100],
          barPercentage: 0.4
        },
        {
          label: 'Saídas',
          backgroundColor: '#fb0c06',
          borderRadius: 8,
          data: [totalSaidasCentavos.value / 100],
          barPercentage: 0.4
        }
      ]
    }
  }

  const sum = financeStore.summary
  return {
    labels: ['Conta Livre', 'Vale Alimentação', 'Vale Refeição', 'Vale Transporte'],
    datasets: [
      {
        label: 'Saldo',
        backgroundColor: '#030d4f',
        borderRadius: 8,
        data: [
          (sum?.saldoLivre || 0) / 100,
          (sum?.saldoVA || 0) / 100,
          (sum?.saldoVR || 0) / 100,
          (sum?.saldoVT || 0) / 100
        ],
        barPercentage: 0.5
      }
    ]
  }
})

const chartOptions = {
  responsive: true,
  maintainAspectRatio: false,
  plugins: {
    legend: { display: false },
    tooltip: {
      callbacks: {
        label: (ctx: any) => `R$ ${Number(ctx.raw).toLocaleString('pt-BR', { minimumFractionDigits: 2 })}`
      }
    }
  },
  scales: {
    x: { grid: { display: false } },
    y: {
      grid: { color: '#f1f5f9' },
      ticks: {
        callback: (val: any) => `R$ ${val}`
      }
    }
  }
}
</script>
