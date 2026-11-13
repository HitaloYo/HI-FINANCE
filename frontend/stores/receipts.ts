import { defineStore } from 'pinia'
import { useApi } from '~/composables/useApi'

export interface DebtorAccount {
  id: number
  codigo: string
  nome: string
  tipo: string
  pessoaAssociada: string
  saldoCentavos: number
}

export const useReceiptStore = defineStore('receipts', {
  state: () => ({
    debtors: [] as DebtorAccount[]
  }),

  actions: {
    async fetchDebtors() {
      try {
        const list = (await useApi().get<DebtorAccount[] | null>('/api/accounts/debtors')) || []
        this.debtors = list
        return list
      } catch (err) {
        return []
      }
    },

    async createDebtor(pessoaAssociada: string, saldoCentavos: number) {
      const res = await useApi().post<DebtorAccount>('/api/accounts/debtors', { pessoaAssociada, saldoCentavos })
      await this.fetchDebtors()
      return res
    },

    async updateDebtor(id: number, pessoaAssociada: string, saldoCentavos: number) {
      const res = await useApi().put<DebtorAccount>(`/api/accounts/debtors/${id}`, { pessoaAssociada, saldoCentavos })
      await this.fetchDebtors()
      return res
    },

    async deleteDebtor(id: number) {
      await useApi().del(`/api/accounts/debtors/${id}`)
      await this.fetchDebtors()
    }
  }
})