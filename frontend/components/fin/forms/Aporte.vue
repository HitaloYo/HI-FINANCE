<template>
  <FinUiModal :open="true" :titulo="`Guardar para: ${meta.itemDesejado}`" @close="$emit('close')">
    <form id="form-aporte" class="space-y-4" @submit.prevent="salvar">
      <dl class="grid grid-cols-3 gap-3 text-sm">
        <div><dt class="text-slate-500">Já guardado</dt><dd class="font-medium"><FinUiValor :centavos="meta.valorJaReservadoCentavos" /></dd></div>
        <div><dt class="text-slate-500">Falta</dt><dd class="font-medium"><FinUiValor :centavos="meta.faltante" /></dd></div>
        <div><dt class="text-slate-500">Sugerido/mês</dt><dd class="font-medium"><FinUiValor :centavos="sugerido" /></dd></div>
      </dl>
      <p v-if="(meta.deficitCentavos || 0) > 0" class="text-sm text-amber-800 bg-amber-50 border border-amber-200 rounded-md px-3 py-2">
        Nos meses anteriores ficaram faltando <FinUiValor :centavos="meta.deficitCentavos" />. Para voltar ao plano, guarde <FinUiValor :centavos="meta.parcelaRecuperacaoCentavos" /> neste mês.
      </p>
      <div class="grid grid-cols-2 gap-3">
        <div>
          <label class="rotulo" for="a-mes">Mês</label>
          <input id="a-mes" v-model="f.mes" type="month" class="campo" required />
        </div>
        <div>
          <label class="rotulo" for="a-valor">Valor guardado</label>
          <FinUiCampoValor id="a-valor" v-model="f.valor" />
        </div>
      </div>
      <p class="ajuda">O valor entra como despesa paga na conta (sai do saldo disponível) e soma no total guardado da meta. Salvar de novo o mesmo mês substitui o valor.</p>

      <div v-if="historico.length" class="border-t border-slate-200 pt-3">
        <h3 class="text-sm font-medium text-slate-700 mb-2">Histórico</h3>
        <table class="w-full text-sm">
          <thead><tr class="text-slate-500 text-xs"><th class="text-left font-medium py-1">Mês</th><th class="text-right font-medium">Planejado</th><th class="text-right font-medium">Guardado</th></tr></thead>
          <tbody>
            <tr v-for="d in historico" :key="d.id" class="border-t border-slate-100">
              <td class="py-1.5">{{ nomeMes(d.mesReferencia) }}</td>
              <td class="text-right"><FinUiValor :centavos="d.metaSugeridaCentavos" /></td>
              <td class="text-right" :class="d.valorAportadoCentavos < d.metaSugeridaCentavos ? 'text-amber-700' : ''"><FinUiValor :centavos="d.valorAportadoCentavos" /></td>
            </tr>
          </tbody>
        </table>
      </div>
    </form>
    <template #footer>
      <button type="button" class="btn-sec" @click="$emit('close')">Cancelar</button>
      <button type="submit" form="form-aporte" class="btn" :disabled="salvando">Salvar</button>
    </template>
  </FinUiModal>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useFinanceStore, type FuturePurchase, type GoalDeposit } from '~/stores/finance'
import { useToast } from '~/composables/useToast'
import { nomeMes } from '~/utils/datas'

const props = defineProps<{ payload: FuturePurchase }>()
const emit = defineEmits<{ (e: 'close'): void }>()
const store = useFinanceStore()
const toast = useToast()

const meta = props.payload
const sugerido = computed(() => meta.poupancaMensalNecessaria || 0)
const historico = ref<GoalDeposit[]>([])
const f = reactive({ mes: store.currentMonth, valor: 0 })

function preencher() {
  const existente = historico.value.find(d => d.mesReferencia === f.mes)
  f.valor = existente ? existente.valorAportadoCentavos : (meta.parcelaRecuperacaoCentavos || sugerido.value)
}
onMounted(async () => {
  historico.value = await store.fetchGoalDeposits(meta.id).catch(() => [])
  preencher()
})
watch(() => f.mes, preencher)

const salvando = ref(false)
async function salvar() {
  salvando.value = true
  try {
    await store.saveGoalDeposit(meta.id, { mesReferencia: f.mes, metaSugeridaCentavos: sugerido.value, valorAportadoCentavos: f.valor })
    toast.success('Aporte registrado')
    emit('close')
  } catch (e: any) {
    toast.error(e.message || 'Não foi possível salvar')
  } finally {
    salvando.value = false
  }
}
</script>
