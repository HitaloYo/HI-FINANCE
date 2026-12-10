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
  categoria: string
  quantidade: number
  valorUnitarioCentavos: number
  valorTotalCentavos: number
  metodoCarteira: 'Livre' | 'VA' | 'VR' | 'VT' | string
  dataVencimento: string
  mesReferencia: string
  quitada: boolean
  recorrenteMensal: boolean
  origemId?: number | null
  installmentGroupId?: string
  currentInstallment?: number
  totalInstallments?: number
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
  deficitCentavos?: number
  parcelaRecuperacaoCentavos?: number
  cabeNoBolso?: boolean
  percentualReservado?: number
  deposits?: GoalDeposit[]
}

export interface GoalDeposit {
  id: number
  futurePurchaseId: number
  mesReferencia: string
  metaSugeridaCentavos: number
  valorAportadoCentavos: number
  expenseId?: number
  createdAt?: string
  updatedAt?: string
}

export interface CreditCard {
  id: number
  nome: string
  bandeira?: string
  ultimosDigitos?: string
  limiteCentavos: number
  diaFechamento: number
  diaVencimento: number
  corHex?: string
  invoices?: CreditCardInvoice[]
}

export interface CreditCardInvoice {
  id: number
  cardId: number
  mesReferencia: string
  valorCentavos: number
  dataFechamento: string
  dataVencimento: string
  paga: boolean
  observacao?: string
  expenseId?: number
  nomeArquivo?: string
  qtdItens?: number
}

export interface FinanceConfig {
  id?: number
  ativaVA: boolean
  ativaVR: boolean
  ativaVT: boolean
  metaPoupancaPercentual?: number
  saldoMinimoCaixaCentavos?: number
}

export interface ExpenseCategory {
  id: number
  nome: string
  corHex: string
}

export interface CategoriaTamanhoComum {
  categoria: string
  corHex?: string
  totalCentavos: number
  percentualRenda: number
  mediaAnteriorCentavos: number
  variacaoVsMediaPct: number
}

export interface SugestaoSaude {
  id: string
  prioridade: 'alta' | 'media' | 'positiva' | string
  titulo: string
  descricao: string
  fonte: string
  acaoLabel?: string
  acaoRota?: string
}

export interface SaudeFinanceira {
  status: 'saudavel' | 'atencao' | 'risco' | string
  resumo: string
  recebimentosLivreCentavos: number
  desembolsosLivreCentavos: number
  fluxoCaixaLiquidoCentavos: number
  saldoMinimoCaixaCentavos: number
  saldoMinimoAutomatico: boolean
  excedenteCaixaCentavos: number
  metaPoupancaPercentual: number
  metaAporteMesCentavos: number
  aportadoMesCentavos: number
  taxaPagueSePrimeiroPct: number
  livreParaGastarCentavos: number
  tetoDiarioSeguroCentavos: number
  tetoSemanalSeguroCentavos: number
  diasNoMes: number
  diasDecorridos: number
  diasRestantes: number
  percentualMesDecorrido: number
  comprometimentoRendaPct: number
  margemLiquidaPct: number
  liquidezCorrente: number
  baseLiquidez: 'pendentes' | 'ciclo' | string
  pesoPassivosFixosPct: number
  passivosFixosCentavos: number
  mediaDespesas3Meses: number
  desvioGastoVsMediaPct: number
  mesesSobrevivencia: number
  diasSobrevivencia: number
  composicaoRenda: CategoriaTamanhoComum[]
  sugestoes: SugestaoSaude[]
}

export interface SummaryData {
  mesReferencia: string
  saldoAnteriorLivre?: number
  resultadoMesLivre?: number
  saldoLivre: number
  saldoVA: number
  saldoVR: number
  saldoVT: number
  saldoProjetadoLivre: number
  sobraMensalLivre: number
  totalDespesasMes?: number
  totalDespesasLivre?: number
  gastosPorCategoria: { categoria: string; corHex?: string; total: number; percentual: number; carteiras?: Record<string, number> }[]
  rendas: { id: number; descricao: string; categoriaCarteira: string; tipo: string; diaRecebimento: number; previsto: number; recebido: number; percentual: number; recebidoBool: boolean }[]
  transacoes: { id: number; tipo: 'renda' | 'despesa'; descricao: string; valorCentavos: number; carteira: string; data: string; statusConcluido: boolean }[]
  contasPendentes: Expense[]
  despesas?: Expense[]
  comprasFuturas: FuturePurchase[]
  totalReservado: number
  config?: FinanceConfig
  categorias?: ExpenseCategory[]
  saude?: SaudeFinanceira | null
}

export interface SplitPurchasePayload {
  descricao: string
  dataTransacao: string
  origemTipo: 'CARTEIRA' | 'CARTAO'
  carteiraNome: string
  creditCardId?: number | null
  totalInstallments: number
  itens: { descricao: string; quantidade: number; valorTotalCentavos: number; categoria: string; splits: { nome: string; valorCentavos: number }[] }[]
}
