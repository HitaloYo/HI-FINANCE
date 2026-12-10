import { defineStore } from 'pinia'
import type {
  CategoriaTamanhoComum,
  CreditCard,
  CreditCardInvoice,
  Expense,
  ExpenseCategory,
  FinanceConfig,
  FuturePurchase,
  GoalDeposit,
  Income,
  SaudeFinanceira,
  SplitPurchasePayload,
  SugestaoSaude,
  SummaryData
} from '~/types/finance'

export type {
  CategoriaTamanhoComum,
  CreditCard,
  CreditCardInvoice,
  Expense,
  ExpenseCategory,
  FinanceConfig,
  FuturePurchase,
  GoalDeposit,
  Income,
  SaudeFinanceira,
  SplitPurchasePayload,
  SugestaoSaude,
  SummaryData
}

// A API devolve null em listas vazias (slices nil do Go); normaliza para [].
function normalizarResumo(d: SummaryData): SummaryData {
  return {
    ...d,
    gastosPorCategoria: d.gastosPorCategoria || [],
    rendas: d.rendas || [],
    transacoes: d.transacoes || [],
    contasPendentes: d.contasPendentes || [],
    despesas: d.despesas || [],
    comprasFuturas: d.comprasFuturas || [],
    categorias: d.categorias || []
  }
}

