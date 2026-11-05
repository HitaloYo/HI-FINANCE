import { defineStore } from 'pinia'

export interface Income {
  id: number
  descricao: string
  valorCentavos: number
  tipo: 'Fixa' | 'Avulsa' | string
  categoriaCarteira: 'Salario' | 'VA' | 'VR' | 'VT' | 'Extra' | string
  diaRecebimento: number
  mesReferencia: string
  recebido: boolean
  origemId?: number | null
}

export interface Expense {
  id: number
  descricao: string
  categoria: 'ContaMes' | 'CompraItem' | 'AssinaturaFixa' | string
  quantidade: number
  valorUnitarioCentavos: number
  valorTotalCentavos: number
  metodoCarteira: 'Livre' | 'VA' | 'VR' | 'VT' | string
  dataVencimento: string
  mesReferencia: string
  quitada: boolean
  recorrenteMensal: boolean
  origemId?: number | null
}

export interface FuturePurchase {
  id: number
  itemDesejado: string
  custoTotalEstimadoCentavos: number
  valorJaReservadoCentavos: number
  prazoDesejado?: string
  prioridade: 'Alta' | 'Media' | 'Baixa' | string
  faltante?: number
  mesesRestantes?: number
  semPrazo?: boolean
  poupancaMensalNecessaria?: number
  cabeNoBolso?: boolean
  percentualReservado?: number
}

export interface SummaryData {
  mesReferencia: string
  saldoLivre: number
  saldoVA: number
  saldoVR: number
  saldoVT: number
  saldoProjetadoLivre: number
  sobraMensalLivre: number
  gastosPorCategoria: {
    categoria: string
    total: number
    percentual: number
    carteiras?: Record<string, number>
  }[]
  rendas: {
    id: number
    descricao: string
    categoriaCarteira: string
    tipo: string
    diaRecebimento: number
    previsto: number
    recebido: number
    percentual: number
    recebidoBool: boolean
  }[]
  transacoes: {
    id: number
    tipo: 'renda' | 'despesa'
    descricao: string
    valorCentavos: number
    carteira: string
    data: string
    statusConcluido: boolean
  }[]
  contasPendentes: Expense[]
  comprasFuturas: FuturePurchase[]
  totalReservado: number
}

export const useFinanceStore = defineStore('finance', {
  state: () => {
    const hoje = new Date()
    const mesAtual = `${hoje.getFullYear()}-${String(hoje.getMonth() + 1).padStart(2, '0')}`
    return {
      currentMonth: mesAtual,
      selectedWallet: 'Livre' as 'Livre' | 'VA' | 'VR' | 'VT',
      summary: null as SummaryData | null,
      loading: false
    }
  },

  actions: {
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
        const data = await api.get<SummaryData>(`/api/finance/summary?month=${this.currentMonth}`)
        this.summary = data
      } finally {
        this.loading = false
      }
    },

    async toggleIncome(id: number) {
      const api = useApi()
      await api.patch(`/api/finance/incomes/${id}/toggle-received`)
      await this.fetchSummaryOnly()
    },

    async toggleExpense(id: number) {
      const api = useApi()
      await api.patch(`/api/finance/expenses/${id}/toggle-paid`)
      await this.fetchSummaryOnly()
    },

    async fetchSummaryOnly() {
      const api = useApi()
      const data = await api.get<SummaryData>(`/api/finance/summary?month=${this.currentMonth}`)
      this.summary = data
    },

    async createIncome(data: Partial<Income>) {
      const api = useApi()
      await api.post('/api/finance/incomes', {
        ...data,
        mesReferencia: data.mesReferencia || this.currentMonth
      })
      await this.fetchSummaryOnly()
    },

    async updateIncome(id: number, data: Partial<Income>) {
      const api = useApi()
      await api.put(`/api/finance/incomes/${id}`, data)
      await this.fetchSummaryOnly()
    },

    async deleteIncome(id: number) {
      const api = useApi()
      await api.del(`/api/finance/incomes/${id}`)
      await this.fetchSummaryOnly()
    },

    async createExpense(data: Partial<Expense>) {
      const api = useApi()
      await api.post('/api/finance/expenses', {
        ...data,
        mesReferencia: data.mesReferencia || this.currentMonth
      })
      await this.fetchSummaryOnly()
    },

    async updateExpense(id: number, data: Partial<Expense>) {
      const api = useApi()
      await api.put(`/api/finance/expenses/${id}`, data)
      await this.fetchSummaryOnly()
    },

    async deleteExpense(id: number) {
      const api = useApi()
      await api.del(`/api/finance/expenses/${id}`)
      await this.fetchSummaryOnly()
    },

    async createFuturePurchase(data: Partial<FuturePurchase>) {
      const api = useApi()
      await api.post('/api/finance/future-purchases', data)
      await this.fetchSummaryOnly()
    },

    async updateFuturePurchase(id: number, data: Partial<FuturePurchase>) {
      const api = useApi()
      await api.put(`/api/finance/future-purchases/${id}`, data)
      await this.fetchSummaryOnly()
    },

    async deleteFuturePurchase(id: number) {
      const api = useApi()
      await api.del(`/api/finance/future-purchases/${id}`)
      await this.fetchSummaryOnly()
    }
  }
})
