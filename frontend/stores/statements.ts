import { defineStore } from 'pinia'
import { useApi } from '~/composables/useApi'

export type AcaoLinha = 'despesa' | 'renda' | 'vincular' | 'ignorar'

export interface StatementLine {
  id: number
  importId: number
  data: string
  valorCentavos: number
  descricaoOriginal: string
  descricao: string
  natureza: string
  contraparte: string
  categoria: string
  carteiraRenda: string
  acao: AcaoLinha
  motivo: string
  status: 'pendente' | 'aplicada' | 'ignorada'
  expenseId: number | null
  incomeId: number | null
  criado: boolean
}

export interface StatementImport {
  id: number
  banco: string
  conta: string
  formato: 'ofx' | 'csv'
  nomeArquivo: string
  mesReferencia: string
  periodoInicio: string
  periodoFim: string
  saldoFinalCentavos: number | null
  totalEntradasCentavos: number
  totalSaidasCentavos: number
  qtdDuplicadas: number
  qtdForaDoMes?: number
  status: 'revisao' | 'aplicado'
  createdAt: string
  transacoes?: StatementLine[]
}

export interface StatementRule {
  id: number
  padrao: string
  categoria: string
  acao: string
  carteira: string
}

export const useStatementsStore = defineStore('statements', {
  state: () => ({
    imports: [] as StatementImport[],
    loading: false
  }),
  actions: {
    async fetchAll() {
      this.loading = true
      try {
        this.imports = (await useApi().get<StatementImport[] | null>('/api/finance/statements')) || []
      } finally {
        this.loading = false
      }
    },
    async upload(arquivo: File, mes?: string) {
      const fd = new FormData()
      fd.append('arquivo', arquivo)
      if (mes) fd.append('mes', mes)
      const imp = await useApi().post<StatementImport>('/api/finance/statements', fd)
      await this.fetchAll()
      return imp
    },
    async get(id: number) {
      const imp = await useApi().get<StatementImport>(`/api/finance/statements/${id}`)
      imp.transacoes = imp.transacoes || []
      return imp
    },
    async updateLine(id: number, data: Partial<Pick<StatementLine, 'descricao' | 'categoria' | 'acao' | 'carteiraRenda' | 'expenseId' | 'incomeId'>> & { lembrar?: boolean }) {
      return await useApi().patch<StatementLine>(`/api/finance/statements/lines/${id}`, data)
    },
    async apply(id: number) {
      const res = await useApi().post<{ criados: number }>(`/api/finance/statements/${id}/apply`)
      await this.fetchAll()
      return res
    },
    async remove(id: number) {
      await useApi().del(`/api/finance/statements/${id}`)
      await this.fetchAll()
    },
    async fetchRules() {
      return (await useApi().get<StatementRule[] | null>('/api/finance/statements/rules')) || []
    },
    async deleteRule(id: number) {
      await useApi().del(`/api/finance/statements/rules/${id}`)
    }
  }
})
