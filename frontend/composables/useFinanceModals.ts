import { ref } from 'vue'
import type { FuturePurchase, Income, Expense } from '~/stores/finance'

export function useFinanceModals() {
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

  return {
    isIncomeModalOpen,
    incomeToEdit,
    isExpenseModalOpen,
    expenseToEdit,
    isPurchaseModalOpen,
    purchaseToEdit,
    isEmergencyModalOpen,
    isDepositModalOpen,
    isCardsModalOpen,
    isSettingsModalOpen,
    metaParaAporte,
    abrirAporteRapido,
    abrirNovaRenda,
    abrirEditarRenda,
    abrirNovaDespesa,
    abrirEditarDespesa,
    abrirNovaCompra,
    abrirEditarCompra
  }
}
