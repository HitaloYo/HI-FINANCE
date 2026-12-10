<template>
  <section
    v-if="saude"
    class="bg-white border border-slate-200 rounded-lg px-4 py-3 flex flex-col sm:flex-row sm:items-center gap-3 justify-between"
  >
    <div class="flex flex-wrap items-center gap-x-4 gap-y-1.5 text-sm min-w-0">
      <span class="inline-flex items-center gap-1.5 px-2 py-0.5 rounded-md text-xs font-medium shrink-0" :class="estilo.badge">
        <span class="w-1.5 h-1.5 rounded-full" :class="estilo.ponto" />
        Saúde: {{ estilo.rotulo }}
      </span>
      <span v-if="saude.diasRestantes > 0" class="text-slate-700">
        Teto seguro:
        <strong class="text-slate-900"><FinUiValor :centavos="saude.tetoDiarioSeguroCentavos" />/dia</strong>
        <span class="text-xs text-slate-500 ml-1">({{ saude.diasRestantes }}d restantes)</span>
      </span>
      <span class="text-slate-700">
        Sobrevivência:
        <strong class="text-slate-900 tabular-nums">{{ formatarSobrevivencia(saude.mesesSobrevivencia, saude.diasSobrevivencia) }}</strong>
      </span>
      <span v-if="saude.sugestoes.length" class="text-xs text-slate-500">
        {{ saude.sugestoes.length }} {{ saude.sugestoes.length === 1 ? 'sugestão' : 'sugestões' }}
      </span>
    </div>
    <NuxtLink
      to="/financeiro/saude"
      class="btn-sec h-8 shrink-0 transition-[background-color,transform] duration-150 ease-out active:scale-[0.98]"
    >
      Ver análise <ArrowRight class="w-3.5 h-3.5" />
    </NuxtLink>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { ArrowRight } from 'lucide-vue-next'
import type { SaudeFinanceira } from '~/stores/finance'
import { estiloStatusSaude, formatarSobrevivencia } from '~/utils/saudeFormat'

const props = defineProps<{ saude: SaudeFinanceira | null | undefined }>()
const estilo = computed(() => estiloStatusSaude(props.saude?.status || 'atencao'))
</script>
