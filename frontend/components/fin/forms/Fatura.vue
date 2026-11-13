<template>
  <FinUiModal :open="true" :titulo="`Fatura ${cartao.nome} — ${nomeMes(f.mesReferencia)}`" @close="$emit('close')">
    <form id="form-fatura" class="space-y-4" @submit.prevent="salvar">
      <div class="grid grid-cols-2 gap-3">
        <div>
          <label class="rotulo" for="f-mes">Mês da fatura</label>
          <input id="f-mes" v-model="f.mesReferencia" type="month" class="campo" required />
        </div>
        <div>
          <label class="rotulo" for="f-valor">Valor</label>
          <FinUiCampoValor id="f-valor" v-model="f.valorCentavos" required />
        </div>
      </div>
      <div class="grid grid-cols-2 gap-3">
        <div>
          <label class="rotulo" for="f-fech">Fechamento</label>
          <input id="f-fech" v-model="f.dataFechamento" type="date" class="campo" />
        </div>
        <div>
          <label class="rotulo" for="f-venc">Vencimento</label>
          <input id="f-venc" v-model="f.dataVencimento" type="date" class="campo" />
        </div>
      </div>
      <div>
        <label class="rotulo" for="f-obs">Observação</label>
        <input id="f-obs" v-model="f.observacao" class="campo" placeholder="Opcional" />
      </div>
      <div class="space-y-2">
        <label class="flex items-center gap-2 text-sm text-slate-700">
          <input v-model="f.paga" type="checkbox" class="rounded border-slate-300 text-brand focus:ring-brand/30" /> Fatura paga
        </label>
        <label class="flex items-start gap-2 text-sm text-slate-700">
          <input v-model="f.sincronizarConta" type="checkbox" class="mt-0.5 rounded border-slate-300 text-brand focus:ring-brand/30" />
          <span>Lançar como conta a pagar <span class="block text-xs text-slate-500">Cria (ou atualiza) uma despesa com o valor da fatura no vencimento. Ao importar o extrato, o pagamento é reconhecido.</span></span>
        </label>
      </div>
    </form>
    <template #footer>
      <button v-if="fatura?.id" type="button" class="btn-sec mr-auto text-rose-700" @click="excluir">Excluir</button>
      <button type="button" class="btn-sec" @click="$emit('close')">Cancelar</button>
      <button type="submit" form="form-fatura" class="btn" :disabled="salvando">Salvar</button>
    </template>
  </FinUiModal>
</template>

<script setup lang="ts">
import { reactive, ref, watch } from 'vue'
import { useFinanceStore, type CreditCard, type CreditCardInvoice } from '~/stores/finance'
import { useToast } from '~/composables/useToast'
import { useFinUI } from '~/composables/useFinUI'
import { nomeMes } from '~/utils/datas'

const props = defineProps<{ payload: { cartao: CreditCard; fatura?: CreditCardInvoice | null; aoSalvar?: () => void } }>()
const emit = defineEmits<{ (e: 'close'): void }>()
const store = useFinanceStore()
const toast = useToast()
const ui = useFinUI()

const cartao = props.payload.cartao
const fatura = props.payload.fatura
const dia = (n: number) => String(Math.min(n, 28)).padStart(2, '0')
const f = reactive({
  mesReferencia: fatura?.mesReferencia || store.currentMonth,
  valorCentavos: fatura?.valorCentavos || 0,
  dataFechamento: fatura?.dataFechamento || '',
  dataVencimento: fatura?.dataVencimento || '',
  paga: fatura?.paga ?? false,
  observacao: fatura?.observacao || '',
  sincronizarConta: fatura ? !!fatura.expenseId : true
})
watch(() => f.mesReferencia, (m) => {
  if (!m) return
  f.dataFechamento = `${m}-${dia(cartao.diaFechamento)}`
  f.dataVencimento = `${m}-${dia(cartao.diaVencimento)}`
}, { immediate: !fatura })

const salvando = ref(false)
async function salvar() {
  salvando.value = true
  try {
    await store.saveInvoice(cartao.id, { ...f })
    toast.success('Fatura salva')
    props.payload.aoSalvar?.()
    emit('close')
  } catch (e: any) {
    toast.error(e.message || 'Não foi possível salvar')
  } finally {
    salvando.value = false
  }
}
async function excluir() {
  const ok = await ui.confirmar({ titulo: 'Excluir fatura?', mensagem: 'A despesa vinculada a ela também será removida.', confirmar: 'Excluir', perigo: true })
  if (!ok) return
  await store.deleteInvoice(fatura!.id)
  props.payload.aoSalvar?.()
  emit('close')
}
</script>
