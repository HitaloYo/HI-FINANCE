<template>
  <div class="bg-surface rounded-3xl p-6 sm:p-7 border border-slate-200/80 shadow-bento flex flex-col justify-between">
    <div>
      <div class="flex items-center justify-between mb-4">
        <div>
          <span class="text-xs font-bold text-slate-400 uppercase tracking-wider block">
            Extrato & Despesas
          </span>
          <h3 class="text-lg font-extrabold text-color4">Contas do Mês</h3>
        </div>
        <button
          @click="$emit('novaDespesa')"
          class="p-2 rounded-full bg-color1 hover:bg-color2 text-color4 transition shadow-sm"
          title="Nova Despesa"
        >
          <Plus class="w-4 h-4" />
        </button>
      </div>

      <!-- Lista de Despesas com Botão de Baixa e Ícones Circulares -->
      <div class="space-y-2.5 max-h-72 overflow-y-auto pr-1">
        <div
          v-for="exp in despesasOrdenadas"
          :key="exp.id"
          class="p-3 rounded-2xl bg-color1/30 border border-slate-200/60 hover:border-slate-300 transition flex items-center justify-between gap-3 group"
        >
          <!-- Ícone Circular e Dados -->
          <div class="flex items-center gap-3 min-w-0">
            <!-- Botão de Baixa / Status -->
            <button
              @click="financeStore.toggleExpense(exp.id)"
              class="w-7 h-7 rounded-full flex items-center justify-center transition active:scale-90 flex-shrink-0"
              :class="exp.quitada ? 'bg-amber-100 text-amber-800 hover:bg-amber-200' : 'bg-red-100 text-color3 hover:bg-red-200'"
              :title="exp.quitada ? 'Marcar como pendente' : 'Dar baixa / quitar despesa'"
            >
              <Check v-if="exp.quitada" class="w-4 h-4 text-emerald-600 font-bold" />
              <X v-else class="w-4 h-4 text-color3 font-bold" />
            </button>

            <div class="min-w-0">
              <h4
                class="text-xs font-extrabold truncate transition"
                :class="exp.quitada ? 'line-through text-slate-400' : 'text-color4'"
              >
                {{ exp.descricao }}
              </h4>
              <p class="text-[10px] text-slate-400">
                Vence em {{ formatDateBR(exp.dataVencimento) }} • {{ exp.metodoCarteira }}
                <span v-if="exp.quantidade > 1"> • ({{ exp.quantidade }}x {{ formatBRL(exp.valorUnitarioCentavos) }})</span>
              </p>
            </div>
          </div>

          <!-- Valor e Ações -->
          <div class="text-right flex items-center gap-2 flex-shrink-0">
            <span
              class="text-xs font-black transition"
              :class="exp.quitada ? 'text-slate-400' : 'text-color3'"
            >
              -{{ formatBRL(exp.valorTotalCentavos) }}
            </span>
            <div class="flex items-center gap-1 opacity-0 group-hover:opacity-100 transition">
              <button
                @click="$emit('editarDespesa', exp)"
                class="p-1 text-slate-400 hover:text-color4 transition"
                title="Editar despesa"
              >
                <Edit3 class="w-3.5 h-3.5" />
              </button>
              <button
                @click="excluirDespesa(exp.id)"
                class="p-1 text-slate-400 hover:text-color3 transition"
                title="Excluir despesa"
              >
                <Trash2 class="w-3.5 h-3.5" />
              </button>
            </div>
          </div>
        </div>

        <div
          v-if="!despesasOrdenadas.length"
          class="text-center py-8 text-xs text-slate-400"
        >
          Nenhuma conta registrada para este mês.
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Plus, Check, X, Edit3, Trash2 } from 'lucide-vue-next'
import { useFinanceStore, type Expense } from '~/stores/finance'
import { formatBRL, formatDateBR } from '~/composables/useFormat'
import { useToast } from '~/composables/useToast'

defineEmits<{
  (e: 'novaDespesa'): void
  (e: 'editarDespesa', exp: Expense): void
}>()

const financeStore = useFinanceStore()
const toast = useToast()

const despesasOrdenadas = computed(() => {
  const trans = financeStore.summary?.transacoes || []
  const idsDespesas = trans.filter(t => t.tipo === 'despesa')
  // Mapear das transações para garantir consistência
  return idsDespesas.map(t => ({
    id: t.id,
    descricao: t.descricao,
    valorTotalCentavos: t.valorCentavos,
    valorUnitarioCentavos: t.valorCentavos,
    quantidade: 1,
    metodoCarteira: t.carteira,
    dataVencimento: t.data,
    quitada: t.statusConcluido,
    categoria: 'ContaMes',
    mesReferencia: financeStore.currentMonth,
    recorrenteMensal: false
  } as Expense))
})

async function excluirDespesa(id: number) {
  if (confirm('Deseja excluir esta despesa?')) {
    try {
      await financeStore.deleteExpense(id)
      toast.success('Despesa removida com sucesso!')
    } catch (err: any) {
      toast.error(err.message || 'Erro ao excluir despesa')
    }
  }
}
</script>
