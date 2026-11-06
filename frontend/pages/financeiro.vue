<template>
  <div class="space-y-6">
    <!-- Barra Superior do Módulo Financeiro: Seletor de Mês e Sincronização -->
    <div class="bg-surface rounded-3xl p-5 border border-slate-200/80 shadow-bento flex flex-col sm:flex-row items-center justify-between gap-4">
      <div class="flex items-center gap-3">
        <div class="w-10 h-10 rounded-2xl bg-color2/30 text-color4 flex items-center justify-center font-bold">
          <Calendar class="w-5 h-5 text-color4" />
        </div>
        <div>
          <span class="text-[11px] font-bold text-slate-400 block">Mês de Referência</span>
          <h2 class="text-base sm:text-lg font-extrabold text-color4">
            {{ formatMonthBR(financeStore.currentMonth) }}
          </h2>
        </div>
      </div>

      <!-- Seletor de Mês e Ações -->
      <div class="flex items-center gap-2">
        <button
          @click="mudarMesRelativo(-1)"
          class="p-2 rounded-full bg-color1 hover:bg-slate-200 text-color4 transition active:scale-95"
          title="Mês anterior"
        >
          <ChevronLeft class="w-4 h-4" />
        </button>

        <input
          :value="financeStore.currentMonth"
          @change="onMonthInputChange"
          type="month"
          class="bg-color1/80 border border-slate-200 rounded-full px-4 py-1.5 text-xs font-bold text-color4 outline-none cursor-pointer"
        />

        <button
          @click="mudarMesRelativo(1)"
          class="p-2 rounded-full bg-color1 hover:bg-slate-200 text-color4 transition active:scale-95"
          title="Próximo mês"
        >
          <ChevronRight class="w-4 h-4" />
        </button>

        <button
          @click="isCardsModalOpen = true"
          class="ml-1 px-3.5 py-1.5 rounded-full bg-color1 hover:bg-slate-200 text-color4 text-xs font-bold transition flex items-center gap-1.5 active:scale-95"
          title="Gerenciar cartões de crédito e faturas"
        >
          <CreditCard class="w-3.5 h-3.5 text-color4" />
          <span class="hidden sm:inline">Cartões</span>
        </button>

        <button
          @click="isSettingsModalOpen = true"
          class="ml-1 px-3.5 py-1.5 rounded-full bg-color1 hover:bg-slate-200 text-color4 text-xs font-bold transition flex items-center gap-1.5 active:scale-95"
          title="Configurações de carteiras e categorias"
        >
          <Settings class="w-3.5 h-3.5 text-color4" />
          <span class="hidden sm:inline">Configurações</span>
        </button>

        <button
          @click="sincronizarMesAtual"
          class="ml-1 px-3.5 py-1.5 rounded-full bg-color5 hover:bg-sky-200 text-color4 text-xs font-bold transition flex items-center gap-1 active:scale-95"
          title="Forçar sincronização de receitas e despesas recorrentes"
        >
          <RefreshCw class="w-3.5 h-3.5" :class="{ 'animate-spin': financeStore.loading }" />
          <span class="hidden sm:inline">Sincronizar</span>
        </button>
      </div>
    </div>

    <!-- Bento Grid de 12 Colunas Assimétricas -->
    <div class="grid grid-cols-12 gap-6">
      <!-- Linha Superior: Saldos (7 cols) + Compras Futuras (5 cols) -->
      <WalletBalanceCard
        class="col-span-12 lg:col-span-7"
        @novaRenda="abrirNovaRenda"
        @novaDespesa="abrirNovaDespesa"
      />

      <FuturePurchasesCard
        class="col-span-12 lg:col-span-5"
        @novaCompra="abrirNovaCompra"
        @abrirReservaEmergencia="isEmergencyModalOpen = true"
        @abrirAporte="abrirAporteRapido"
        @editarCompra="abrirEditarCompra"
      />

      <!-- Linha Inferior: Donut (4 cols) + Rendas (4 cols) + Contas do Mês (4 cols) -->
      <ExpenseDonutCard class="col-span-12 md:col-span-4" />

      <IncomesCard
        class="col-span-12 md:col-span-4"
        @novaRenda="abrirNovaRenda"
        @editarRenda="abrirEditarRenda"
      />

      <ExpensesListCard
        class="col-span-12 md:col-span-4"
        @novaDespesa="abrirNovaDespesa"
        @editarDespesa="abrirEditarDespesa"
      />
    </div>

    <!-- Modais de Lançamento -->
    <IncomeModal
      :is-open="isIncomeModalOpen"
      :income-to-edit="incomeToEdit"
      @close="isIncomeModalOpen = false"
      @saved="onFinanceDataChanged"
    />

    <ExpenseModal
      :is-open="isExpenseModalOpen"
      :expense-to-edit="expenseToEdit"
      @close="isExpenseModalOpen = false"
      @saved="onFinanceDataChanged"
    />

    <FuturePurchaseModal
      :is-open="isPurchaseModalOpen"
      :purchase-to-edit="purchaseToEdit"
      @close="isPurchaseModalOpen = false"
      @saved="onFinanceDataChanged"
    />

    <EmergencyFundModal
      :is-open="isEmergencyModalOpen"
      @close="isEmergencyModalOpen = false"
      @saved="onFinanceDataChanged"
    />

    <QuickDepositModal
      :is-open="isDepositModalOpen"
      :meta="metaParaAporte"
      @close="isDepositModalOpen = false"
      @saved="onFinanceDataChanged"
    />

    <CreditCardsModal
      :is-open="isCardsModalOpen"
      @close="isCardsModalOpen = false"
    />

    <FinanceSettingsModal
      :is-open="isSettingsModalOpen"
      @close="isSettingsModalOpen = false"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { Calendar, ChevronLeft, ChevronRight, RefreshCw, CreditCard, Settings } from 'lucide-vue-next'
