<template>
  <Teleport to="body">
    <div v-if="isOpen" class="fixed inset-0 z-[60] flex items-center justify-center p-4">
      <div class="fixed inset-0 bg-color4/40 backdrop-blur-sm cursor-pointer" @click="closeModal" />

      <div class="relative bg-surface rounded-3xl shadow-2xl border border-slate-200/80 w-full max-w-md p-6 z-10 animate-in fade-in zoom-in-95 duration-200">
        <div class="flex items-center justify-between pb-3.5 border-b border-slate-100">
          <div class="flex items-center gap-2.5">
            <Calendar class="w-5 h-5 text-color4" />
            <h3 class="text-base font-extrabold text-color4">
              Lançar Fatura de Cartão
            </h3>
          </div>
          <button type="button" @click="closeModal" class="p-1.5 rounded-full hover:bg-color1 text-slate-400 hover:text-color4 transition">
            <X class="w-5 h-5" />
          </button>
        </div>

      <form @submit.prevent="handleSubmit" class="mt-4 space-y-3.5">
        <div>
          <label class="block text-xs font-semibold text-color4 mb-1">Cartão *</label>
          <select
            v-model="selectedCardId"
            @change="onCardChange"
            required
            class="w-full bg-color1/50 border border-transparent focus:border-color2 focus:bg-white rounded-xl px-3.5 py-2 text-sm text-color4 font-bold outline-none"
          >
            <option v-for="c in cards" :key="c.id" :value="c.id">
              {{ c.nome }} (Fecha dia {{ c.diaFechamento }} • Vence dia {{ c.diaVencimento }})
            </option>
          </select>
        </div>

        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block text-xs font-semibold text-color4 mb-1">Mês da Fatura *</label>
            <input
              v-model="form.mesReferencia"
              @change="recalcularDatas"
              type="month"
              required
              class="w-full bg-color1/50 border border-transparent focus:border-color2 focus:bg-white rounded-xl px-3 py-2 text-xs text-color4 font-bold outline-none cursor-pointer"
            />
          </div>
          <div>
            <label class="block text-xs font-semibold text-color4 mb-1">Valor da Fatura (R$) *</label>
            <input
              v-model.number="form.valorReais"
              type="number"
              step="0.01"
              min="0.01"
              required
              placeholder="0,00"
              class="w-full bg-color1/50 border border-transparent focus:border-color2 focus:bg-white rounded-xl px-3.5 py-2 text-sm text-color4 font-extrabold outline-none"
            />
          </div>
        </div>

        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block text-xs font-semibold text-color4 mb-1">Data de Fechamento</label>
            <input
              v-model="form.dataFechamento"
              type="date"
              class="w-full bg-color1/50 border border-transparent focus:border-color2 focus:bg-white rounded-xl px-3 py-1.5 text-xs text-color4 font-semibold outline-none"
            />
          </div>
          <div>
            <label class="block text-xs font-semibold text-color4 mb-1">Data de Vencimento</label>
            <input
              v-model="form.dataVencimento"
              type="date"
              class="w-full bg-color1/50 border border-transparent focus:border-color2 focus:bg-white rounded-xl px-3 py-1.5 text-xs text-color4 font-semibold outline-none"
            />
          </div>
        </div>

        <div class="p-3 rounded-2xl bg-color1/40 border border-slate-200/60 space-y-2">
          <label class="flex items-center gap-2 cursor-pointer text-xs font-semibold text-color4">
            <input
              v-model="form.paga"
              type="checkbox"
              class="rounded border-slate-300 text-color4 focus:ring-color2 w-4 h-4 cursor-pointer"
            />
            <span>Fatura já quitada / paga</span>
          </label>

          <label class="flex items-center gap-2 cursor-pointer text-xs font-semibold text-color4">
            <input
              v-model="form.sincronizarConta"
              type="checkbox"
              class="rounded border-slate-300 text-color4 focus:ring-color2 w-4 h-4 cursor-pointer"
            />
            <span>Sincronizar no extrato de contas do mês</span>
          </label>
        </div>

        <div class="flex items-center justify-end gap-2 pt-3 border-t border-slate-100">
          <button type="button" @click="closeModal" class="px-4 py-2 rounded-full text-xs font-semibold text-slate-500 hover:bg-color1 transition">
            Cancelar
          </button>
          <button
            type="submit"
            :disabled="salvando || form.valorReais <= 0"
            class="px-5 py-2.5 bg-color2 hover:bg-amber-400 text-color4 rounded-full text-xs font-bold shadow-sm transition active:scale-95 disabled:opacity-50"
          >
            {{ salvando ? 'Lançando...' : 'Salvar Fatura' }}
          </button>
        </div>
      </form>
    </div>
  </div>
  </Teleport>
