<template>
  <FinUiPainel
    titulo="Orçamento de caixa do mês"
    subtitulo="Baseado no orçamento de caixa (Gitman, Cap. 3) e no princípio Pague-se primeiro (Kiyosaki, Cap. 8)."
  >
    <template #acoes>
      <button
        type="button"
        class="btn-sec h-8 transition-[background-color,transform] duration-150 ease-out active:scale-[0.98]"
        @click="editando = !editando"
      >
        <SlidersHorizontal class="w-3.5 h-3.5" /> {{ editando ? 'Fechar' : 'Metas' }}
      </button>
    </template>

    <form
      v-if="editando"
      class="mb-4 p-3 rounded-md bg-slate-50 border border-slate-200 grid sm:grid-cols-3 gap-3 items-end"
      @submit.prevent="salvar"
    >
      <div>
        <label class="rotulo text-xs" for="cfg-meta-pct">Pague-se primeiro (%)</label>
        <input id="cfg-meta-pct" v-model.number="metaPct" type="number" min="0" max="80" class="campo h-8 text-sm" />
      </div>
      <div>
        <label class="rotulo text-xs" for="cfg-saldo-min">Saldo mínimo de caixa</label>
        <FinUiCampoValor id="cfg-saldo-min" v-model="saldoMin" />
      </div>
      <div class="flex gap-2">
        <button
          type="submit"
          class="btn h-8 flex-1 transition-[background-color,transform] duration-150 ease-out active:scale-[0.98]"
          :disabled="salvando"
        >
          {{ salvando ? 'Salvando...' : 'Aplicar' }}
        </button>
      </div>
      <p class="sm:col-span-3 text-xs text-slate-500">
        Deixe o saldo mínimo em R$ 0,00 para usar o piso automático (25% do custo mensal, mínimo de R$ 500,00).
      </p>
    </form>

    <dl class="divide-y divide-slate-100 text-sm">
      <div class="flex justify-between py-2">
        <dt class="text-slate-600">Saldo inicial (mês anterior)</dt>
        <dd class="font-medium"><FinUiValor :centavos="saldoAnterior" /></dd>
      </div>
      <div class="flex justify-between py-2">
        <dt class="text-slate-600">(+) Recebimentos da conta</dt>
        <dd class="font-medium"><FinUiValor :centavos="saude.recebimentosLivreCentavos" sinal tipo="entrada" /></dd>
      </div>
      <div class="flex justify-between py-2">
        <dt class="text-slate-600">(-) Desembolsos previstos e pagos</dt>
        <dd class="font-medium"><FinUiValor :centavos="saude.desembolsosLivreCentavos" sinal tipo="saida" /></dd>
      </div>
      <div class="flex justify-between py-2.5 bg-slate-50/80 -mx-4 px-4">
        <dt class="font-medium text-slate-900">(=) Saldo final projetado</dt>
        <dd class="font-semibold" :class="saldoProjetado < 0 ? 'text-rose-700' : 'text-slate-900'">
          <FinUiValor :centavos="saldoProjetado" />
        </dd>
      </div>
      <div class="flex justify-between py-2">
        <dt class="text-slate-600">
          (-) Saldo mínimo de caixa
          <span v-if="saude.saldoMinimoAutomatico" class="text-xs text-slate-400">(piso automático)</span>
        </dt>
        <dd class="text-slate-700"><FinUiValor :centavos="saude.saldoMinimoCaixaCentavos" /></dd>
      </div>
      <div class="flex justify-between py-2.5">
        <dt class="font-medium text-slate-800">
          (=) {{ saude.excedenteCaixaCentavos >= 0 ? 'Excedente de caixa' : 'Déficit abaixo do mínimo' }}
        </dt>
        <dd class="font-semibold" :class="saude.excedenteCaixaCentavos < 0 ? 'text-rose-700' : 'text-emerald-700'">
          <FinUiValor :centavos="saude.excedenteCaixaCentavos" sinal />
        </dd>
      </div>
      <div class="flex justify-between py-2">
        <dt class="text-slate-600">
          (-) Meta Pague-se primeiro ({{ saude.metaPoupancaPercentual }}%)
          <span v-if="saude.aportadoMesCentavos > 0" class="text-xs text-emerald-700">
            (<FinUiValor :centavos="saude.aportadoMesCentavos" /> já aportados)
          </span>
        </dt>
        <dd class="text-slate-700"><FinUiValor :centavos="faltaAportar" /></dd>
      </div>
      <div class="flex justify-between py-2.5 bg-slate-50/80 -mx-4 px-4 rounded-b-md">
        <dt class="font-medium text-slate-900">(=) Margem livre para novos gastos</dt>
        <dd class="font-semibold" :class="saude.livreParaGastarCentavos < 0 ? 'text-rose-700' : 'text-brand'">
          <FinUiValor :centavos="saude.livreParaGastarCentavos" />
        </dd>
      </div>
    </dl>
  </FinUiPainel>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { SlidersHorizontal } from 'lucide-vue-next'
import { useFinanceStore, type SaudeFinanceira } from '~/stores/finance'
import { useToast } from '~/composables/useToast'

const props = defineProps<{
  saude: SaudeFinanceira
  saldoAnterior: number
  saldoProjetado: number
}>()

const store = useFinanceStore()
const toast = useToast()

const editando = ref(false)
const salvando = ref(false)
const metaPct = ref(props.saude.metaPoupancaPercentual)
const saldoMin = ref(store.config.saldoMinimoCaixaCentavos || 0)

watch(() => props.saude, (s) => {
  metaPct.value = s.metaPoupancaPercentual
  saldoMin.value = store.config.saldoMinimoCaixaCentavos || 0
})

const faltaAportar = computed(() => Math.max(0, props.saude.metaAporteMesCentavos - props.saude.aportadoMesCentavos))

async function salvar() {
  salvando.value = true
  try {
    await store.updateConfig({
      metaPoupancaPercentual: Math.max(0, Math.min(80, Math.round(metaPct.value || 0))),
      saldoMinimoCaixaCentavos: Math.max(0, saldoMin.value || 0)
    })
    toast.success('Parâmetros de saúde atualizados')
    editando.value = false
  } catch (e: any) {
    toast.error(e?.message || 'Não foi possível salvar os parâmetros')
  } finally {
    salvando.value = false
  }
}
</script>
