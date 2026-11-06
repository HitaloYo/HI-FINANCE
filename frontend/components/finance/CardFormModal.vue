<template>
  <Teleport to="body">
    <div v-if="isOpen" class="fixed inset-0 z-[60] flex items-center justify-center p-4">
      <div class="fixed inset-0 bg-color4/40 backdrop-blur-sm cursor-pointer" @click="closeModal" />

      <div class="relative bg-surface rounded-3xl shadow-2xl border border-slate-200/80 w-full max-w-md p-6 z-10 animate-in fade-in zoom-in-95 duration-200">
        <div class="flex items-center justify-between pb-3.5 border-b border-slate-100">
          <div class="flex items-center gap-2.5">
            <CreditCard class="w-5 h-5 text-color4" />
            <h3 class="text-base font-extrabold text-color4">
              {{ isEditing ? 'Editar Cartão' : 'Novo Cartão de Crédito' }}
            </h3>
          </div>
          <button type="button" @click="closeModal" class="p-1.5 rounded-full hover:bg-color1 text-slate-400 hover:text-color4 transition">
            <X class="w-5 h-5" />
          </button>
        </div>

      <form @submit.prevent="handleSubmit" class="mt-4 space-y-3.5">
        <div>
          <label class="block text-xs font-semibold text-color4 mb-1">Nome do Cartão *</label>
          <input
            v-model="form.nome"
            type="text"
            required
            placeholder="Ex: Nubank Ultravioleta, Itaú Click, Inter..."
            class="w-full bg-color1/50 border border-transparent focus:border-color2 focus:bg-white rounded-xl px-3.5 py-2 text-sm text-color4 font-bold outline-none"
          />
        </div>

        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block text-xs font-semibold text-color4 mb-1">Últimos 4 Dígitos</label>
            <input
              v-model="form.ultimosDigitos"
              type="text"
              maxlength="4"
              placeholder="Ex: 4892"
              class="w-full bg-color1/50 border border-transparent focus:border-color2 focus:bg-white rounded-xl px-3.5 py-2 text-sm text-color4 outline-none font-semibold text-center"
            />
          </div>
          <div>
            <label class="block text-xs font-semibold text-color4 mb-1">Limite Total (R$)</label>
            <input
              v-model.number="form.limiteReais"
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
            <label class="block text-xs font-semibold text-color4 mb-1">Dia do Fechamento *</label>
            <input
              v-model.number="form.diaFechamento"
              type="number"
              min="1"
              max="31"
              required
              placeholder="Dia (1 a 31)"
              class="w-full bg-color1/50 border border-transparent focus:border-color2 focus:bg-white rounded-xl px-3.5 py-2 text-sm text-color4 outline-none font-bold text-center"
            />
          </div>
          <div>
            <label class="block text-xs font-semibold text-color4 mb-1">Dia do Vencimento *</label>
            <input
              v-model.number="form.diaVencimento"
              type="number"
              min="1"
              max="31"
              required
              placeholder="Dia (1 a 31)"
              class="w-full bg-color1/50 border border-transparent focus:border-color2 focus:bg-white rounded-xl px-3.5 py-2 text-sm text-color4 outline-none font-bold text-center"
            />
          </div>
        </div>

        <div>
          <div class="flex items-center justify-between mb-1.5">
            <label class="text-xs font-semibold text-color4">Cor de Destaque do Cartão</label>
            <span class="text-[10px] text-slate-400 font-mono">{{ form.corHex }}</span>
          </div>
          <div class="flex items-center gap-2">
            <div class="flex-1 flex items-center gap-1.5 overflow-x-auto py-1 scrollbar-thin">
              <button
                v-for="cor in PALETA_AMPLA_CORES"
                :key="cor"
                type="button"
                @click="form.corHex = cor"
                class="w-6 h-6 rounded-full shrink-0 border-2 transition active:scale-90"
                :class="(form.corHex || '#030d4f').toLowerCase() === cor.toLowerCase() ? 'border-color4 ring-2 ring-color2 scale-110' : 'border-white shadow-xs'"
                :style="{ backgroundColor: cor }"
                :title="cor"
              />
            </div>
            <div class="relative w-7 h-7 rounded-full shrink-0 overflow-hidden border border-slate-300 shadow-xs cursor-pointer" title="Seletor livre de cor">
              <input type="color" v-model="form.corHex" class="absolute -inset-2 w-12 h-12 cursor-pointer opacity-0" />
              <div class="w-full h-full" :style="{ backgroundColor: form.corHex || '#030d4f' }" />
            </div>
          </div>
        </div>

        <div class="flex items-center justify-end gap-2 pt-3 border-t border-slate-100">
          <button type="button" @click="closeModal" class="px-4 py-2 rounded-full text-xs font-semibold text-slate-500 hover:bg-color1 transition">
            Cancelar
          </button>
          <button
            type="submit"
            :disabled="salvando"
            class="px-5 py-2.5 bg-color2 hover:bg-amber-400 text-color4 rounded-full text-xs font-bold shadow-sm transition active:scale-95 disabled:opacity-50"
          >
            {{ salvando ? 'Salvando...' : 'Salvar Cartão' }}
          </button>
        </div>
      </form>
    </div>
  </div>
  </Teleport>
