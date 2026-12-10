<template>
  <div v-if="s && saude" class="space-y-6">
    <!-- Diagnóstico geral -->
    <section class="bg-white border rounded-lg p-4 flex flex-col sm:flex-row sm:items-center gap-3 justify-between" :class="estilo.borda">
      <div class="space-y-1 min-w-0">
        <div class="flex flex-wrap items-center gap-2">
          <span class="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-md text-xs font-semibold" :class="estilo.badge">
            <span class="w-1.5 h-1.5 rounded-full" :class="estilo.ponto" />
            {{ estilo.rotulo }}
          </span>
          <span class="text-xs text-slate-500 capitalize">{{ nomeMes(s.mesReferencia) }}</span>
        </div>
        <p class="text-sm text-slate-700">{{ saude.resumo }}</p>
      </div>
      <div class="text-left sm:text-right shrink-0">
        <p class="text-xs text-slate-500">Margem líquida do mês</p>
        <p class="text-lg font-semibold tabular-nums" :class="saude.margemLiquidaPct < 0 ? 'text-rose-700' : 'text-slate-900'">
          {{ saude.margemLiquidaPct.toFixed(1).replace('.', ',') }}%
        </p>
      </div>
    </section>

    <!-- 4 KPIs acionáveis (Gitman Cap. 2-3 + Kiyosaki Cap. 2 e 8) -->
    <div class="grid grid-cols-2 lg:grid-cols-4 gap-px bg-slate-200 border border-slate-200 rounded-lg overflow-hidden">
      <div class="bg-white p-4">
        <p class="text-xs text-slate-500">Comprometimento da renda</p>
        <p class="text-xl font-semibold tabular-nums mt-1" :class="saude.comprometimentoRendaPct > 85 ? 'text-rose-700' : saude.comprometimentoRendaPct > 70 ? 'text-amber-700' : 'text-slate-900'">
          {{ saude.comprometimentoRendaPct.toFixed(1).replace('.', ',') }}%
        </p>
        <p class="text-xs text-slate-500 mt-1">
          mês em {{ saude.percentualMesDecorrido.toFixed(0) }}% (dia {{ saude.diasDecorridos }} de {{ saude.diasNoMes }})
        </p>
      </div>

      <div class="bg-white p-4">
        <p class="text-xs text-slate-500">Teto diário seguro</p>
        <p class="text-xl font-semibold mt-1" :class="saude.livreParaGastarCentavos < 0 ? 'text-rose-700' : 'text-slate-900'">
          <FinUiValor :centavos="saude.tetoDiarioSeguroCentavos" /><span class="text-xs font-normal text-slate-500">/dia</span>
        </p>
        <p class="text-xs text-slate-500 mt-1">
          <template v-if="saude.diasRestantes > 0">
            <FinUiValor :centavos="saude.tetoSemanalSeguroCentavos" />/sem · {{ saude.diasRestantes }}d restantes
          </template>
          <template v-else>mês encerrado</template>
        </p>
      </div>

      <div class="bg-white p-4">
        <p class="text-xs text-slate-500">Sobrevivência (Kiyosaki)</p>
        <p class="text-xl font-semibold tabular-nums mt-1" :class="saude.mesesSobrevivencia < 1 ? 'text-rose-700' : saude.mesesSobrevivencia < 3 ? 'text-amber-700' : 'text-emerald-700'">
          {{ saude.mesesSobrevivencia.toFixed(1).replace('.', ',') }} <span class="text-sm font-normal text-slate-500">{{ saude.mesesSobrevivencia >= 1.95 ? 'meses' : 'mês' }}</span>
        </p>
        <p class="text-xs text-slate-500 mt-1">
          {{ saude.diasSobrevivencia }} dias · base <FinUiValor :centavos="saude.mediaDespesas3Meses" />/mês
        </p>
      </div>

      <div class="bg-white p-4">
        <p class="text-xs text-slate-500">Liquidez corrente (Gitman)</p>
        <p class="text-xl font-semibold tabular-nums mt-1" :class="saude.liquidezCorrente < 1 ? 'text-rose-700' : saude.liquidezCorrente < 1.5 ? 'text-amber-700' : 'text-emerald-700'">
          {{ formatarLiquidez(saude.liquidezCorrente) }}
        </p>
        <p class="text-xs text-slate-500 mt-1">
          {{ saude.baseLiquidez === 'pendentes' ? 'cobertura das contas pendentes' : 'cobertura total do mês' }}
        </p>
      </div>
    </div>

    <!-- Orçamento de caixa (Tabela 3.7 Gitman) + Sugestões -->
    <div class="grid lg:grid-cols-5 gap-6 items-start">
      <FinSaudeOrcamento
        class="lg:col-span-3"
        :saude="saude"
        :saldo-anterior="s.saldoAnteriorLivre || 0"
        :saldo-projetado="s.saldoProjetadoLivre"
      />
      <FinSaudeSugestoes
        class="lg:col-span-2"
        :sugestoes="saude.sugestoes || []"
        :ocultar="store.hideSensitiveValues"
      />
    </div>

    <!-- Demonstração de Tamanho Comum (Gitman Cap. 2.6) e Série Temporal (Cap. 2.2) -->
    <FinUiPainel
      titulo="Peso das categorias na renda (Tamanho Comum)"
      subtitulo="Quanto cada categoria da conta corrente consome da sua renda mensal, comparado à média dos últimos 3 meses (Gitman, Cap. 2)."
    >
      <ul v-if="saude.composicaoRenda?.length" class="space-y-3.5">
        <li v-for="c in saude.composicaoRenda" :key="c.categoria">
          <div class="flex flex-wrap items-baseline justify-between gap-2 text-sm">
            <span class="font-medium text-slate-800 truncate">{{ formatCategoriaLabel(c.categoria) }}</span>
            <div class="flex items-baseline gap-2.5 shrink-0">
              <FinUiValor :centavos="c.totalCentavos" class="text-slate-700" />
              <span class="tabular-nums text-xs font-medium text-slate-900 w-12 text-right">
                {{ c.percentualRenda.toFixed(1).replace('.', ',') }}%
              </span>
              <span
                v-if="c.mediaAnteriorCentavos > 0"
                class="tabular-nums text-xs w-24 text-right"
                :class="c.variacaoVsMediaPct > 15 ? 'text-rose-700' : c.variacaoVsMediaPct < -10 ? 'text-emerald-700' : 'text-slate-500'"
              >
                {{ c.variacaoVsMediaPct > 0 ? '+' : '' }}{{ c.variacaoVsMediaPct.toFixed(0) }}% vs média
              </span>
              <span v-else class="text-xs text-slate-400 w-24 text-right">sem histórico</span>
            </div>
          </div>
          <div class="h-1.5 bg-slate-100 rounded mt-1.5 overflow-hidden">
            <div
              class="h-1.5 rounded transition-[width] duration-200 ease-out"
              :style="{ width: Math.min(100, Math.max(2, c.percentualRenda)) + '%', backgroundColor: c.corHex || '#030d4f' }"
            />
          </div>
        </li>
      </ul>
      <FinUiVazio v-else titulo="Sem despesas na conta neste mês" texto="Quando houver lançamentos na conta corrente, o peso sobre a renda aparece aqui." />
    </FinUiPainel>
  </div>
  <div v-else class="text-sm text-slate-500 py-10 text-center">Carregando análise...</div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useFinanceStore } from '~/stores/finance'
import { formatCategoriaLabel } from '~/utils/categoriaLabel'
import { nomeMes } from '~/utils/datas'
import { estiloStatusSaude, formatarLiquidez } from '~/utils/saudeFormat'

definePageMeta({ layout: 'financas' })

const store = useFinanceStore()
const s = computed(() => store.summary)
const saude = computed(() => s.value?.saude || null)
const estilo = computed(() => estiloStatusSaude(saude.value?.status || 'atencao'))
</script>
