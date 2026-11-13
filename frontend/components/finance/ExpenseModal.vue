<template>
  <div v-if="isOpen" class="fixed inset-0 z-50 flex items-center justify-center p-4">
    <div class="fixed inset-0 bg-color4/30 backdrop-blur-sm" @click="closeModal" />

    <div class="relative bg-surface rounded-3xl shadow-2xl border border-slate-200/80 w-full max-w-lg p-6 z-10 animate-in fade-in zoom-in-95 duration-200">
      <div class="flex items-center justify-between pb-4 border-b border-slate-100">
        <h3 class="text-lg font-extrabold text-color4">{{ isEditing ? 'Editar Despesa' : 'Nova Despesa / Saída' }}</h3>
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
            placeholder="Ex: Aluguel, Supermercado, Internet..."
            class="w-full bg-color1/50 border border-transparent focus:border-color2 focus:bg-white rounded-xl px-3.5 py-2 text-sm text-color4 outline-none"
          />
        </div>

        <div class="grid grid-cols-3 gap-3">
          <div>
            <label class="block text-xs font-semibold text-color4 mb-1">Qtd</label>
            <input
              v-model.number="form.quantidade"
              type="number"
              min="1"
              required
              class="w-full bg-color1/50 border border-transparent focus:border-color2 focus:bg-white rounded-xl px-3 py-2 text-sm text-color4 outline-none font-bold text-center"
            />
          </div>
          <div>
            <label class="block text-xs font-semibold text-color4 mb-1">Valor Unit. (R$) *</label>
            <input
              v-model="form.valorUnitarioReais"
              type="number"
              step="0.01"
              min="0"
              required
              placeholder="0,00"
              class="w-full bg-color1/50 border border-transparent focus:border-color2 focus:bg-white rounded-xl px-3 py-2 text-sm text-color4 outline-none font-bold"
            />
          </div>
          <div>
            <label class="block text-xs font-semibold text-color4 mb-1">Total Calculado</label>
            <div class="bg-color1/80 border border-slate-200 rounded-xl px-3 py-2 text-sm text-color4 font-extrabold text-right">
              {{ formatBRL(valorTotalCentavosCalculado) }}
            </div>
          </div>
        </div>

        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block text-xs font-semibold text-color4 mb-1">Categoria de Gasto</label>
            <select
              v-model="form.categoria"
              class="w-full bg-color1/50 border border-transparent focus:border-color2 focus:bg-white rounded-xl px-3 py-2 text-xs text-color4 outline-none font-semibold"
            >
              <option v-for="cat in categoriasDisponiveis" :key="cat" :value="cat">
                {{ cat }}
              </option>
            </select>
          </div>
          <div>
            <label class="block text-xs font-semibold text-color4 mb-1">Carteira de Pagamento</label>
            <select v-model="form.metodoCarteira" class="w-full bg-color1/50 border border-transparent focus:border-color2 focus:bg-white rounded-xl px-3 py-2 text-xs text-color4 outline-none font-semibold">
              <option value="Livre">Livre (Conta Corrente / Dinheiro)</option>
              <option v-if="financeStore.config?.ativaVA" value="VA">Vale Alimentação (VA)</option>
              <option v-if="financeStore.config?.ativaVR" value="VR">Vale Refeição (VR)</option>
              <option v-if="financeStore.config?.ativaVT" value="VT">Vale Transporte (VT)</option>
            </select>
          </div>
        </div>

        <div>
          <label class="block text-xs font-semibold text-color4 mb-1">Data de Vencimento *</label>
          <input
            v-model="form.dataVencimento"
            type="date"
            required
            class="w-full bg-color1/50 border border-transparent focus:border-color2 focus:bg-white rounded-xl px-3.5 py-2 text-sm text-color4 outline-none"
          />
        </div>

        <div class="flex items-center gap-6 pt-1">
          <label class="flex items-center gap-2 cursor-pointer text-xs font-semibold text-color4 select-none">
            <input type="checkbox" v-model="form.quitada" class="rounded text-color2 focus:ring-0 w-4 h-4" />
            <span>Já foi paga / quitada</span>
          </label>
          <label class="flex items-center gap-2 cursor-pointer text-xs font-semibold text-color4 select-none">
            <input
              type="checkbox"
              v-model="form.recorrenteMensal"
              class="rounded text-color2 focus:ring-0 w-4 h-4"
            />
            <span>Recorrente todo mês (Conta Fixa)</span>
          </label>
        </div>

        <div class="flex items-center justify-end gap-2 pt-3 border-t border-slate-100">
          <button type="button" @click="closeModal" class="px-4 py-2 rounded-full text-xs font-semibold text-slate-500 hover:bg-color1 transition">Cancelar</button>
          <button type="submit" :disabled="salvando" class="px-5 py-2 bg-color2 hover:bg-amber-400 text-color4 rounded-full text-xs font-bold shadow transition active:scale-95 disabled:opacity-50">
            {{ salvando ? 'Salvando...' : 'Salvar Despesa' }}
          </button>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, watch } from 'vue'