</template>

<script setup lang="ts">
import { ref, reactive, watch } from 'vue'
import { CreditCard, X } from 'lucide-vue-next'
import { useFinanceStore, type CreditCard as ICreditCard } from '~/stores/finance'
import { centavosToReais, reaisToCentavos } from '~/composables/useFormat'
import { useToast } from '~/composables/useToast'
import { PALETA_AMPLA_CORES } from '~/composables/useColors'
import { useScrollLock } from '~/composables/useScrollLock'

const props = defineProps<{
  isOpen: boolean
  cardToEdit?: ICreditCard | null
}>()

const emit = defineEmits<{ (e: 'close'): void; (e: 'saved'): void }>()
useScrollLock(() => props.isOpen)

const financeStore = useFinanceStore()
const toast = useToast()

const isEditing = ref(false)
const salvando = ref(false)

const form = reactive({
  nome: '',
  ultimosDigitos: '',
  limiteReais: 0,
  diaFechamento: 1,
  diaVencimento: 10,
  corHex: '#030d4f'
})

watch([() => props.isOpen, () => props.cardToEdit], ([open, card]) => {
  if (open) {
    if (card) {
      isEditing.value = true
      form.nome = card.nome || ''
      form.ultimosDigitos = card.ultimosDigitos || ''
      form.limiteReais = centavosToReais(card.limiteCentavos || 0)
      form.diaFechamento = card.diaFechamento || 1
      form.diaVencimento = card.diaVencimento || 10
      form.corHex = card.corHex || '#030d4f'
    } else {
      isEditing.value = false
      form.nome = ''
      form.ultimosDigitos = ''
      form.limiteReais = 0
      form.diaFechamento = 1
      form.diaVencimento = 10
      form.corHex = '#030d4f'
    }
  }
}, { immediate: true })

function closeModal() {
  emit('close')
}

async function handleSubmit() {
  if (!form.nome.trim()) return toast.error('Informe o nome do cartão')
  salvando.value = true
  const payload = {
    nome: form.nome.trim(),
    ultimosDigitos: form.ultimosDigitos.trim(),
    limiteCentavos: reaisToCentavos(form.limiteReais),
    diaFechamento: form.diaFechamento,
    diaVencimento: form.diaVencimento,
    corHex: form.corHex || '#030d4f'
  }
  try {
    if (isEditing.value && props.cardToEdit?.id) {
      await financeStore.updateCard(props.cardToEdit.id, payload)
      toast.success('Cartão atualizado com sucesso!')
    } else {
      await financeStore.createCard(payload)
      toast.success('Cartão cadastrado com sucesso!')
    }
    emit('saved')
    closeModal()
  } catch (err: any) {
    toast.error(err.message || 'Erro ao salvar cartão')
  } finally {
    salvando.value = false
  }
}
</script>
