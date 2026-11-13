<template>
  <FinUiModal :open="true" titulo="Reserva de emergência" subtitulo="Dinheiro guardado para cobrir seus gastos essenciais se a renda parar." @close="$emit('close')">
    <form id="form-reserva" class="space-y-4" @submit.prevent="salvar">
      <div>
        <label class="rotulo" for="e-custo">Quanto você gasta por mês com o essencial</label>
        <FinUiCampoValor id="e-custo" v-model="custo" />
        <p class="ajuda">Sugestão baseada nas suas contas que se repetem todo mês: <FinUiValor :centavos="sugestaoCusto" />.</p>
      </div>
      <div>
        <span class="rotulo">Quantos meses cobrir</span>
        <div class="grid grid-cols-3 gap-2">
          <button
            v-for="o in opcoes" :key="o.meses" type="button"
            class="border rounded-md px-3 py-2 text-left"
            :class="meses === o.meses ? 'border-brand bg-brand-soft' : 'border-slate-300 hover:bg-slate-50'"
            @click="meses = o.meses"
          >
            <span class="block text-sm font-medium">{{ o.meses }} meses</span>
            <span class="block text-xs text-slate-500">{{ o.desc }}</span>
          </button>
        </div>
      </div>
      <div>
        <label class="rotulo" for="e-mensal">Quanto consegue guardar por mês</label>
        <FinUiCampoValor id="e-mensal" v-model="mensal" />
      </div>
      <div class="bg-slate-50 border border-slate-200 rounded-md p-3 text-sm space-y-1">
        <p>Objetivo: <strong><FinUiValor :centavos="objetivo" /></strong></p>
        <p v-if="existente">Já guardado: <FinUiValor :centavos="existente.valorJaReservadoCentavos" /></p>
        <p v-if="mensal > 0">Nesse ritmo você chega lá em <strong>{{ prazoMeses }} {{ prazoMeses === 1 ? 'mês' : 'meses' }}</strong> ({{ nomeMes(prazo) }}).</p>
      </div>
    </form>
    <template #footer>
      <button type="button" class="btn-sec" @click="$emit('close')">Cancelar</button>
      <button type="submit" form="form-reserva" class="btn" :disabled="salvando || objetivo <= 0">{{ existente ? 'Atualizar plano' : 'Criar reserva' }}</button>
    </template>
  </FinUiModal>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useFinanceStore } from '~/stores/finance'
import { useToast } from '~/composables/useToast'
import { nomeMes, somarMes } from '~/utils/datas'
import { ehReserva } from '~/utils/reserva'

const emit = defineEmits<{ (e: 'close'): void }>()
defineProps<{ payload: any }>()
const store = useFinanceStore()
const toast = useToast()

const opcoes = [{ meses: 3, desc: 'Mínimo' }, { meses: 6, desc: 'Recomendado' }, { meses: 12, desc: 'Confortável' }]
const existente = computed(() => store.summary?.comprasFuturas.find(m => ehReserva(m.itemDesejado)))

const sugestaoCusto = computed(() => {
  const fixas = (store.summary?.despesas || []).filter(d => d.recorrenteMensal)
  return fixas.length ? fixas.reduce((s, d) => s + d.valorTotalCentavos, 0) : (store.summary?.totalDespesasLivre || 0)
})
const mesesIniciais = () => {
  const m = existente.value?.itemDesejado.match(/\((\d+) meses\)/)
  return m ? Number(m[1]) : 6
}
const meses = ref(mesesIniciais())
const custo = ref(existente.value ? Math.round(existente.value.custoTotalEstimadoCentavos / meses.value) : sugestaoCusto.value)
const objetivo = computed(() => custo.value * meses.value)
const mensal = ref(existente.value?.poupancaMensalNecessaria || Math.ceil(objetivo.value / 12))
const prazoMeses = computed(() => {
  const falta = objetivo.value - (existente.value?.valorJaReservadoCentavos || 0)
  return falta <= 0 ? 0 : Math.max(1, Math.ceil(falta / Math.max(1, mensal.value)))
})
const prazo = computed(() => somarMes(store.currentMonth, prazoMeses.value))

const salvando = ref(false)
async function salvar() {
  salvando.value = true
  const dados = {
    itemDesejado: `Reserva de emergência (${meses.value} meses)`,
    custoTotalEstimadoCentavos: objetivo.value,
    valorJaReservadoCentavos: existente.value?.valorJaReservadoCentavos || 0,
    prazoDesejado: prazo.value,
    prioridade: 'Alta'
  }
  try {
    if (existente.value) await store.updateFuturePurchase(existente.value.id, dados)
    else await store.createFuturePurchase(dados)
    toast.success('Reserva de emergência salva')
    emit('close')
  } catch (e: any) {
    toast.error(e.message || 'Não foi possível salvar')
  } finally {
    salvando.value = false
  }
}
</script>