export const useFinanceStore = defineStore('finance', {
  state: () => {
    const hoje = new Date()
    const mesAtual = `${hoje.getFullYear()}-${String(hoje.getMonth() + 1).padStart(2, '0')}`
    const savedPrivacy = typeof window !== 'undefined' ? localStorage.getItem('hi_finance_ocultar_valores') === 'true' : false
    return {
      currentMonth: mesAtual,
      selectedWallet: 'Livre' as 'Livre' | 'VA' | 'VR' | 'VT',
      summary: null as SummaryData | null,
      loading: false,
      hideSensitiveValues: savedPrivacy,
      config: { ativaVA: true, ativaVR: true, ativaVT: true } as FinanceConfig,
      categories: [] as ExpenseCategory[]
    }
  },

  actions: {
    togglePrivacy() {
      this.hideSensitiveValues = !this.hideSensitiveValues
      if (typeof window !== 'undefined') localStorage.setItem('hi_finance_ocultar_valores', String(this.hideSensitiveValues))
    },
    async setMonth(mes: string) {
      this.currentMonth = mes
      await this.syncAndFetch()
    },
    setWallet(w: 'Livre' | 'VA' | 'VR' | 'VT') {
      this.selectedWallet = w
    },
    async syncAndFetch() {
      const api = useApi()
      this.loading = true
      try {
        await api.post(`/api/finance/sync-month?month=${this.currentMonth}`)
        const data = normalizarResumo(await api.get<SummaryData>(`/api/finance/summary?month=${this.currentMonth}`))
        this.summary = data
        if (data.config) this.config = data.config
        if (data.categorias) this.categories = data.categorias
      } finally {
        this.loading = false
      }
    },
    async fetchSummaryOnly() {
      const data = normalizarResumo(await useApi().get<SummaryData>(`/api/finance/summary?month=${this.currentMonth}`))
      this.summary = data
      if (data.config) this.config = data.config
      if (data.categorias) this.categories = data.categorias
    },
    async toggleIncome(id: number) {
      await useApi().patch(`/api/finance/incomes/${id}/toggle-received`)
      await this.fetchSummaryOnly()
    },
    async toggleExpense(id: number) {
      await useApi().patch(`/api/finance/expenses/${id}/toggle-paid`)
      await this.fetchSummaryOnly()
    },
    async createIncome(data: Partial<Income>) {
      await useApi().post('/api/finance/incomes', { ...data, mesReferencia: data.mesReferencia || this.currentMonth })
      await this.fetchSummaryOnly()
    },
    async updateIncome(id: number, data: Partial<Income>) {
      await useApi().put(`/api/finance/incomes/${id}`, data)
      await this.fetchSummaryOnly()
    },
    async deleteIncome(id: number) {
      await useApi().del(`/api/finance/incomes/${id}`)
      await this.fetchSummaryOnly()
    },
    async createExpense(data: Partial<Expense>) {
      await useApi().post('/api/finance/expenses', { ...data, mesReferencia: data.mesReferencia || this.currentMonth })
      await this.fetchSummaryOnly()
    },
    async updateExpense(id: number, data: Partial<Expense>) {
      await useApi().put(`/api/finance/expenses/${id}`, data)
      await this.fetchSummaryOnly()
    },
    async deleteExpense(id: number) {
      await useApi().del(`/api/finance/expenses/${id}`)
      await this.fetchSummaryOnly()
    },
    async createFuturePurchase(data: Partial<FuturePurchase>) {
      await useApi().post('/api/finance/future-purchases', data)
      await this.fetchSummaryOnly()
    },
    async updateFuturePurchase(id: number, data: Partial<FuturePurchase>) {
      await useApi().put(`/api/finance/future-purchases/${id}`, data)
      await this.fetchSummaryOnly()
    },
    async deleteFuturePurchase(id: number) {
      await useApi().del(`/api/finance/future-purchases/${id}`)
      await this.fetchSummaryOnly()
    },
    async fetchGoalDeposits(purchaseId: number) {
      return (await useApi().get<GoalDeposit[] | null>(`/api/finance/future-purchases/${purchaseId}/deposits`)) || []
    },
    async saveGoalDeposit(purchaseId: number, data: { mesReferencia: string; metaSugeridaCentavos: number; valorAportadoCentavos: number }) {
      const res = await useApi().post<{ deposit: GoalDeposit; valorJaReservadoCentavos: number }>(`/api/finance/future-purchases/${purchaseId}/deposits`, data)
      await this.fetchSummaryOnly()
      return res
    },
    async fetchCards(m?: string) {
      const cards = (await useApi().get<CreditCard[] | null>(`/api/finance/cards?month=${m || this.currentMonth}`)) || []
      return cards.map(c => ({ ...c, invoices: c.invoices || [] }))
    },
    async createCard(data: Partial<CreditCard>) {
      return await useApi().post<CreditCard>('/api/finance/cards', data)
    },
    async updateCard(id: number, data: Partial<CreditCard>) {
      return await useApi().put<CreditCard>(`/api/finance/cards/${id}`, data)
    },
    async deleteCard(id: number) {
      await useApi().del(`/api/finance/cards/${id}`)
      await this.fetchSummaryOnly()
    },
    async saveInvoice(cardId: number, data: any) {
      const res = await useApi().post<CreditCardInvoice>(`/api/finance/cards/${cardId}/invoices`, data)
      await this.fetchSummaryOnly()
      return res
    },
    async toggleInvoicePaid(id: number) {
      const res = await useApi().patch<CreditCardInvoice>(`/api/finance/invoices/${id}/toggle-paid`)
      await this.fetchSummaryOnly()
      return res
    },
    async deleteInvoice(id: number) {
      await useApi().del(`/api/finance/invoices/${id}`)
      await this.fetchSummaryOnly()
    },
    async fetchConfig() {
      const cfg = await useApi().get<FinanceConfig>('/api/finance/config')
      this.config = cfg
      return cfg
    },
    async updateConfig(data: Partial<FinanceConfig>) {
      const res = await useApi().put<FinanceConfig>('/api/finance/config', data)
      this.config = res
      await this.fetchSummaryOnly()
      return res
    },
    async fetchCategories() {
      const cats = (await useApi().get<ExpenseCategory[] | null>('/api/finance/categories')) || []
      this.categories = cats
      return cats
    },
    async createCategory(data: { nome: string; corHex: string }) {
      const res = await useApi().post<ExpenseCategory>('/api/finance/categories', data)
      await this.fetchCategories()
      await this.fetchSummaryOnly()
      return res
    },
    async updateCategory(id: number, data: { nome?: string; corHex?: string }) {
      const res = await useApi().put<ExpenseCategory>(`/api/finance/categories/${id}`, data)
      await this.fetchCategories()
      await this.fetchSummaryOnly()
      return res
    },
    async deleteCategory(id: number) {
      await useApi().del(`/api/finance/categories/${id}`)
      await this.fetchCategories()
      await this.fetchSummaryOnly()
    },
    async fetchIncomes(m?: string) {
      return (await useApi().get<Income[] | null>(`/api/finance/incomes?month=${m || this.currentMonth}`)) || []
    },
    async createSplitPurchase(data: SplitPurchasePayload) {
      const res = await useApi().post<{ totalUsuarioCentavos: number; rateioAmigos: Record<string, number> }>('/api/transactions/batch', data)
      await this.fetchSummaryOnly()
      return res
    },
    exportPdfUrl() {
      return `${useApi().apiBase}/api/finance/export/pdf?month=${this.currentMonth}`
    }
  }
})
