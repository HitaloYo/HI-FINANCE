<template>
  <div v-if="isOpen" class="fixed inset-0 z-50 flex items-center justify-center p-4">
    <div class="fixed inset-0 bg-color4/30 backdrop-blur-sm" @click="closeModal" />

    <div class="relative bg-surface rounded-3xl shadow-2xl border border-slate-200/80 w-full max-w-md p-6 z-10 animate-in fade-in zoom-in-95 duration-200">
      <div class="flex items-center justify-between pb-4 border-b border-slate-100">
        <div class="flex items-center gap-2.5">
          <div class="w-9 h-9 rounded-2xl bg-indigo-100 text-indigo-700 flex items-center justify-center font-bold">
            <Users class="w-4 h-4" />
          </div>
          <div>
            <h3 class="text-base font-extrabold text-color4">
              {{ isEditing ? 'Editar Devedor' : 'Novo Devedor' }}
            </h3>
            <p class="text-[11px] text-slate-400">Contas a Receber (Partidas Dobradas)</p>
          </div>
        </div>
        <button
          type="button"
          @click="closeModal"
          class="p-1.5 rounded-full hover:bg-color1 text-slate-400 hover:text-color4 transition cursor-pointer"
        >
          <X class="w-4 h-4" />
        </button>
      </div>

      <form @submit.prevent="handleSubmit" class="mt-4 space-y-4">
        <div>
          <label class="block text-xs font-semibold text-color4 mb-1">Nome da Pessoa / Amigo *</label>
          <input
            v-model="form.pessoaAssociada"
            type="text"
            required
            placeholder="Ex: Lucas, Mariana, Carlos..."
            class="w-full bg-color1/50 border border-transparent focus:border-color2 focus:bg-white rounded-xl px-3.5 py-2.5 text-sm text-color4 outline-none font-bold"
          />
        </div>

        <div>
          <label class="block text-xs font-semibold text-color4 mb-1">Valor a Receber (R$) *</label>
          <input
            v-model.number="form.valorReais"
            type="number"
            step="0.01"
            min="0"
            required
            placeholder="0,00"
            class="w-full bg-color1/50 border border-transparent focus:border-color2 focus:bg-white rounded-xl px-3.5 py-2.5 text-sm text-color4 outline-none font-extrabold text-emerald-700"
          />
        </div>

        <div class="flex items-center justify-end gap-2 pt-3 border-t border-slate-100">
          <button
            type="button"
            @click="closeModal"
            class="px-4 py-2 rounded-full text-xs font-semibold text-slate-500 hover:bg-color1 transition cursor-pointer"
          >
            Cancelar
          </button>
          <button
            type="submit"
            :disabled="salvando"
            class="px-5 py-2 bg-color2 hover:bg-amber-400 text-color4 rounded-full text-xs font-extrabold shadow transition active:scale-95 disabled:opacity-50 cursor-pointer"
          >
            {{ salvando ? 'Salvando...' : 'Salvar Devedor' }}
          </button>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, watch } from 'vue'
import { X, Users } from 'lucide-vue-next'
import { useReceiptStore, type DebtorAccount } from '~/stores/receipts'
import { useToast } from '~/composables/useToast'
import { reaisToCentavos, centavosToReais } from '~/composables/useFormat'
import { useScrollLock } from '~/composables/useScrollLock'

const props = defineProps<{
  isOpen: boolean
  debtorToEdit?: DebtorAccount | null
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'saved'): void
}>()

useScrollLock(() => props.isOpen)

const receiptStore = useReceiptStore()
const toast = useToast()

const isEditing = ref(false)
const salvando = ref(false)

const form = reactive({
  pessoaAssociada: '',
  valorReais: 0
})

watch(() => props.isOpen, (open) => {
  if (open) {
    if (props.debtorToEdit) {
      isEditing.value = true
      form.pessoaAssociada = props.debtorToEdit.pessoaAssociada
      form.valorReais = centavosToReais(props.debtorToEdit.saldoCentavos)
    } else {
      isEditing.value = false
      form.pessoaAssociada = ''
      form.valorReais = 0
    }
  }
})

function closeModal() {
  emit('close')
}

async function handleSubmit() {
  if (!form.pessoaAssociada.trim()) {
    toast.error('Informe o nome da pessoa')
    return
  }

  salvando.value = true
  const saldoCentavos = reaisToCentavos(form.valorReais)

  try {
    if (isEditing.value && props.debtorToEdit) {
      await receiptStore.updateDebtor(props.debtorToEdit.id, form.pessoaAssociada, saldoCentavos)
      toast.success('Devedor atualizado com sucesso!')
    } else {
      await receiptStore.createDebtor(form.pessoaAssociada, saldoCentavos)
      toast.success('Devedor criado com sucesso!')
    }
    emit('saved')
    closeModal()
  } catch (err: any) {
    toast.error(err.message || 'Erro ao salvar devedor')
  } finally {
    salvando.value = false
  }
}
</script>