</template>

<script setup lang="ts">
import { ref, reactive, watch } from 'vue'
import { Calendar, X } from 'lucide-vue-next'
import { useFinanceStore, type CreditCard, type CreditCardInvoice } from '~/stores/finance'
import { centavosToReais, reaisToCentavos } from '~/composables/useFormat'
import { useToast } from '~/composables/useToast'
import { useScrollLock } from '~/composables/useScrollLock'

const props = defineProps<{
  isOpen: boolean
  cards: CreditCard[]
  preselectedCardId?: number | null
  invoiceToEdit?: CreditCardInvoice | null
}>()

const emit = defineEmits<{ (e: 'close'): void; (e: 'saved'): void }>()
useScrollLock(() => props.isOpen)

const financeStore = useFinanceStore()
const toast = useToast()

const selectedCardId = ref<number>(0)
const salvando = ref(false)

const form = reactive({
  mesReferencia: '',
  valorReais: 0,
  dataFechamento: '',
  dataVencimento: '',
  paga: false,
  sincronizarConta: true
})

function recalcularDatas() {
  const card = props.cards.find(c => c.id === selectedCardId.value)
  if (!card || !form.mesReferencia) return
  const diaF = String(card.diaFechamento).padStart(2, '0')
  const diaV = String(card.diaVencimento).padStart(2, '0')
  form.dataFechamento = `${form.mesReferencia}-${diaF}`
  form.dataVencimento = `${form.mesReferencia}-${diaV}`
}

function onCardChange() {
  recalcularDatas()
}

watch(() => props.isOpen, (open) => {
  if (open) {
    selectedCardId.value = props.preselectedCardId || (props.cards[0]?.id || 0)
    if (props.invoiceToEdit) {
      selectedCardId.value = props.invoiceToEdit.cardId
      form.mesReferencia = props.invoiceToEdit.mesReferencia
      form.valorReais = centavosToReais(props.invoiceToEdit.valorCentavos)
      form.dataFechamento = props.invoiceToEdit.dataFechamento
      form.dataVencimento = props.invoiceToEdit.dataVencimento
      form.paga = props.invoiceToEdit.paga
      form.sincronizarConta = true
    } else {
      form.mesReferencia = financeStore.currentMonth
      form.valorReais = 0
      form.paga = false
      form.sincronizarConta = true
      recalcularDatas()
    }
  }
})

function closeModal() {
  emit('close')
}

async function handleSubmit() {
  if (!selectedCardId.value || form.valorReais <= 0) {
    return toast.error('Selecione o cartão e informe o valor da fatura')
  }
  salvando.value = true
  const payload = {
    mesReferencia: form.mesReferencia,
    valorCentavos: reaisToCentavos(form.valorReais),
    dataFechamento: form.dataFechamento,
    dataVencimento: form.dataVencimento,
    paga: form.paga,
    sincronizarConta: form.sincronizarConta
  }
  try {
    await financeStore.saveInvoice(selectedCardId.value, payload)
    toast.success('Fatura lançada com sucesso!')
    emit('saved')
    closeModal()
  } catch (err: any) {
    toast.error(err.message || 'Erro ao salvar fatura')
  } finally {
    salvando.value = false
  }
}
</script>
