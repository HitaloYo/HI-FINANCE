<template>
  <div class="bg-surface rounded-3xl p-6 sm:p-7 border border-slate-200/80 shadow-bento flex flex-col justify-between">
    <div>
      <!-- Cabeçalho -->
      <div class="flex items-center justify-between mb-3.5">
        <div>
          <span class="text-xs font-bold text-slate-400 uppercase tracking-wider block">Extrato & Contas</span>
          <h3 class="text-lg font-extrabold text-color4">Contas do Mês</h3>
        </div>
        <div class="flex items-center gap-1.5">
          <button
            @click="imprimirExtratoPDF"
            class="p-2 rounded-full bg-color1 hover:bg-slate-200 text-color4 transition shadow-sm"
            title="Exportar ou Imprimir Extrato em PDF"
          >
            <Printer class="w-4 h-4" />
          </button>
          <button
            @click="$emit('novaDespesa')"
            class="p-2 rounded-full bg-color2 hover:bg-amber-400 text-color4 transition shadow-sm"
            title="Nova Despesa"
          >
            <Plus class="w-4 h-4" />
          </button>
        </div>
      </div>

      <!-- Seletor de Tipo em Largura Total (Segmented Control) -->
      <div class="grid grid-cols-3 bg-color1/70 p-1 rounded-2xl border border-slate-200/50 mb-3 text-xs font-bold">
        <button
          v-for="f in ['Todas', 'Fixas', 'Avulsas'] as const"
          :key="f"
          @click="filtroTipo = f"
          class="py-1.5 rounded-xl transition text-center"
          :class="filtroTipo === f ? 'bg-white text-color4 shadow-xs' : 'text-slate-500 hover:text-color4'"
        >
          {{ f }}
        </button>
      </div>

      <!-- Mini-Cards Interativos: Totalizadores e Filtro de Status -->
      <div class="grid grid-cols-2 gap-2 mb-3 text-xs">
        <button
          type="button"
          @click="alternarStatus('Pendentes')"
          class="p-2.5 rounded-2xl border transition text-left cursor-pointer flex flex-col justify-between"
          :class="filtroStatus === 'Pendentes'
            ? 'bg-red-50 border-color3/60 ring-2 ring-color3/20 shadow-xs'
            : 'bg-red-50/50 border-red-100 hover:bg-red-50/80'"
          title="Filtrar contas a pagar / pendentes"
        >
          <div class="flex items-center justify-between text-[11px] font-semibold text-slate-500 mb-0.5">
            <span>A Pagar</span>
            <span class="text-[10px] bg-red-100 text-color3 font-bold px-1.5 py-0.2 rounded-full">
              {{ qtdPendentes }}
            </span>
          </div>
          <strong class="text-color3 font-extrabold text-sm truncate">
            {{ formatBRL(totalPendenteCentavos) }}
          </strong>
        </button>

        <button
          type="button"
          @click="alternarStatus('Quitadas')"
          class="p-2.5 rounded-2xl border transition text-left cursor-pointer flex flex-col justify-between"
          :class="filtroStatus === 'Quitadas'
            ? 'bg-emerald-50 border-emerald-500/60 ring-2 ring-emerald-500/20 shadow-xs'
            : 'bg-emerald-50/50 border-emerald-100 hover:bg-emerald-50/80'"
          title="Filtrar contas já quitadas"
        >
          <div class="flex items-center justify-between text-[11px] font-semibold text-slate-500 mb-0.5">
            <span>Já Quitado</span>
            <span class="text-[10px] bg-emerald-100 text-emerald-800 font-bold px-1.5 py-0.2 rounded-full">
              {{ qtdQuitadas }}
            </span>
          </div>
          <strong class="text-emerald-700 font-extrabold text-sm truncate">
            {{ formatBRL(totalQuitadoCentavos) }}
          </strong>
        </button>
      </div>

      <!-- Lista de Despesas -->
      <div class="space-y-2 max-h-72 overflow-y-auto pr-1">
        <div
          v-for="exp in despesasFiltradas"
          :key="exp.id"
          class="p-2.5 rounded-2xl border transition flex items-center justify-between gap-2.5 group"
          :class="exp.quitada ? 'bg-slate-50/60 border-slate-200/40 opacity-75' : 'bg-white border-slate-200/80 shadow-xs'"
        >
          <!-- Botão de Baixa e Dados -->
          <div class="flex items-center gap-2.5 min-w-0">
            <button
              @click="financeStore.toggleExpense(exp.id)"
              class="w-7 h-7 rounded-full flex items-center justify-center transition active:scale-90 flex-shrink-0"
              :class="exp.quitada ? 'bg-emerald-100 text-emerald-700 hover:bg-emerald-200' : 'bg-red-100 text-color3 hover:bg-red-200'"
              :title="exp.quitada ? 'Marcar como pendente' : 'Dar baixa / quitar despesa'"
            >
              <Check v-if="exp.quitada" class="w-3.5 h-3.5" />
              <X v-else class="w-3.5 h-3.5" />
            </button>

            <div class="min-w-0">
              <div class="flex items-center gap-1.5">
                <h4 class="text-xs font-extrabold truncate" :class="exp.quitada ? 'line-through text-slate-400' : 'text-color4'">
                  {{ exp.descricao }}
                </h4>
                <span
                  class="text-[9px] font-bold px-1.5 py-0.2 rounded-full uppercase"
                  :class="ehFixa(exp) ? 'bg-sky-100 text-sky-800' : 'bg-amber-100 text-amber-900'"
                >
                  {{ ehFixa(exp) ? 'Fixa' : 'Avulsa' }}
                </span>
              </div>
              <p class="text-[10px] text-slate-400">
                Vence {{ formatDateBR(exp.dataVencimento) }} • {{ exp.metodoCarteira }}
                <span v-if="exp.quantidade > 1"> • ({{ exp.quantidade }}x {{ formatBRL(exp.valorUnitarioCentavos) }})</span>
              </p>
            </div>
          </div>

          <!-- Valor e Ações -->
          <div class="text-right flex items-center gap-2 flex-shrink-0">
            <span class="text-xs font-black" :class="exp.quitada ? 'text-slate-400' : 'text-color3'">
              -{{ formatBRL(exp.valorTotalCentavos) }}
            </span>
            <div class="flex items-center gap-1 opacity-70 group-hover:opacity-100 transition">
              <button
                type="button"
                @click.stop="$emit('editarDespesa', exp)"
                class="p-1 text-slate-400 hover:text-color4 transition"
                title="Editar despesa"
              >
                <Edit3 class="w-3.5 h-3.5" />
              </button>
              <button
                type="button"
                @click.stop="solicitarExclusao(exp)"
                class="p-1 text-slate-400 hover:text-color3 transition"
                title="Excluir despesa"
              >
                <Trash2 class="w-3.5 h-3.5" />
              </button>
            </div>
          </div>
        </div>

        <div v-if="!despesasFiltradas.length" class="text-center py-8 text-xs text-slate-400">
          Nenhuma conta encontrada para os filtros selecionados.
        </div>
      </div>
    </div>

    <!-- Modal In-App de Confirmação de Exclusão -->
    <div v-if="despesaParaExcluir" class="fixed inset-0 z-50 flex items-center justify-center p-4">
      <div class="fixed inset-0 bg-color4/30 backdrop-blur-sm" @click="despesaParaExcluir = null" />
      <div class="relative bg-surface rounded-3xl shadow-2xl border border-slate-200/80 w-full max-w-sm p-6 z-10 animate-in fade-in zoom-in-95 duration-200">
        <div class="flex items-center gap-3 mb-3">
          <div class="w-10 h-10 rounded-2xl bg-red-100 text-color3 flex items-center justify-center">
            <Trash2 class="w-5 h-5 text-color3" />
          </div>
          <div>
            <h4 class="text-sm font-extrabold text-color4">Excluir Conta</h4>
            <p class="text-xs text-slate-500">Esta ação não pode ser desfeita.</p>
          </div>
        </div>
        <p class="text-xs text-slate-600 mb-4">
          Deseja realmente excluir <strong>{{ despesaParaExcluir.descricao }}</strong> ({{ formatBRL(despesaParaExcluir.valorTotalCentavos) }})?
        </p>
        <div class="flex items-center justify-end gap-2">
          <button type="button" @click="despesaParaExcluir = null" class="px-4 py-2 rounded-full text-xs font-semibold text-slate-500 hover:bg-color1 transition">
            Cancelar
          </button>
          <button type="button" @click="executarExclusao" :disabled="excluindo" class="px-4 py-2 bg-color3 hover:bg-red-700 text-white rounded-full text-xs font-bold shadow-sm transition active:scale-95 disabled:opacity-50">
            {{ excluindo ? 'Excluindo...' : 'Sim, Excluir' }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { Plus, Check, X, Edit3, Trash2, Printer } from 'lucide-vue-next'
import { useFinanceStore, type Expense } from '~/stores/finance'
import { formatBRL, formatDateBR } from '~/composables/useFormat'
import { useToast } from '~/composables/useToast'

defineEmits<{
  (e: 'novaDespesa'): void
  (e: 'editarDespesa', exp: Expense): void
}>()

const financeStore = useFinanceStore()
const toast = useToast()

const filtroTipo = ref<'Todas' | 'Fixas' | 'Avulsas'>('Todas')
const filtroStatus = ref<'Todas' | 'Pendentes' | 'Quitadas'>('Todas')

function ehFixa(exp: Expense): boolean {
  return exp.recorrenteMensal || exp.categoria === 'AssinaturaFixa' || exp.categoria === 'ContaMes'
}

const todasDespesas = computed<Expense[]>(() => {
  if (financeStore.summary?.despesas && financeStore.summary.despesas.length > 0) {
    return financeStore.summary.despesas
  }
  const trans = financeStore.summary?.transacoes || []
  return trans.filter(t => t.tipo === 'despesa').map(t => ({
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

const totalPendenteCentavos = computed(() => {
  return todasDespesas.value.filter(d => !d.quitada).reduce((acc, d) => acc + d.valorTotalCentavos, 0)
})

const totalQuitadoCentavos = computed(() => {
  return todasDespesas.value.filter(d => d.quitada).reduce((acc, d) => acc + d.valorTotalCentavos, 0)
})

const qtdPendentes = computed(() => todasDespesas.value.filter(d => !d.quitada).length)
const qtdQuitadas = computed(() => todasDespesas.value.filter(d => d.quitada).length)

function alternarStatus(status: 'Pendentes' | 'Quitadas') {
  filtroStatus.value = filtroStatus.value === status ? 'Todas' : status
}

const despesasFiltradas = computed(() => {
  return todasDespesas.value.filter(exp => {
    // Filtro Tipo
    if (filtroTipo.value === 'Fixas' && !ehFixa(exp)) return false
    if (filtroTipo.value === 'Avulsas' && ehFixa(exp)) return false

    // Filtro Status
    if (filtroStatus.value === 'Pendentes' && exp.quitada) return false
    if (filtroStatus.value === 'Quitadas' && !exp.quitada) return false

    return true
  })
})

function imprimirExtratoPDF() {
  const url = `http://localhost:8081/api/finance/export/pdf?month=${financeStore.currentMonth}`
  window.open(url, '_blank')
}

const despesaParaExcluir = ref<Expense | null>(null)
const excluindo = ref(false)

function solicitarExclusao(exp: Expense) {
  despesaParaExcluir.value = exp
}

async function executarExclusao() {
  if (!despesaParaExcluir.value) return
  excluindo.value = true
  try {
    await financeStore.deleteExpense(despesaParaExcluir.value.id)
    toast.success('Despesa removida com sucesso!')
    despesaParaExcluir.value = null
  } catch (err: any) {
    toast.error(err.message || 'Erro ao excluir despesa')
  } finally {
    excluindo.value = false
  }
}
</script>
