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

export interface ResultadoLote {
  arquivo: string
  tipo: 'extrato' | 'fatura' | ''
  status: 'revisao' | 'aplicado' | 'importada' | 'atualizada' | 'repetido' | 'erro'
  mes: string
  mensagem: string
  quantidade: number
  valorCentavos: number
  importId?: number
  invoiceId?: number
  cardId?: number
}

export interface InvoiceItem {
  id: number
  invoiceId: number
  data: string
  descricao: string
  parcela: string
  valorCentavos: number
  categoria: string
}

export interface ImportedInvoice {
  id: number
  cardId: number
  card?: { id: number; nome: string; corHex?: string }
  mesReferencia: string
  valorCentavos: number
  dataFechamento: string
  dataVencimento: string
  paga: boolean
  nomeArquivo: string
  qtdItens: number
  expenseId?: number | null
  itens?: InvoiceItem[]
}

export const useStatementsStore = defineStore('statements', {
  state: () => ({
    imports: [] as StatementImport[],
    invoices: [] as ImportedInvoice[],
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
    async fetchInvoices() {
      this.invoices = (await useApi().get<ImportedInvoice[] | null>('/api/finance/invoices')) || []
    },
    async importarLote(arquivos: File[], aplicar: boolean) {
      const fd = new FormData()
      for (const a of arquivos) fd.append('arquivos', a)
      fd.append('aplicar', String(aplicar))
      const res = (await useApi().post<ResultadoLote[] | null>('/api/finance/imports', fd)) || []
      await Promise.all([this.fetchAll(), this.fetchInvoices()])
      return res
    },
    async getInvoice(id: number) {
      const f = await useApi().get<ImportedInvoice>(`/api/finance/invoices/${id}`)
      f.itens = f.itens || []
      return f
    },
    async updateInvoiceItem(id: number, categoria: string, lembrar: boolean) {
      return await useApi().patch<InvoiceItem>(`/api/finance/invoice-items/${id}`, { categoria, lembrar })
    },
    async fetchRules() {
      return (await useApi().get<StatementRule[] | null>('/api/finance/statements/rules')) || []
    },
    async deleteRule(id: number) {
      await useApi().del(`/api/finance/statements/rules/${id}`)
    }
  }
})
