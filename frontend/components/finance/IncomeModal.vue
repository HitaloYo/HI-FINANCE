<template>
  <div v-if="isOpen" class="fixed inset-0 z-50 flex items-center justify-center p-4">
    <div class="fixed inset-0 bg-color4/30 backdrop-blur-sm" @click="closeModal" />

    <div class="relative bg-surface rounded-3xl shadow-2xl border border-slate-200/80 w-full max-w-md p-6 z-10 animate-in fade-in zoom-in-95 duration-200">
      <div class="flex items-center justify-between pb-4 border-b border-slate-100">
        <h3 class="text-lg font-extrabold text-color4">
          {{ isEditing ? 'Editar Renda' : 'Nova Renda' }}
        </h3>
        <button @click="closeModal" class="p-1.5 rounded-full hover:bg-color1 text-slate-400 hover:text-color4 transition">
          <X class="w-5 h-5" />
        </button>
      </div>

      <form @submit.prevent="handleSubmit" class="mt-4 space-y-3.5">
        <div>
          <label class="block text-xs font-semibold text-color4 mb-1">Descrição *</label>
          <input
            v-model="form.descricao"
            type="text"
            required
            placeholder="Ex: Salário Mensal, Freelance"
            class="w-full bg-color1/50 border border-transparent focus:border-color2 focus:bg-white rounded-xl px-3.5 py-2 text-sm text-color4 outline-none"
          />
        </div>

        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block text-xs font-semibold text-color4 mb-1">Valor (R$) *</label>
            <input
              v-model="form.valorReais"
              type="number"
              step="0.01"
              min="0"
              required
              placeholder="0,00"
              class="w-full bg-color1/50 border border-transparent focus:border-color2 focus:bg-white rounded-xl px-3.5 py-2 text-sm text-color4 outline-none font-bold"
            />
          </div>
          <div>
            <label class="block text-xs font-semibold text-color4 mb-1">Dia do Recebimento</label>
            <input
              v-model.number="form.diaRecebimento"
              type="number"
              min="1"
              max="31"
              required
              class="w-full bg-color1/50 border border-transparent focus:border-color2 focus:bg-white rounded-xl px-3.5 py-2 text-sm text-color4 outline-none font-bold"
            />
          </div>
        </div>

        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block text-xs font-semibold text-color4 mb-1">Tipo de Entrada</label>
            <select v-model="form.tipo" class="w-full bg-color1/50 border border-transparent focus:border-color2 focus:bg-white rounded-xl px-3 py-2 text-xs text-color4 outline-none">
              <option value="Fixa">Fixa (Cai todo mês)</option>
              <option value="Avulsa">Avulsa (Pontual)</option>
            </select>
          </div>
          <div>
            <label class="block text-xs font-semibold text-color4 mb-1">Carteira / Destino</label>
            <select v-model="form.categoriaCarteira" class="w-full bg-color1/50 border border-transparent focus:border-color2 focus:bg-white rounded-xl px-3 py-2 text-xs text-color4 outline-none font-semibold">
              <option value="Salario">Salário (Livre)</option>
              <option v-if="financeStore.config?.ativaVA" value="VA">Vale Alimentação (VA)</option>
              <option v-if="financeStore.config?.ativaVR" value="VR">Vale Refeição (VR)</option>
              <option v-if="financeStore.config?.ativaVT" value="VT">Vale Transporte (VT)</option>
              <option value="Extra">Extra (Livre)</option>
            </select>
          </div>
        </div>

        <div class="pt-1">
          <label class="flex items-center gap-2 cursor-pointer text-xs font-semibold text-color4 select-none">
            <input type="checkbox" v-model="form.recebido" class="rounded text-color2 focus:ring-0 w-4 h-4" />
            <span>Já recebido na conta</span>
          </label>
        </div>

        <div class="flex items-center justify-end gap-2 pt-3 border-t border-slate-100">
          <button type="button" @click="closeModal" class="px-4 py-2 rounded-full text-xs font-semibold text-slate-500 hover:bg-color1 transition">
            Cancelar
          </button>
          <button type="submit" :disabled="salvando" class="px-5 py-2 bg-color2 hover:bg-amber-400 text-color4 rounded-full text-xs font-bold shadow transition active:scale-95 disabled:opacity-50">
            {{ salvando ? 'Salvando...' : 'Salvar Renda' }}
          </button>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, watch } from 'vue'
import { X } from 'lucide-vue-next'
import { useFinanceStore, type Income } from '~/stores/finance'
import { useToast } from '~/composables/useToast'
import { centavosToReais, reaisToCentavos } from '~/composables/useFormat'
import { useScrollLock } from '~/composables/useScrollLock'

const props = defineProps<{
  isOpen: boolean
  incomeToEdit?: Income | null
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
  descricao: '',
  valorReais: 0,
  tipo: 'Fixa',
  categoriaCarteira: 'Salario',
  diaRecebimento: 5,
  recebido: false
})

watch(() => props.isOpen, (open) => {
  if (open) {
    if (props.incomeToEdit) {
      isEditing.value = true
      form.descricao = props.incomeToEdit.descricao
      form.valorReais = centavosToReais(props.incomeToEdit.valorCentavos)
      form.tipo = props.incomeToEdit.tipo
      form.categoriaCarteira = props.incomeToEdit.categoriaCarteira
      form.diaRecebimento = props.incomeToEdit.diaRecebimento
      form.recebido = props.incomeToEdit.recebido
    } else {
      isEditing.value = false
      form.descricao = ''
      form.valorReais = 0
      form.tipo = 'Fixa'
      form.categoriaCarteira = financeStore.selectedWallet === 'Livre' ? 'Salario' : financeStore.selectedWallet
      form.diaRecebimento = 5
      form.recebido = false
    }
  }
})

function closeModal() {
  emit('close')
}

async function handleSubmit() {
  if (!form.descricao.trim()) {
    toast.error('Informe a descrição da renda')
    return
  }

  salvando.value = true
  const centavos = reaisToCentavos(form.valorReais)
  const payload = {
    descricao: form.descricao.trim(),
    valorCentavos: centavos,
    tipo: form.tipo,
    categoriaCarteira: form.categoriaCarteira,
    diaRecebimento: form.diaRecebimento,
    mesReferencia: props.incomeToEdit?.mesReferencia || financeStore.currentMonth,
    recebido: form.recebido
  }

  try {
    if (isEditing.value && props.incomeToEdit) {
      await financeStore.updateIncome(props.incomeToEdit.id, payload)
      toast.success('Renda atualizada com sucesso!')
    } else {
      await financeStore.createIncome(payload)
      toast.success('Renda registrada com sucesso!')
    }
    emit('saved')
    closeModal()
  } catch (err: any) {
    toast.error(err.message || 'Erro ao salvar renda')
  } finally {
    salvando.value = false
  }
}
</script>