import { useFinanceStore, type FuturePurchase, type Income, type Expense } from '~/stores/finance'
import { formatMonthBR } from '~/composables/useFormat'
import { useToast } from '~/composables/useToast'
import WalletBalanceCard from '~/components/finance/WalletBalanceCard.vue'
import FuturePurchasesCard from '~/components/finance/FuturePurchasesCard.vue'
import ExpenseDonutCard from '~/components/finance/ExpenseDonutCard.vue'
import IncomesCard from '~/components/finance/IncomesCard.vue'
import ExpensesListCard from '~/components/finance/ExpensesListCard.vue'
import IncomeModal from '~/components/finance/IncomeModal.vue'
import ExpenseModal from '~/components/finance/ExpenseModal.vue'
import FuturePurchaseModal from '~/components/finance/FuturePurchaseModal.vue'
import EmergencyFundModal from '~/components/finance/EmergencyFundModal.vue'
import QuickDepositModal from '~/components/finance/QuickDepositModal.vue'
import CreditCardsModal from '~/components/finance/CreditCardsModal.vue'
import FinanceSettingsModal from '~/components/finance/FinanceSettingsModal.vue'

const financeStore = useFinanceStore()
const toast = useToast()

const isIncomeModalOpen = ref(false)
const incomeToEdit = ref<Income | null>(null)

const isExpenseModalOpen = ref(false)
const expenseToEdit = ref<Expense | null>(null)

const isPurchaseModalOpen = ref(false)
const purchaseToEdit = ref<FuturePurchase | null>(null)

const isEmergencyModalOpen = ref(false)
const isDepositModalOpen = ref(false)
const isCardsModalOpen = ref(false)
const isSettingsModalOpen = ref(false)
const metaParaAporte = ref<FuturePurchase | null>(null)

function abrirAporteRapido(item: FuturePurchase) {
  metaParaAporte.value = item
  isDepositModalOpen.value = true
}

function onMonthInputChange(e: Event) {
  const target = e.target as HTMLInputElement
  if (target.value) {
    financeStore.setMonth(target.value)
  }
}

function mudarMesRelativo(delta: number) {
  const [ano, mes] = financeStore.currentMonth.split('-').map(Number)
  const data = new Date(ano, mes - 1 + delta, 1)
  const novoMes = `${data.getFullYear()}-${String(data.getMonth() + 1).padStart(2, '0')}`
  financeStore.setMonth(novoMes)
}

async function sincronizarMesAtual() {
  try {
    await financeStore.syncAndFetch()
    toast.success('Mês sincronizado com sucesso!')
  } catch (err: any) {
    toast.error(err.message || 'Erro ao sincronizar')
  }
}

function abrirNovaRenda() {
  incomeToEdit.value = null
  isIncomeModalOpen.value = true
}

function abrirEditarRenda(item: Income) {
  incomeToEdit.value = item
  isIncomeModalOpen.value = true
}

function abrirNovaDespesa() {
  expenseToEdit.value = null
  isExpenseModalOpen.value = true
}

function abrirEditarDespesa(item: Expense) {
  expenseToEdit.value = item
  isExpenseModalOpen.value = true
}

function abrirNovaCompra() {
  purchaseToEdit.value = null
  isPurchaseModalOpen.value = true
}

function abrirEditarCompra(item: FuturePurchase) {
  purchaseToEdit.value = item
  isPurchaseModalOpen.value = true
}

async function onFinanceDataChanged() {
  await financeStore.fetchSummaryOnly()
}

onMounted(async () => {
  await financeStore.syncAndFetch()
  await Promise.all([
    financeStore.fetchConfig(),
    financeStore.fetchCategories()
  ])
})
</script>