import { X } from 'lucide-vue-next'
import { useFinanceStore, type Expense } from '~/stores/finance'
import { useToast } from '~/composables/useToast'
import { formatBRL, centavosToReais, reaisToCentavos } from '~/composables/useFormat'
import { useScrollLock } from '~/composables/useScrollLock'

const props = defineProps<{ isOpen: boolean; expenseToEdit?: Expense | null }>()
const emit = defineEmits<{ (e: 'close'): void; (e: 'saved'): void }>()
useScrollLock(() => props.isOpen)

const financeStore = useFinanceStore()
const toast = useToast()
const isEditing = ref(false)
const salvando = ref(false)

const categoriasPadrao = [
  'Contas Fixas / Recorrentes',
  'Gastos Avulsos / Compras',
  'Assinaturas Fixas',
  'Alimentação / Mercado',
  'Transporte / Locomoção',
  'Lazer & Bem-estar',
  'Saúde & Farmácia',
  'Educação & Cursos'
]

const form = reactive({
  descricao: '',
  categoria: 'Gastos Avulsos / Compras',
  quantidade: 1,
  valorUnitarioReais: 0,
  metodoCarteira: 'Livre',
  dataVencimento: '',
  quitada: false,
  recorrenteMensal: false
})

const categoriasDisponiveis = computed(() => {
  const lista = financeStore.categories.length > 0
    ? financeStore.categories.map(c => c.nome)
    : [...categoriasPadrao]
  if (form.categoria && !lista.includes(form.categoria)) {
    lista.unshift(form.categoria)
  }
  return lista
})

const valorTotalCentavosCalculado = computed(() => {
  const qtd = form.quantidade > 0 ? form.quantidade : 1
  return Math.round(reaisToCentavos(form.valorUnitarioReais) * qtd)
})

watch(() => props.isOpen, (open) => {
  if (open) {
    if (props.expenseToEdit) {
      isEditing.value = true
      form.descricao = props.expenseToEdit.descricao
      form.categoria = props.expenseToEdit.categoria || categoriasDisponiveis.value[0]
      form.quantidade = props.expenseToEdit.quantidade || 1
      form.valorUnitarioReais = centavosToReais(props.expenseToEdit.valorUnitarioCentavos)
      form.metodoCarteira = props.expenseToEdit.metodoCarteira
      form.dataVencimento = props.expenseToEdit.dataVencimento
      form.quitada = props.expenseToEdit.quitada
      form.recorrenteMensal = props.expenseToEdit.recorrenteMensal
    } else {
      isEditing.value = false
      form.descricao = ''
      form.categoria = categoriasDisponiveis.value[0] || 'Gastos Avulsos / Compras'
      form.quantidade = 1
      form.valorUnitarioReais = 0
      form.metodoCarteira = financeStore.selectedWallet || 'Livre'
      form.dataVencimento = `${financeStore.currentMonth}-10`
      form.quitada = false
      form.recorrenteMensal = false
    }
  }
})

function closeModal() {
  emit('close')
}

async function handleSubmit() {
  if (!form.descricao.trim() || !form.dataVencimento) {
    toast.error('Preencha a descrição e a data de vencimento')
    return
  }

  salvando.value = true
  const unitCentavos = reaisToCentavos(form.valorUnitarioReais)
  const payload = {
    descricao: form.descricao.trim(),
    categoria: form.categoria,
    quantidade: form.quantidade > 0 ? form.quantidade : 1,
    valorUnitarioCentavos: unitCentavos,
    metodoCarteira: form.metodoCarteira,
    dataVencimento: form.dataVencimento,
    mesReferencia: form.dataVencimento ? form.dataVencimento.substring(0, 7) : financeStore.currentMonth,
    quitada: form.quitada,
    recorrenteMensal: form.recorrenteMensal
  }

  try {
    if (isEditing.value && props.expenseToEdit) {
      await financeStore.updateExpense(props.expenseToEdit.id, payload)
      toast.success('Despesa atualizada com sucesso!')
    } else {
      await financeStore.createExpense(payload)
      toast.success('Despesa registrada com sucesso!')
    }
    emit('saved')
    closeModal()
  } catch (err: any) {
    toast.error(err.message || 'Erro ao salvar despesa')
  } finally {
    salvando.value = false
  }
}
</script>
