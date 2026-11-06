<template>
  <div v-if="isOpen" class="fixed inset-0 z-50 flex items-center justify-center p-4">
    <div class="fixed inset-0 bg-color4/30 backdrop-blur-sm" @click="closeModal" />

    <div class="relative bg-surface rounded-3xl shadow-2xl border border-slate-200/80 w-full max-w-md p-6 z-10 animate-in fade-in zoom-in-95 duration-200">
      <div class="flex items-center justify-between pb-4 border-b border-slate-100">
        <h3 class="text-lg font-extrabold text-color4">
          {{ isEditing ? 'Editar Meta de Compra' : 'Planejar Compra Futura' }}
        </h3>
        <button @click="closeModal" class="p-1.5 rounded-full hover:bg-color1 text-slate-400 hover:text-color4 transition">
          <X class="w-5 h-5" />
        </button>
      </div>

      <form @submit.prevent="handleSubmit" class="mt-4 space-y-3.5">
        <div>
          <label class="block text-xs font-semibold text-color4 mb-1">Item Desejado *</label>
          <input
            v-model="form.itemDesejado"
            type="text"
            required
            placeholder="Ex: MacBook Pro, Viagem de Férias, Carro..."
            class="w-full bg-color1/50 border border-transparent focus:border-color2 focus:bg-white rounded-xl px-3.5 py-2 text-sm text-color4 outline-none"
          />
        </div>

        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block text-xs font-semibold text-color4 mb-1">Custo Total (R$) *</label>
            <input
              v-model="form.custoTotalReais"
              type="number"
              step="0.01"
              min="0"
              required
              placeholder="0,00"
              class="w-full bg-color1/50 border border-transparent focus:border-color2 focus:bg-white rounded-xl px-3.5 py-2 text-sm text-color4 outline-none font-bold"
            />
          </div>
          <div>
            <label class="block text-xs font-semibold text-color4 mb-1">Já Reservado (R$)</label>
            <input
              v-model="form.valorJaReservadoReais"
              type="number"
              step="0.01"
              min="0"
              placeholder="0,00"
              class="w-full bg-color1/50 border border-transparent focus:border-color2 focus:bg-white rounded-xl px-3.5 py-2 text-sm text-color4 outline-none font-bold"
            />
          </div>
        </div>

        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block text-xs font-semibold text-color4 mb-1">Prazo Desejado (YYYY-MM)</label>
            <input
              v-model="form.prazoDesejado"
              type="month"
              placeholder="Ex: 2027-04"
              class="w-full bg-color1/50 border border-transparent focus:border-color2 focus:bg-white rounded-xl px-3 py-2 text-xs text-color4 outline-none font-semibold"
            />
          </div>
          <div>
            <label class="block text-xs font-semibold text-color4 mb-1">Prioridade</label>
            <select v-model="form.prioridade" class="w-full bg-color1/50 border border-transparent focus:border-color2 focus:bg-white rounded-xl px-3 py-2 text-xs text-color4 outline-none font-semibold">
              <option value="Alta">Alta</option>
              <option value="Media">Média</option>
              <option value="Baixa">Baixa</option>
            </select>
          </div>
        </div>

        <div class="flex items-center justify-end gap-2 pt-3 border-t border-slate-100">
          <button type="button" @click="closeModal" class="px-4 py-2 rounded-full text-xs font-semibold text-slate-500 hover:bg-color1 transition">
            Cancelar
          </button>
          <button type="submit" :disabled="salvando" class="px-5 py-2 bg-color2 hover:bg-amber-400 text-color4 rounded-full text-xs font-bold shadow transition active:scale-95 disabled:opacity-50">
            {{ salvando ? 'Salvando...' : 'Salvar Planejamento' }}
          </button>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, watch } from 'vue'
import { X } from 'lucide-vue-next'
import { useFinanceStore, type FuturePurchase } from '~/stores/finance'
import { useToast } from '~/composables/useToast'
import { centavosToReais, reaisToCentavos } from '~/composables/useFormat'
import { useScrollLock } from '~/composables/useScrollLock'

const props = defineProps<{
  isOpen: boolean
  purchaseToEdit?: FuturePurchase | null
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'saved'): void
}>()
useScrollLock(() => props.isOpen)

const financeStore = useFinanceStore()
const toast = useToast()

const isEditing = ref(false)
const salvando = ref(false)

const form = reactive({
  itemDesejado: '',
  custoTotalReais: 0,
  valorJaReservadoReais: 0,
  prazoDesejado: '',
  prioridade: 'Media'
})

watch(() => props.isOpen, (open) => {
  if (open) {
    if (props.purchaseToEdit) {
      isEditing.value = true
      form.itemDesejado = props.purchaseToEdit.itemDesejado
      form.custoTotalReais = centavosToReais(props.purchaseToEdit.custoTotalEstimadoCentavos)
      form.valorJaReservadoReais = centavosToReais(props.purchaseToEdit.valorJaReservadoCentavos)
      form.prazoDesejado = props.purchaseToEdit.prazoDesejado || ''
      form.prioridade = props.purchaseToEdit.prioridade || 'Media'
    } else {
      isEditing.value = false
      form.itemDesejado = ''
      form.custoTotalReais = 0
      form.valorJaReservadoReais = 0
      form.prazoDesejado = ''
      form.prioridade = 'Media'
    }
  }
})

function closeModal() {
  emit('close')
}

async function handleSubmit() {
  if (!form.itemDesejado.trim() || form.custoTotalReais <= 0) {
    toast.error('Informe o item desejado e o custo estimado (>0)')
    return
  }

  salvando.value = true
  const payload = {
    itemDesejado: form.itemDesejado.trim(),
    custoTotalEstimadoCentavos: reaisToCentavos(form.custoTotalReais),
    valorJaReservadoCentavos: reaisToCentavos(form.valorJaReservadoReais),
    prazoDesejado: form.prazoDesejado,
    prioridade: form.prioridade
  }

  try {
    if (isEditing.value && props.purchaseToEdit) {
      await financeStore.updateFuturePurchase(props.purchaseToEdit.id, payload)
      toast.success('Planejamento atualizado com sucesso!')
    } else {
      await financeStore.createFuturePurchase(payload)
      toast.success('Compra futura planejada!')
    }
    emit('saved')
    closeModal()
  } catch (err: any) {
    toast.error(err.message || 'Erro ao salvar meta')
  } finally {
    salvando.value = false
  }
}
</script>
